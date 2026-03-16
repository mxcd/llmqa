package llmqa

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"
	"sync"
	"testing"
	"time"
)

// engineMockProvider implements Provider for engine tests with multi-response support.
type engineMockProvider struct {
	responses []*TurnResponse
	callIndex int
	requests  []*GenerateRequest
	mu        sync.Mutex
}

func (m *engineMockProvider) GenerateQuestions(ctx context.Context, req *GenerateRequest) (*TurnResponse, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.requests = append(m.requests, req)
	if m.callIndex >= len(m.responses) {
		return nil, fmt.Errorf("mock provider: no more responses (call %d)", m.callIndex)
	}
	resp := m.responses[m.callIndex]
	m.callIndex++
	return resp, nil
}

func TestNewEngineDefaults(t *testing.T) {
	store := NewMemoryStore()
	provider := &engineMockProvider{}

	engine := NewEngine(provider, store)

	if engine == nil {
		t.Fatal("expected non-nil engine")
	}
	if engine.ttl != 24*time.Hour {
		t.Errorf("expected default TTL of 24h, got %v", engine.ttl)
	}
}

func TestWithTTLOption(t *testing.T) {
	store := NewMemoryStore()
	provider := &engineMockProvider{}
	customTTL := 2 * time.Hour

	engine := NewEngine(provider, store, WithTTL(customTTL))

	if engine.ttl != customTTL {
		t.Errorf("expected TTL %v, got %v", customTTL, engine.ttl)
	}
}

func TestEngineStartReturnsSessionIDAndQuestions(t *testing.T) {
	store := NewMemoryStore()
	provider := &engineMockProvider{
		responses: []*TurnResponse{
			{
				Questions: []Question{
					{Text: "What is your name?", Type: QuestionTypeFreeform},
				},
				Progress: 10,
			},
		},
	}
	engine := NewEngine(provider, store)
	ctx := context.Background()

	type TestResult struct {
		Name string `json:"name"`
	}
	goal := &Goal{
		Description:  "Collect user info",
		ResultSchema: TestResult{},
	}

	sessionID, resp, err := engine.Start(ctx, goal)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if sessionID == "" {
		t.Error("expected non-empty session ID")
	}
	if len(resp.Questions) != 1 {
		t.Fatalf("expected 1 question, got %d", len(resp.Questions))
	}
	if resp.Questions[0].Text != "What is your name?" {
		t.Errorf("unexpected question text: %q", resp.Questions[0].Text)
	}
}

func TestEngineStartSavesSession(t *testing.T) {
	store := NewMemoryStore()
	provider := &engineMockProvider{
		responses: []*TurnResponse{
			{
				Questions: []Question{
					{Text: "What is your name?", Type: QuestionTypeFreeform},
				},
				Progress: 10,
			},
		},
	}
	engine := NewEngine(provider, store)
	ctx := context.Background()

	type TestResult struct {
		Name string `json:"name"`
	}
	goal := &Goal{
		Description:  "Collect user info",
		ResultSchema: TestResult{},
	}

	sessionID, _, err := engine.Start(ctx, goal)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	session, err := store.Get(ctx, sessionID)
	if err != nil {
		t.Fatalf("session not found in store: %v", err)
	}

	if session.ID != sessionID {
		t.Errorf("expected session ID %q, got %q", sessionID, session.ID)
	}
	if session.GoalDescription != "Collect user info" {
		t.Errorf("expected goal description 'Collect user info', got %q", session.GoalDescription)
	}
	if session.Status != SessionStatusActive {
		t.Errorf("expected status %q, got %q", SessionStatusActive, session.Status)
	}
	if session.Progress != 10 {
		t.Errorf("expected progress 10, got %d", session.Progress)
	}
	if len(session.LastQuestions) != 1 {
		t.Errorf("expected 1 last question, got %d", len(session.LastQuestions))
	}
}

