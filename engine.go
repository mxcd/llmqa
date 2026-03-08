package llmqa

import (
	"context"
	"errors"
	"fmt"
	"strconv"
	"strings"
	"time"

	"github.com/google/uuid"
	cache "github.com/mxcd/go-cache"
)

// Engine orchestrates multi-turn questionnaire sessions.
type Engine struct {
	provider                Provider
	store                   *cache.RedisStorageBackend[string, Session]
	ttl                     time.Duration
	inputScanningEnabled    bool
	outputValidationEnabled bool
}

// NewEngine creates a new Engine with default configuration.
func NewEngine(provider Provider, store *cache.RedisStorageBackend[string, Session], opts ...EngineOption) *Engine {
	e := &Engine{
		provider:                provider,
		store:                   store,
		ttl:                     24 * time.Hour,
		inputScanningEnabled:    true,
		outputValidationEnabled: true,
	}
	for _, opt := range opts {
		opt(e)
	}
	return e
}

// Start begins a new questionnaire session by generating the first set of questions.
func (e *Engine) Start(ctx context.Context, goal *Goal) (string, []Question, error) {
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

	turnResp, err := e.provider.GenerateQuestions(ctx, req)
	if err != nil {
		return "", nil, fmt.Errorf("llmqa: provider error: %w", err)
	}

	session := Session{
		ID:                 sessionID,
		GoalDescription:    goal.Description,
		ResultSchemaJSON:   resultSchemaJSON,
		Messages:           nil,
		Progress:           turnResp.Progress,
		Status:             SessionStatusActive,
		LastQuestions:       turnResp.Questions,
		CreatedAt:          time.Now().UTC(),
		PredefinedQuestions: goal.PredefinedQuestions,
		Strategy:           goal.Strategy,
	}

	if err := e.store.Set(ctx, sessionID, session); err != nil {
		return "", nil, fmt.Errorf("llmqa: failed to save session: %w", err)
	}

	return sessionID, turnResp.Questions, nil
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

	// Scan input for prompt injection
	if e.inputScanningEnabled {
		if err := ScanInput(mappedAnswer); err != nil {
			return nil, err
		}
	}

	// Append assistant message (formatted questions) and user message
	session.Messages = append(session.Messages,
		Message{Role: "assistant", Content: formatQuestionsAsText(session.LastQuestions)},
		Message{Role: "user", Content: mappedAnswer},
	)

	goal := &Goal{
		Description:        session.GoalDescription,
		PredefinedQuestions: session.PredefinedQuestions,
		Strategy:           session.Strategy,
	}

	req := &GenerateRequest{
		Goal:             goal,
		Messages:         session.Messages,
		ResultSchemaJSON: session.ResultSchemaJSON,
		SystemPrompt:     buildSystemPrompt(goal, session.ResultSchemaJSON),
	}

	turnResp, err := e.provider.GenerateQuestions(ctx, req)
	if err != nil {
		return nil, fmt.Errorf("llmqa: provider error: %w", err)
	}

	// Validate output for prompt leakage
	if e.outputValidationEnabled && !ValidateOutput(turnResp) {
		// Retry once
		turnResp, err = e.provider.GenerateQuestions(ctx, req)
		if err != nil {
			return nil, fmt.Errorf("llmqa: provider error: %w", err)
		}
		if !ValidateOutput(turnResp) {
			return nil, errors.New("llmqa: output validation failed: potential prompt leakage detected")
		}
	}

	// Track covered questions from LLM response
	if len(turnResp.CoveredQuestions) > 0 {
		session.CoveredQuestions = turnResp.CoveredQuestions
	}

	// Enforce monotonic progress
	session.Progress = enforceMonotonicProgress(session.Progress, turnResp.Progress)
	session.LastQuestions = turnResp.Questions

	resp := &SubmitResponse{
		Questions: turnResp.Questions,
		Progress:  session.Progress,
	}

	// Auto-finalize at 100%
	if session.Progress >= 100 {
		session.Status = SessionStatusDone
		resp.Done = true
		resp.Result = buildResult(turnResp)
	}

	// Force-finalize for predefined-only mode when exhausted
	if !resp.Done && session.Strategy == StrategyPredefined {
		allCovered := len(session.PredefinedQuestions) > 0 && len(session.CoveredQuestions) >= len(session.PredefinedQuestions)
		noQuestions := len(turnResp.Questions) == 0
		if allCovered || noQuestions {
			finalResp, err := e.forceFinalize(ctx, &session)
			if err != nil {
				return nil, err
			}
			resp = finalResp
		}
	}

	if err := e.store.Set(ctx, sessionID, session); err != nil {
		return nil, fmt.Errorf("llmqa: failed to save session: %w", err)
	}

	return resp, nil
}

