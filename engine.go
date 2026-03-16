package llmqa

import (
	"context"
	"errors"
	"fmt"
	"log"
	"strconv"
	"strings"
	"time"

	"github.com/google/uuid"
)

const maxQuestionRetries = 2

// Engine orchestrates multi-turn questionnaire sessions.
type Engine struct {
	provider Provider
	store    Store
	ttl      time.Duration
}

// NewEngine creates a new Engine with default configuration.
func NewEngine(provider Provider, store Store, opts ...EngineOption) *Engine {
	e := &Engine{
		provider: provider,
		store:    store,
		ttl:      24 * time.Hour,
	}
	for _, opt := range opts {
		opt(e)
	}
	return e
}

// Start begins a new questionnaire session by generating the first set of questions.
func (e *Engine) Start(ctx context.Context, goal *Goal) (string, *SubmitResponse, error) {
	sessionID := uuid.NewString()

	resultSchemaJSON, err := GenerateSchema(goal.ResultSchema)
	if err != nil {
		return "", nil, fmt.Errorf("llmqa: failed to generate schema: %w", err)
	}

	req := &GenerateRequest{
		Goal:             goal,
		Messages:         nil,
		ResultSchemaJSON: resultSchemaJSON,
	}

	turnResp, err := e.generateWithQuestions(ctx, req)
	if err != nil {
		return "", nil, fmt.Errorf("llmqa: provider error: %w", err)
	}

	session := Session{
		ID:               sessionID,
		GoalDescription:  goal.Description,
		Language:         goal.Language,
		ResultSchemaJSON: resultSchemaJSON,
		Messages:         nil,
		Progress:         turnResp.Progress,
		Status:           SessionStatusActive,
		LastQuestions:     turnResp.Questions,
		LastMessage:       turnResp.Message,
		CreatedAt:        time.Now().UTC(),
	}

	if err := e.store.Set(ctx, sessionID, session); err != nil {
		return "", nil, fmt.Errorf("llmqa: failed to save session: %w", err)
	}

	resp := &SubmitResponse{
		Message:   turnResp.Message,
		Questions: turnResp.Questions,
		Progress:  turnResp.Progress,
	}

	return sessionID, resp, nil
}

// Submit processes an answer for the given session and returns the next questions or final result.
func (e *Engine) Submit(ctx context.Context, sessionID string, answer string) (*SubmitResponse, error) {
	sessionPtr, err := e.store.Get(ctx, sessionID)
	if err != nil {
		return nil, errors.New("llmqa: session not found")
	}
	session := *sessionPtr

	if session.Status == SessionStatusDone {
		return nil, errors.New("llmqa: session already finalized")
	}

	// Map answer (multiple choice index to option text)
	mappedAnswer := mapAnswer(answer, session.LastQuestions)

	// Append assistant message (message + formatted questions) and user message
	session.Messages = append(session.Messages,
		Message{Role: "assistant", Content: formatAssistantTurn(session.LastMessage, session.LastQuestions)},
		Message{Role: "user", Content: mappedAnswer},
	)

	goal := &Goal{
		Description: session.GoalDescription,
		Language:    session.Language,
	}

	req := &GenerateRequest{
		Goal:             goal,
		Messages:         session.Messages,
		ResultSchemaJSON: session.ResultSchemaJSON,
	}

	turnResp, err := e.generateWithQuestions(ctx, req)
	if err != nil {
		return nil, fmt.Errorf("llmqa: provider error: %w", err)
	}

	// Enforce monotonic progress
	session.Progress = enforceMonotonicProgress(session.Progress, turnResp.Progress)
	session.LastQuestions = turnResp.Questions
	session.LastMessage = turnResp.Message

	resp := &SubmitResponse{
		Message:   turnResp.Message,
		Questions: turnResp.Questions,
		Progress:  session.Progress,
	}

	// Auto-finalize at 100%
	if session.Progress >= 100 {
		session.Status = SessionStatusDone
		resp.Done = true
		resp.Result = buildResult(turnResp)
	}

	if err := e.store.Set(ctx, sessionID, session); err != nil {
		return nil, fmt.Errorf("llmqa: failed to save session: %w", err)
	}

	return resp, nil
}

// mapAnswer maps a multiple choice index answer to the option text.
// If the last question is multiple_choice and the answer is a valid index,
// the option text is returned. Otherwise the answer passes through as-is.
func mapAnswer(answer string, lastQuestions []Question) string {
	if len(lastQuestions) == 0 {
		return answer
	}

	// Use the first question to determine type
	q := lastQuestions[0]
	if q.Type != QuestionTypeMultipleChoice || len(q.Options) == 0 {
		return answer
	}

	idx, err := strconv.Atoi(answer)
	if err != nil || idx < 0 || idx >= len(q.Options) {
		return answer
	}

	return q.Options[idx]
}

// formatAssistantTurn combines the conversational message and questions into a single
// text block for conversation history.
func formatAssistantTurn(message string, questions []Question) string {
	questionsText := formatQuestionsAsText(questions)
	if message == "" {
		return questionsText
	}
	if questionsText == "" {
		return message
	}
	return message + "\n\n" + questionsText
}

// formatQuestionsAsText formats questions as readable text for conversation history.
func formatQuestionsAsText(questions []Question) string {
	var parts []string
	for _, q := range questions {
		text := q.Text
		if q.Type == QuestionTypeMultipleChoice && len(q.Options) > 0 {
			var opts []string
			for j, opt := range q.Options {
				opts = append(opts, fmt.Sprintf("  %d) %s", j, opt))
			}
			text += "\n" + strings.Join(opts, "\n")
		}
		parts = append(parts, text)
	}
	return strings.Join(parts, "\n")
}

// enforceMonotonicProgress returns the maximum of current and reported progress.
func enforceMonotonicProgress(current, reported int) int {
	if reported > current {
		return reported
	}
	return current
}

// generateWithQuestions calls the provider and retries if the LLM returns no
// questions while progress is below 100. After exhausting retries it injects a
// fallback freeform question so the conversation never gets stuck.
func (e *Engine) generateWithQuestions(ctx context.Context, req *GenerateRequest) (*TurnResponse, error) {
	var lastResp *TurnResponse
	for attempt := 0; attempt <= maxQuestionRetries; attempt++ {
		resp, err := e.provider.GenerateQuestions(ctx, req)
		if err != nil {
			return nil, err
		}
		if resp.Progress >= 100 || len(resp.Questions) > 0 {
			return resp, nil
		}
		lastResp = resp
		log.Printf("llmqa: provider returned no questions at %d%% progress, retrying (%d/%d)", resp.Progress, attempt+1, maxQuestionRetries)
	}

	// Fallback: inject a generic continuation question so the UI is never stuck.
	lastResp.Questions = []Question{{
		Text: "Could you tell me a bit more?",
		Type: QuestionTypeFreeform,
	}}
	return lastResp, nil
}

// buildResult creates a Result from the turn response.
func buildResult(turnResp *TurnResponse) *Result {
	if turnResp.Result == nil {
		return nil
	}
	return &Result{
		Data:    turnResp.Result.Data,
		Summary: turnResp.Result.Summary,
	}
}