func TestEngineSubmitReturnsNextQuestions(t *testing.T) {
	store := NewMemoryStore()
	provider := &engineMockProvider{
		responses: []*TurnResponse{
			// Start response
			{
				Questions: []Question{
					{Text: "What is your name?", Type: QuestionTypeFreeform},
				},
				Progress: 10,
			},
			// Submit response
			{
				Questions: []Question{
					{Text: "What is your age?", Type: QuestionTypeFreeform},
				},
				Progress: 40,
			},
		},
	}
	engine := NewEngine(provider, store)
	ctx := context.Background()

	goal := &Goal{
		Description:  "Collect user info",
		ResultSchema: struct{ Name string }{},
	}

	sessionID, _, err := engine.Start(ctx, goal)
	if err != nil {
		t.Fatalf("Start failed: %v", err)
	}

	resp, err := engine.Submit(ctx, sessionID, "Alice")
	if err != nil {
		t.Fatalf("Submit failed: %v", err)
	}

	if len(resp.Questions) != 1 {
		t.Fatalf("expected 1 question, got %d", len(resp.Questions))
	}
	if resp.Questions[0].Text != "What is your age?" {
		t.Errorf("unexpected question: %q", resp.Questions[0].Text)
	}
	if resp.Progress != 40 {
		t.Errorf("expected progress 40, got %d", resp.Progress)
	}
	if resp.Done {
		t.Error("expected Done to be false")
	}
}

func TestEngineSubmitAppendsMessages(t *testing.T) {
	store := NewMemoryStore()
	provider := &engineMockProvider{
		responses: []*TurnResponse{
			{
				Questions: []Question{
					{Text: "What is your name?", Type: QuestionTypeFreeform},
				},
				Progress: 10,
			},
			{
				Questions: []Question{
					{Text: "What is your age?", Type: QuestionTypeFreeform},
				},
				Progress: 40,
			},
		},
	}
	engine := NewEngine(provider, store)
	ctx := context.Background()

	goal := &Goal{
		Description:  "Collect user info",
		ResultSchema: struct{ Name string }{},
	}

	sessionID, _, _ := engine.Start(ctx, goal)
	engine.Submit(ctx, sessionID, "Alice")

	// Verify messages were appended
	session, _ := store.Get(ctx, sessionID)
	if len(session.Messages) != 2 {
		t.Fatalf("expected 2 messages (assistant + user), got %d", len(session.Messages))
	}
	if session.Messages[0].Role != "assistant" {
		t.Errorf("expected first message role 'assistant', got %q", session.Messages[0].Role)
	}
	if session.Messages[1].Role != "user" {
		t.Errorf("expected second message role 'user', got %q", session.Messages[1].Role)
	}
	if session.Messages[1].Content != "Alice" {
		t.Errorf("expected user content 'Alice', got %q", session.Messages[1].Content)
	}
}

func TestEngineSubmitMultipleChoiceMapping(t *testing.T) {
	store := NewMemoryStore()
	provider := &engineMockProvider{
		responses: []*TurnResponse{
			{
				Questions: []Question{
					{
						Text:    "Pick a color",
						Type:    QuestionTypeMultipleChoice,
						Options: []string{"Red", "Blue", "Green"},
					},
				},
				Progress: 10,
			},
			{
				Questions: []Question{
					{Text: "Why that color?", Type: QuestionTypeFreeform},
				},
				Progress: 50,
			},
		},
	}
	engine := NewEngine(provider, store)
	ctx := context.Background()

	goal := &Goal{
		Description:  "Color preference",
		ResultSchema: struct{ Color string }{},
	}

	sessionID, _, _ := engine.Start(ctx, goal)
	engine.Submit(ctx, sessionID, "1") // Should map to "Blue"

	session, _ := store.Get(ctx, sessionID)
	userMsg := session.Messages[1] // user message
	if userMsg.Content != "Blue" {
		t.Errorf("expected mapped answer 'Blue', got %q", userMsg.Content)
	}
}

func TestEngineSubmitInvalidMCIndex(t *testing.T) {
	store := NewMemoryStore()
	provider := &engineMockProvider{
		responses: []*TurnResponse{
			{
				Questions: []Question{
					{
						Text:    "Pick a color",
						Type:    QuestionTypeMultipleChoice,
						Options: []string{"Red", "Blue"},
					},
				},
				Progress: 10,
			},
			{
				Questions: []Question{
					{Text: "Next?", Type: QuestionTypeFreeform},
				},
				Progress: 30,
			},
		},
	}
	engine := NewEngine(provider, store)
	ctx := context.Background()

	goal := &Goal{
		Description:  "test",
		ResultSchema: struct{ X string }{},
	}

	sessionID, _, _ := engine.Start(ctx, goal)
	engine.Submit(ctx, sessionID, "99") // invalid index, passes through

	session, _ := store.Get(ctx, sessionID)
	if session.Messages[1].Content != "99" {
		t.Errorf("expected passthrough '99', got %q", session.Messages[1].Content)
	}
}