// Finalize terminates an active session early and returns a best-effort result.
// If the session is already done, it returns the existing result idempotently.
func (e *Engine) Finalize(ctx context.Context, sessionID string) (*SubmitResponse, error) {
	sessionPtr, err := e.store.Get(ctx, sessionID)
	if err != nil {
		return nil, errors.New("llmqa: session not found")
	}
	session := *sessionPtr

	// Idempotent: return existing result if already done
	if session.Status == SessionStatusDone {
		return &SubmitResponse{
			Questions: nil,
			Progress:  session.Progress,
			Done:      true,
			Result:    session.Result,
		}, nil
	}

	goal := &Goal{
		Description:        session.GoalDescription,
		PredefinedQuestions: session.PredefinedQuestions,
		Strategy:           session.Strategy,
	}

	req := &GenerateRequest{
		Goal:             goal,
		Messages:         session.Messages,
		ResultSchemaJSON: session.ResultSchemaJSON,
		SystemPrompt:     buildFinalizationPrompt(goal, session.ResultSchemaJSON),
	}

	turnResp, err := e.provider.GenerateQuestions(ctx, req)
	if err != nil {
		return nil, fmt.Errorf("llmqa: provider error: %w", err)
	}

	// Validate output for prompt leakage
	if e.outputValidationEnabled && !ValidateOutput(turnResp) {
		turnResp, err = e.provider.GenerateQuestions(ctx, req)
		if err != nil {
			return nil, fmt.Errorf("llmqa: provider error: %w", err)
		}
		if !ValidateOutput(turnResp) {
			return nil, errors.New("llmqa: output validation failed: potential prompt leakage detected")
		}
	}

	session.Status = SessionStatusDone
	session.Progress = 100
	result := buildResult(turnResp)
	session.Result = result

	if err := e.store.Set(ctx, sessionID, session); err != nil {
		return nil, fmt.Errorf("llmqa: failed to save session: %w", err)
	}

	return &SubmitResponse{
		Questions: nil,
		Progress:  100,
		Done:      true,
		Result:    result,
	}, nil
}

// forceFinalize performs a finalization LLM call for predefined-only exhaustion.
// It mutates the session status and result in-place (caller saves).
func (e *Engine) forceFinalize(ctx context.Context, session *Session) (*SubmitResponse, error) {
	goal := &Goal{
		Description:        session.GoalDescription,
		PredefinedQuestions: session.PredefinedQuestions,
		Strategy:           session.Strategy,
	}

	req := &GenerateRequest{
		Goal:             goal,
		Messages:         session.Messages,
		ResultSchemaJSON: session.ResultSchemaJSON,
		SystemPrompt:     buildFinalizationPrompt(goal, session.ResultSchemaJSON),
	}

	turnResp, err := e.provider.GenerateQuestions(ctx, req)
	if err != nil {
		return nil, fmt.Errorf("llmqa: provider error: %w", err)
	}

	// Validate output for prompt leakage
	if e.outputValidationEnabled && !ValidateOutput(turnResp) {
		turnResp, err = e.provider.GenerateQuestions(ctx, req)
		if err != nil {
			return nil, fmt.Errorf("llmqa: provider error: %w", err)
		}
		if !ValidateOutput(turnResp) {
			return nil, errors.New("llmqa: output validation failed: potential prompt leakage detected")
		}
	}

	session.Status = SessionStatusDone
	session.Progress = 100
	result := buildResult(turnResp)
	session.Result = result

	return &SubmitResponse{
		Questions: nil,
		Progress:  100,
		Done:      true,
		Result:    result,
	}, nil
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

// formatQuestionsAsText formats questions as readable text for conversation history.
func formatQuestionsAsText(questions []Question) string {
	var parts []string
	for i, q := range questions {
		prefix := fmt.Sprintf("Q%d: %s", i+1, q.Text)
		if q.Type == QuestionTypeMultipleChoice && len(q.Options) > 0 {
			var opts []string
			for j, opt := range q.Options {
				opts = append(opts, fmt.Sprintf("  %d) %s", j, opt))
			}
			prefix += "\n" + strings.Join(opts, "\n")
		}
		parts = append(parts, prefix)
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