func TestEngineSubmitFreeformPassthrough(t *testing.T) {
	store := NewMemoryStore()
	provider := &engineMockProvider{
		responses: []*TurnResponse{
			{
				Questions: []Question{
					{Text: "What is your name?", Type: QuestionTypeFreeform},
				},
				Progress: 10,
			},
			{
				Questions: []Question{
					{Text: "Next?", Type: QuestionTypeFreeform},
				},
				Progress: 30,
			},
		},
	}
	engine := NewEngine(provider, store)
	ctx := context.Background()

	goal := &Goal{
		Description:  "test",
		ResultSchema: struct{ Name string }{},
	}

	sessionID, _, _ := engine.Start(ctx, goal)
	engine.Submit(ctx, sessionID, "Alice")

	session, _ := store.Get(ctx, sessionID)
	if session.Messages[1].Content != "Alice" {
		t.Errorf("expected 'Alice', got %q", session.Messages[1].Content)
	}
}

func TestEngineProgressMonotonic(t *testing.T) {
	store := NewMemoryStore()
	provider := &engineMockProvider{
		responses: []*TurnResponse{
			{Questions: []Question{{Text: "Q1", Type: QuestionTypeFreeform}}, Progress: 50},
			{Questions: []Question{{Text: "Q2", Type: QuestionTypeFreeform}}, Progress: 30}, // regresses
		},
	}
	engine := NewEngine(provider, store)
	ctx := context.Background()

	goal := &Goal{Description: "test", ResultSchema: struct{}{}}
	sessionID, _, _ := engine.Start(ctx, goal)

	resp, _ := engine.Submit(ctx, sessionID, "answer")
	if resp.Progress != 50 {
		t.Errorf("expected monotonic progress 50, got %d", resp.Progress)
	}
}

func TestEngineAutoFinalizeAt100(t *testing.T) {
	store := NewMemoryStore()
	provider := &engineMockProvider{
		responses: []*TurnResponse{
			{
				Questions: []Question{{Text: "Q1", Type: QuestionTypeFreeform}},
				Progress:  50,
			},
			{
				Questions: nil,
				Progress:  100,
				Result: &TurnResult{
					Data:    json.RawMessage(`{"name":"Alice"}`),
					Summary: "Collected user profile",
				},
			},
		},
	}
	engine := NewEngine(provider, store)
	ctx := context.Background()

	type Profile struct {
		Name string `json:"name"`
	}
	goal := &Goal{Description: "Collect profile", ResultSchema: Profile{}}

	sessionID, _, _ := engine.Start(ctx, goal)
	resp, err := engine.Submit(ctx, sessionID, "Alice")
	if err != nil {
		t.Fatalf("Submit failed: %v", err)
	}

	if !resp.Done {
		t.Error("expected Done to be true at 100%")
	}
	if resp.Progress != 100 {
		t.Errorf("expected progress 100, got %d", resp.Progress)
	}
	if resp.Result == nil {
		t.Fatal("expected Result to be non-nil")
	}
	if resp.Result.Summary != "Collected user profile" {
		t.Errorf("unexpected summary: %q", resp.Result.Summary)
	}

	// Verify session is marked done
	session, _ := store.Get(ctx, sessionID)
	if session.Status != SessionStatusDone {
		t.Errorf("expected session status %q, got %q", SessionStatusDone, session.Status)
	}
}

func TestEngineSubmitToFinalizedSessionReturnsError(t *testing.T) {
	store := NewMemoryStore()
	provider := &engineMockProvider{
		responses: []*TurnResponse{
			{
				Questions: []Question{{Text: "Q1", Type: QuestionTypeFreeform}},
				Progress:  50,
			},
			{
				Questions: nil,
				Progress:  100,
				Result: &TurnResult{
					Data:    json.RawMessage(`{}`),
					Summary: "done",
				},
			},
		},
	}
	engine := NewEngine(provider, store)
	ctx := context.Background()

	goal := &Goal{Description: "test", ResultSchema: struct{}{}}
	sessionID, _, _ := engine.Start(ctx, goal)
	engine.Submit(ctx, sessionID, "answer") // finalizes

	_, err := engine.Submit(ctx, sessionID, "more")
	if err == nil {
		t.Fatal("expected error for submit to finalized session")
	}
	if err.Error() != "llmqa: session already finalized" {
		t.Errorf("unexpected error: %v", err)
	}
}

func TestEngineSubmitNonExistentSession(t *testing.T) {
	store := NewMemoryStore()
	provider := &engineMockProvider{}
	engine := NewEngine(provider, store)

	_, err := engine.Submit(context.Background(), "nonexistent", "answer")
	if err == nil {
		t.Fatal("expected error for non-existent session")
	}
	if err.Error() != "llmqa: session not found" {
		t.Errorf("unexpected error: %v", err)
	}
}

func TestEngineConcurrentSessions(t *testing.T) {
	store := NewMemoryStore()
	provider := &engineMockProvider{
		responses: []*TurnResponse{
			{Questions: []Question{{Text: "Q1", Type: QuestionTypeFreeform}}, Progress: 10},
			{Questions: []Question{{Text: "Q2", Type: QuestionTypeFreeform}}, Progress: 20},
			{Questions: []Question{{Text: "A1", Type: QuestionTypeFreeform}}, Progress: 50},
			{Questions: []Question{{Text: "A2", Type: QuestionTypeFreeform}}, Progress: 60},
		},
	}
	engine := NewEngine(provider, store)
	ctx := context.Background()

	goal := &Goal{Description: "test", ResultSchema: struct{}{}}

	// Start two sessions
	id1, _, err1 := engine.Start(ctx, goal)
	id2, _, err2 := engine.Start(ctx, goal)
	if err1 != nil || err2 != nil {
		t.Fatalf("Start errors: %v, %v", err1, err2)
	}
	if id1 == id2 {
		t.Error("expected unique session IDs")
	}

	// Submit to both
	resp1, _ := engine.Submit(ctx, id1, "answer1")
	resp2, _ := engine.Submit(ctx, id2, "answer2")

	// Verify independent progress
	if resp1.Progress == resp2.Progress {
		t.Log("progress values happen to be equal, checking they are valid")
	}
	if resp1.Progress == 0 || resp2.Progress == 0 {
		t.Error("expected non-zero progress for both sessions")
	}
}

func TestEngineQuestionTypeConsistency(t *testing.T) {
	store := NewMemoryStore()
	provider := &engineMockProvider{
		responses: []*TurnResponse{
			{
				Questions: []Question{
					{Text: "Q1", Type: QuestionTypeFreeform},
					{Text: "Q2", Type: QuestionTypeMultipleChoice, Options: []string{"a", "b"}},
				},
				Progress: 10,
			},
		},
	}
	engine := NewEngine(provider, store)
	ctx := context.Background()

	goal := &Goal{Description: "test", ResultSchema: struct{}{}}
	_, resp, _ := engine.Start(ctx, goal)

	if resp.Questions[0].Type != QuestionTypeFreeform {
		t.Errorf("expected freeform, got %q", resp.Questions[0].Type)
	}
	if resp.Questions[1].Type != QuestionTypeMultipleChoice {
		t.Errorf("expected multiple_choice, got %q", resp.Questions[1].Type)
	}
	if len(resp.Questions[1].Options) != 2 {
		t.Errorf("expected 2 options, got %d", len(resp.Questions[1].Options))
	}
}

func TestEngineStartReturnsMessage(t *testing.T) {
	store := NewMemoryStore()
	provider := &engineMockProvider{
		responses: []*TurnResponse{
			{
				Message:   "Hey there! Let's learn about your job.",
				Questions: []Question{{Text: "What field do you work in?", Type: QuestionTypeFreeform}},
				Progress:  10,
			},
		},
	}
	engine := NewEngine(provider, store)
	ctx := context.Background()

	goal := &Goal{Description: "Collect job info", ResultSchema: struct{ Field string }{}}
	sessionID, resp, err := engine.Start(ctx, goal)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if resp.Message != "Hey there! Let's learn about your job." {
		t.Errorf("unexpected message: %q", resp.Message)
	}

	// Verify message is persisted in session
	session, _ := store.Get(ctx, sessionID)
	if session.LastMessage != "Hey there! Let's learn about your job." {
		t.Errorf("expected message in session, got %q", session.LastMessage)
	}
}

func TestEngineSubmitReturnsMessage(t *testing.T) {
	store := NewMemoryStore()
	provider := &engineMockProvider{
		responses: []*TurnResponse{
			{
				Message:   "Welcome!",
				Questions: []Question{{Text: "Name?", Type: QuestionTypeFreeform}},
				Progress:  10,
			},
			{
				Message:   "Nice to meet you, Alice! That's a great name.",
				Questions: []Question{{Text: "What do you do?", Type: QuestionTypeFreeform}},
				Progress:  40,
			},
		},
	}
	engine := NewEngine(provider, store)
	ctx := context.Background()

	goal := &Goal{Description: "test", ResultSchema: struct{ Name string }{}}
	sessionID, _, _ := engine.Start(ctx, goal)

	resp, err := engine.Submit(ctx, sessionID, "Alice")
	if err != nil {
		t.Fatalf("Submit failed: %v", err)
	}
	if resp.Message != "Nice to meet you, Alice! That's a great name." {
		t.Errorf("unexpected message: %q", resp.Message)
	}
}

func TestEngineMessageInConversationHistory(t *testing.T) {
	store := NewMemoryStore()
	provider := &engineMockProvider{
		responses: []*TurnResponse{
			{
				Message:   "Hey! Let's chat.",
				Questions: []Question{{Text: "Your name?", Type: QuestionTypeFreeform}},
				Progress:  10,
			},
			{
				Message:   "Great name!",
				Questions: []Question{{Text: "Age?", Type: QuestionTypeFreeform}},
				Progress:  40,
			},
		},
	}
	engine := NewEngine(provider, store)
	ctx := context.Background()

	goal := &Goal{Description: "test", ResultSchema: struct{ Name string }{}}
	sessionID, _, _ := engine.Start(ctx, goal)
	engine.Submit(ctx, sessionID, "Alice")

	session, _ := store.Get(ctx, sessionID)
	// Assistant message should include both the conversational message and the question
	assistantContent := session.Messages[0].Content
	if !strings.Contains(assistantContent, "Hey! Let's chat.") {
		t.Errorf("expected assistant message to contain greeting, got %q", assistantContent)
	}
	if !strings.Contains(assistantContent, "Your name?") {
		t.Errorf("expected assistant message to contain question, got %q", assistantContent)
	}
}

func TestEngineStartProviderError(t *testing.T) {
	store := NewMemoryStore()
	provider := &engineMockProvider{} // no responses = error
	engine := NewEngine(provider, store)
	ctx := context.Background()

	goal := &Goal{Description: "test", ResultSchema: struct{}{}}
	_, _, err := engine.Start(ctx, goal)
	if err == nil {
		t.Fatal("expected error when provider fails")
	}
}

func TestEngineMultiTurnFullLifecycle(t *testing.T) {
	store := NewMemoryStore()
	provider := &engineMockProvider{
		responses: []*TurnResponse{
			// Start
			{
				Questions: []Question{{Text: "What is your name?", Type: QuestionTypeFreeform}},
				Progress:  20,
			},
			// Turn 1
			{
				Questions: []Question{
					{Text: "What is your role?", Type: QuestionTypeMultipleChoice, Options: []string{"Dev", "PM", "Designer"}},
				},
				Progress: 50,
			},
			// Turn 2
			{
				Questions: []Question{{Text: "How long?", Type: QuestionTypeFreeform}},
				Progress:  75,
			},
			// Turn 3 (final)
			{
				Questions: nil,
				Progress:  100,
				Result: &TurnResult{
					Data:    json.RawMessage(`{"name":"Alice","role":"Dev","experience":"5 years"}`),
					Summary: "Collected full profile",
				},
			},
		},
	}
	engine := NewEngine(provider, store)
	ctx := context.Background()

	type Profile struct {
		Name       string `json:"name"`
		Role       string `json:"role"`
		Experience string `json:"experience"`
	}
	goal := &Goal{Description: "Collect job profile", ResultSchema: Profile{}}

	sessionID, startResp, err := engine.Start(ctx, goal)
	if err != nil {
		t.Fatalf("Start failed: %v", err)
	}
	if len(startResp.Questions) != 1 {
		t.Fatalf("expected 1 question, got %d", len(startResp.Questions))
	}

	// Turn 1: answer name
	resp, err := engine.Submit(ctx, sessionID, "Alice")
	if err != nil {
		t.Fatalf("Submit 1 failed: %v", err)
	}
	if resp.Done {
		t.Fatal("expected not done after turn 1")
	}

	// Turn 2: answer role via MC index
	resp, err = engine.Submit(ctx, sessionID, "0")
	if err != nil {
		t.Fatalf("Submit 2 failed: %v", err)
	}

	// Turn 3: answer experience
	resp, err = engine.Submit(ctx, sessionID, "5 years")
	if err != nil {
		t.Fatalf("Submit 3 failed: %v", err)
	}

	if !resp.Done {
		t.Error("expected Done after final turn")
	}
	if resp.Result == nil {
		t.Fatal("expected non-nil result")
	}
	if resp.Result.Summary != "Collected full profile" {
		t.Errorf("unexpected summary: %q", resp.Result.Summary)
	}
}

func TestEngineRetryOnNoQuestions(t *testing.T) {
	store := NewMemoryStore()
	provider := &engineMockProvider{
		responses: []*TurnResponse{
			// Start: normal
			{
				Message:   "Hello!",
				Questions: []Question{{Text: "Name?", Type: QuestionTypeFreeform}},
				Progress:  10,
			},
			// Submit attempt 1: message but no questions (LLM misbehaved)
			{
				Message:  "That's interesting!",
				Progress: 30,
			},
			// Submit retry: now includes a question
			{
				Message:   "That's interesting!",
				Questions: []Question{{Text: "What do you do?", Type: QuestionTypeFreeform}},
				Progress:  30,
			},
		},
	}
	engine := NewEngine(provider, store)
	ctx := context.Background()

	goal := &Goal{Description: "test", ResultSchema: struct{ Name string }{}}
	sessionID, _, err := engine.Start(ctx, goal)
	if err != nil {
		t.Fatalf("Start failed: %v", err)
	}

	resp, err := engine.Submit(ctx, sessionID, "Alice")
	if err != nil {
		t.Fatalf("Submit failed: %v", err)
	}
	if len(resp.Questions) == 0 {
		t.Fatal("expected questions after retry")
	}
	if resp.Questions[0].Text != "What do you do?" {
		t.Errorf("unexpected question: %q", resp.Questions[0].Text)
	}
}

func TestEngineFallbackQuestionAfterRetries(t *testing.T) {
	store := NewMemoryStore()
	// All responses have no questions — exhausts retries
	provider := &engineMockProvider{
		responses: []*TurnResponse{
			// Start: normal
			{
				Message:   "Hello!",
				Questions: []Question{{Text: "Name?", Type: QuestionTypeFreeform}},
				Progress:  10,
			},
			// Submit: no questions (attempt 0)
			{Message: "Cool!", Progress: 30},
			// retry 1
			{Message: "Cool!", Progress: 30},
			// retry 2
			{Message: "Cool!", Progress: 30},
		},
	}
	engine := NewEngine(provider, store)
	ctx := context.Background()

	goal := &Goal{Description: "test", ResultSchema: struct{ Name string }{}}
	sessionID, _, _ := engine.Start(ctx, goal)

	resp, err := engine.Submit(ctx, sessionID, "Alice")
	if err != nil {
		t.Fatalf("Submit failed: %v", err)
	}
	if len(resp.Questions) != 1 {
		t.Fatalf("expected 1 fallback question, got %d", len(resp.Questions))
	}
	if resp.Questions[0].Type != QuestionTypeFreeform {
		t.Errorf("expected freeform fallback, got %s", resp.Questions[0].Type)
	}
}

func TestEngineNoRetryAtFullProgress(t *testing.T) {
	store := NewMemoryStore()
	provider := &engineMockProvider{
		responses: []*TurnResponse{
			{
				Message:   "Hello!",
				Questions: []Question{{Text: "Name?", Type: QuestionTypeFreeform}},
				Progress:  10,
			},
			// 100% with no questions is valid (finalization)
			{
				Progress: 100,
				Result: &TurnResult{
					Data:    json.RawMessage(`{"name":"Alice"}`),
					Summary: "Done",
				},
			},
		},
	}
	engine := NewEngine(provider, store)
	ctx := context.Background()

	goal := &Goal{Description: "test", ResultSchema: struct{ Name string }{}}
	sessionID, _, _ := engine.Start(ctx, goal)

	resp, err := engine.Submit(ctx, sessionID, "Alice")
	if err != nil {
		t.Fatalf("Submit failed: %v", err)
	}
	if !resp.Done {
		t.Error("expected Done at 100%")
	}
	// Should NOT have triggered retry — only 2 provider calls total
	provider.mu.Lock()
	calls := len(provider.requests)
	provider.mu.Unlock()
	if calls != 2 {
		t.Errorf("expected 2 provider calls (no retry at 100%%), got %d", calls)
	}
}
