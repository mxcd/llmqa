package llmqa

import (
	"context"
	"encoding/json"
	"fmt"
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
	store, _ := setupTestStore(t)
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
	store, _ := setupTestStore(t)
	provider := &engineMockProvider{}
	customTTL := 2 * time.Hour

	engine := NewEngine(provider, store, WithTTL(customTTL))

	if engine.ttl != customTTL {
		t.Errorf("expected TTL %v, got %v", customTTL, engine.ttl)
	}
}

func TestEngineStartReturnsSessionIDAndQuestions(t *testing.T) {
	store, _ := setupTestStore(t)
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

	sessionID, questions, err := engine.Start(ctx, goal)

	if err != nil {
		t.Fatalf("Start returned error: %v", err)
	}
	if sessionID == "" {
		t.Fatal("expected non-empty session ID")
	}
	// Session ID should look like a UUID (36 chars with dashes)
	if len(sessionID) != 36 {
		t.Errorf("expected UUID-format session ID (36 chars), got %d chars: %q", len(sessionID), sessionID)
	}
	if len(questions) != 1 {
		t.Fatalf("expected 1 question, got %d", len(questions))
	}
	if questions[0].Text != "What is your name?" {
		t.Errorf("expected question text 'What is your name?', got %q", questions[0].Text)
	}
}

func TestEngineStartSavesSession(t *testing.T) {
	store, _ := setupTestStore(t)
	provider := &engineMockProvider{
		responses: []*TurnResponse{
			{
				Questions: []Question{
					{Text: "What do you do?", Type: QuestionTypeFreeform},
				},
				Progress: 15,
			},
		},
	}
	engine := NewEngine(provider, store)
	ctx := context.Background()

	type TestResult struct {
		Job string `json:"job"`
	}
	goal := &Goal{
		Description:  "Collect job info",
		ResultSchema: TestResult{},
	}

	sessionID, _, err := engine.Start(ctx, goal)
	if err != nil {
		t.Fatalf("Start returned error: %v", err)
	}

	// Retrieve session from store
	session, err := store.Get(ctx, sessionID)
	if err != nil {
		t.Fatalf("failed to get session from store: %v", err)
	}

	if session.ID != sessionID {
		t.Errorf("expected session ID %q, got %q", sessionID, session.ID)
	}
	if session.Status != SessionStatusActive {
		t.Errorf("expected status active, got %q", session.Status)
	}
	if session.Progress != 15 {
		t.Errorf("expected progress 15, got %d", session.Progress)
	}
	if session.GoalDescription != "Collect job info" {
		t.Errorf("expected goal description 'Collect job info', got %q", session.GoalDescription)
	}
	if len(session.ResultSchemaJSON) == 0 {
		t.Error("expected non-empty ResultSchemaJSON")
	}
	if len(session.LastQuestions) != 1 {
		t.Fatalf("expected 1 last question, got %d", len(session.LastQuestions))
	}
}

func TestEngineSubmitReturnsNextQuestions(t *testing.T) {
	store, _ := setupTestStore(t)
	provider := &engineMockProvider{
		responses: []*TurnResponse{
			{
				Questions: []Question{
					{Text: "What is your name?", Type: QuestionTypeFreeform},
				},
				Progress: 20,
			},
			{
				Questions: []Question{
					{Text: "What is your age?", Type: QuestionTypeFreeform},
				},
				Progress: 50,
			},
		},
	}
	engine := NewEngine(provider, store)
	ctx := context.Background()

	goal := &Goal{Description: "Collect info", ResultSchema: struct{ Name string }{}}
	sessionID, _, err := engine.Start(ctx, goal)
	if err != nil {
		t.Fatalf("Start error: %v", err)
	}

	resp, err := engine.Submit(ctx, sessionID, "Alice")
	if err != nil {
		t.Fatalf("Submit error: %v", err)
	}

	if len(resp.Questions) != 1 {
		t.Fatalf("expected 1 question, got %d", len(resp.Questions))
	}
	if resp.Questions[0].Text != "What is your age?" {
		t.Errorf("expected question 'What is your age?', got %q", resp.Questions[0].Text)
	}
	if resp.Progress != 50 {
		t.Errorf("expected progress 50, got %d", resp.Progress)
	}
}

func TestEngineSubmitAppendsMessages(t *testing.T) {
	store, _ := setupTestStore(t)
	provider := &engineMockProvider{
		responses: []*TurnResponse{
			{
				Questions: []Question{
					{Text: "What is your name?", Type: QuestionTypeFreeform},
				},
				Progress: 20,
			},
			{
				Questions: []Question{
					{Text: "What is your age?", Type: QuestionTypeFreeform},
				},
				Progress: 50,
			},
		},
	}
	engine := NewEngine(provider, store)
	ctx := context.Background()

	goal := &Goal{Description: "Collect info", ResultSchema: struct{ Name string }{}}
	sessionID, _, err := engine.Start(ctx, goal)
	if err != nil {
		t.Fatalf("Start error: %v", err)
	}

	_, err = engine.Submit(ctx, sessionID, "Alice")
	if err != nil {
		t.Fatalf("Submit error: %v", err)
	}

	// Verify messages in session
	session, err := store.Get(ctx, sessionID)
	if err != nil {
		t.Fatalf("failed to get session: %v", err)
	}

	if len(session.Messages) != 2 {
		t.Fatalf("expected 2 messages, got %d", len(session.Messages))
	}
	if session.Messages[0].Role != "assistant" {
		t.Errorf("expected first message role 'assistant', got %q", session.Messages[0].Role)
	}
	if session.Messages[1].Role != "user" {
		t.Errorf("expected second message role 'user', got %q", session.Messages[1].Role)
	}
	if session.Messages[1].Content != "Alice" {
		t.Errorf("expected user message 'Alice', got %q", session.Messages[1].Content)
	}
}

func TestEngineSubmitMultipleChoiceMapping(t *testing.T) {
	store, _ := setupTestStore(t)
	provider := &engineMockProvider{
		responses: []*TurnResponse{
			{
				Questions: []Question{
					{Text: "Pick a color:", Type: QuestionTypeMultipleChoice, Options: []string{"Red", "Green", "Blue"}},
				},
				Progress: 20,
			},
			{
				Questions: []Question{
					{Text: "Next question?", Type: QuestionTypeFreeform},
				},
				Progress: 50,
			},
		},
	}
	engine := NewEngine(provider, store)
	ctx := context.Background()

	goal := &Goal{Description: "Color test", ResultSchema: struct{ Color string }{}}
	sessionID, _, err := engine.Start(ctx, goal)
	if err != nil {
		t.Fatalf("Start error: %v", err)
	}

	// Submit "1" which should map to "Green"
	_, err = engine.Submit(ctx, sessionID, "1")
	if err != nil {
		t.Fatalf("Submit error: %v", err)
	}

	session, err := store.Get(ctx, sessionID)
	if err != nil {
		t.Fatalf("failed to get session: %v", err)
	}

	if len(session.Messages) < 2 {
		t.Fatalf("expected at least 2 messages, got %d", len(session.Messages))
	}
	// User message should contain mapped option text "Green"
	if session.Messages[1].Content != "Green" {
		t.Errorf("expected mapped answer 'Green', got %q", session.Messages[1].Content)
	}
}

func TestEngineSubmitInvalidMCIndex(t *testing.T) {
	store, _ := setupTestStore(t)
	provider := &engineMockProvider{
		responses: []*TurnResponse{
			{
				Questions: []Question{
					{Text: "Pick one:", Type: QuestionTypeMultipleChoice, Options: []string{"A", "B"}},
				},
				Progress: 20,
			},
			{
				Questions: []Question{
					{Text: "Next?", Type: QuestionTypeFreeform},
				},
				Progress: 50,
			},
		},
	}
	engine := NewEngine(provider, store)
	ctx := context.Background()

	goal := &Goal{Description: "MC test", ResultSchema: struct{ Val string }{}}
	sessionID, _, err := engine.Start(ctx, goal)
	if err != nil {
		t.Fatalf("Start error: %v", err)
	}

	// Submit "99" which is out of bounds, should pass through as-is
	_, err = engine.Submit(ctx, sessionID, "99")
	if err != nil {
		t.Fatalf("Submit error: %v", err)
	}

	session, err := store.Get(ctx, sessionID)
	if err != nil {
		t.Fatalf("failed to get session: %v", err)
	}

	if session.Messages[1].Content != "99" {
		t.Errorf("expected passthrough '99', got %q", session.Messages[1].Content)
	}
}

func TestEngineSubmitFreeformPassthrough(t *testing.T) {
	store, _ := setupTestStore(t)
	provider := &engineMockProvider{
		responses: []*TurnResponse{
			{
				Questions: []Question{
					{Text: "Tell me about yourself:", Type: QuestionTypeFreeform},
				},
				Progress: 20,
			},
			{
				Questions: []Question{
					{Text: "Next?", Type: QuestionTypeFreeform},
				},
				Progress: 50,
			},
		},
	}
	engine := NewEngine(provider, store)
	ctx := context.Background()

	goal := &Goal{Description: "Freeform test", ResultSchema: struct{ Info string }{}}
	sessionID, _, err := engine.Start(ctx, goal)
	if err != nil {
		t.Fatalf("Start error: %v", err)
	}

	_, err = engine.Submit(ctx, sessionID, "I like pizza")
	if err != nil {
		t.Fatalf("Submit error: %v", err)
	}

	session, err := store.Get(ctx, sessionID)
	if err != nil {
		t.Fatalf("failed to get session: %v", err)
	}

	if session.Messages[1].Content != "I like pizza" {
		t.Errorf("expected passthrough 'I like pizza', got %q", session.Messages[1].Content)
	}
}

func TestEngineProgressMonotonic(t *testing.T) {
	store, _ := setupTestStore(t)
	provider := &engineMockProvider{
		responses: []*TurnResponse{
			{
				Questions: []Question{{Text: "Q1?", Type: QuestionTypeFreeform}},
				Progress:  50,
			},
			{
				Questions: []Question{{Text: "Q2?", Type: QuestionTypeFreeform}},
				Progress:  30, // lower than 50 -- should be clamped
			},
		},
	}
	engine := NewEngine(provider, store)
	ctx := context.Background()

	goal := &Goal{Description: "Monotonic test", ResultSchema: struct{ X string }{}}
	sessionID, _, err := engine.Start(ctx, goal)
	if err != nil {
		t.Fatalf("Start error: %v", err)
	}

	resp, err := engine.Submit(ctx, sessionID, "answer")
	if err != nil {
		t.Fatalf("Submit error: %v", err)
	}

	if resp.Progress != 50 {
		t.Errorf("expected monotonic progress 50, got %d", resp.Progress)
	}
}

func TestEngineAutoFinalizeAt100(t *testing.T) {
	store, _ := setupTestStore(t)
	provider := &engineMockProvider{
		responses: []*TurnResponse{
			{
				Questions: []Question{{Text: "Q1?", Type: QuestionTypeFreeform}},
				Progress:  50,
			},
			{
				Questions: nil,
				Progress:  100,
				Result: &TurnResult{
					Data:    json.RawMessage(`{"name":"Alice"}`),
					Summary: "Collected user name",
				},
			},
		},
	}
	engine := NewEngine(provider, store)
	ctx := context.Background()

	goal := &Goal{Description: "Finalize test", ResultSchema: struct{ Name string }{}}
	sessionID, _, err := engine.Start(ctx, goal)
	if err != nil {
		t.Fatalf("Start error: %v", err)
	}

	resp, err := engine.Submit(ctx, sessionID, "Alice")
	if err != nil {
		t.Fatalf("Submit error: %v", err)
	}

	if !resp.Done {
		t.Error("expected Done=true")
	}
	if resp.Result == nil {
		t.Fatal("expected non-nil Result")
	}
	if resp.Result.Summary != "Collected user name" {
		t.Errorf("expected summary 'Collected user name', got %q", resp.Result.Summary)
	}
	// Result.Data should contain the raw JSON
	resultData, ok := resp.Result.Data.(json.RawMessage)
	if !ok {
		t.Fatalf("expected Result.Data to be json.RawMessage, got %T", resp.Result.Data)
	}
	if string(resultData) != `{"name":"Alice"}` {
		t.Errorf("expected data '{\"name\":\"Alice\"}', got %q", string(resultData))
	}

	// Verify session is marked done
	session, err := store.Get(ctx, sessionID)
	if err != nil {
		t.Fatalf("failed to get session: %v", err)
	}
	if session.Status != SessionStatusDone {
		t.Errorf("expected session status done, got %q", session.Status)
	}
}

func TestEngineSubmitToFinalizedSessionReturnsError(t *testing.T) {
	store, _ := setupTestStore(t)
	provider := &engineMockProvider{
		responses: []*TurnResponse{
			{
				Questions: []Question{{Text: "Q1?", Type: QuestionTypeFreeform}},
				Progress:  50,
			},
			{
				Questions: nil,
				Progress:  100,
				Result: &TurnResult{
					Data:    json.RawMessage(`{"x":"y"}`),
					Summary: "done",
				},
			},
		},
	}
	engine := NewEngine(provider, store)
	ctx := context.Background()

	goal := &Goal{Description: "Finalized test", ResultSchema: struct{ X string }{}}
	sessionID, _, err := engine.Start(ctx, goal)
	if err != nil {
		t.Fatalf("Start error: %v", err)
	}

	// Finalize
	_, err = engine.Submit(ctx, sessionID, "answer")
	if err != nil {
		t.Fatalf("Submit error: %v", err)
	}

	// Submit again should error
	_, err = engine.Submit(ctx, sessionID, "another answer")
	if err == nil {
		t.Fatal("expected error when submitting to finalized session")
	}
	if err.Error() != "llmqa: session already finalized" {
		t.Errorf("expected 'llmqa: session already finalized' error, got %q", err.Error())
	}
}

func TestEngineSubmitNonExistentSession(t *testing.T) {
	store, _ := setupTestStore(t)
	provider := &engineMockProvider{}
	engine := NewEngine(provider, store)
	ctx := context.Background()

	_, err := engine.Submit(ctx, "nonexistent-id", "answer")
	if err == nil {
		t.Fatal("expected error for non-existent session")
	}
	if !contains(err.Error(), "session not found") {
		t.Errorf("expected error containing 'session not found', got %q", err.Error())
	}
}

func TestEngineConcurrentSessions(t *testing.T) {
	store, _ := setupTestStore(t)

	// Each goroutine gets its own set of responses
	var mu sync.Mutex
	callCount := 0
	responses1 := []*TurnResponse{
		{Questions: []Question{{Text: "Q-A?", Type: QuestionTypeFreeform}}, Progress: 30},
		{Questions: []Question{{Text: "Q-A2?", Type: QuestionTypeFreeform}}, Progress: 60},
	}
	responses2 := []*TurnResponse{
		{Questions: []Question{{Text: "Q-B?", Type: QuestionTypeFreeform}}, Progress: 40},
		{Questions: []Question{{Text: "Q-B2?", Type: QuestionTypeFreeform}}, Progress: 80},
	}

	provider := &engineMockProvider{
		responses: append(responses1, responses2...),
	}
	// Override with interleaving provider
	_ = provider // will create a custom one
	type indexedProvider struct {
		mu        sync.Mutex
		calls     int
		responses [][]*TurnResponse
		indices   []int
	}
	iProvider := &indexedProvider{
		responses: [][]*TurnResponse{responses1, responses2},
		indices:   []int{0, 0},
	}
	_ = iProvider
	_ = mu
	_ = callCount

	// Simpler approach: just use two separate providers but same store
	provider1 := &engineMockProvider{responses: responses1}
	provider2 := &engineMockProvider{responses: responses2}

	engine1 := NewEngine(provider1, store)
	engine2 := NewEngine(provider2, store)

	ctx := context.Background()
	var wg sync.WaitGroup
	var sessionID1, sessionID2 string
	var err1, err2 error
	var resp1, resp2 *SubmitResponse

	wg.Add(2)
	go func() {
		defer wg.Done()
		var qs []Question
		sessionID1, qs, err1 = engine1.Start(ctx, &Goal{Description: "Goal A", ResultSchema: struct{ A string }{}})
		if err1 != nil || len(qs) == 0 {
			return
		}
		resp1, err1 = engine1.Submit(ctx, sessionID1, "answer-a")
	}()
	go func() {
		defer wg.Done()
		var qs []Question
		sessionID2, qs, err2 = engine2.Start(ctx, &Goal{Description: "Goal B", ResultSchema: struct{ B string }{}})
		if err2 != nil || len(qs) == 0 {
			return
		}
		resp2, err2 = engine2.Submit(ctx, sessionID2, "answer-b")
	}()
	wg.Wait()

	if err1 != nil {
		t.Fatalf("session 1 error: %v", err1)
	}
	if err2 != nil {
		t.Fatalf("session 2 error: %v", err2)
	}
	if sessionID1 == sessionID2 {
		t.Error("expected different session IDs")
	}
	if resp1.Progress != 60 {
		t.Errorf("expected session 1 progress 60, got %d", resp1.Progress)
	}
	if resp2.Progress != 80 {
		t.Errorf("expected session 2 progress 80, got %d", resp2.Progress)
	}
}

func TestEngineQuestionTypeConsistency(t *testing.T) {
	// Mock provider returns freeform-only questions
	store, _ := setupTestStore(t)
	provider := &engineMockProvider{
		responses: []*TurnResponse{
			{
				Questions: []Question{
					{Text: "Q1?", Type: QuestionTypeFreeform},
					{Text: "Q2?", Type: QuestionTypeFreeform},
				},
				Progress: 30,
			},
		},
	}
	engine := NewEngine(provider, store)
	ctx := context.Background()

	_, questions, err := engine.Start(ctx, &Goal{Description: "Type test", ResultSchema: struct{ X string }{}})
	if err != nil {
		t.Fatalf("Start error: %v", err)
	}

	for i, q := range questions {
		if q.Type != QuestionTypeFreeform {
			t.Errorf("question %d: expected freeform, got %q", i, q.Type)
		}
	}
}

func TestEngineStartProviderError(t *testing.T) {
	store, _ := setupTestStore(t)
	// Provider with no responses will return error
	provider := &engineMockProvider{responses: nil}
	engine := NewEngine(provider, store)
	ctx := context.Background()

	sessionID, questions, err := engine.Start(ctx, &Goal{Description: "Error test", ResultSchema: struct{ X string }{}})
	if err == nil {
		t.Fatal("expected error from provider")
	}
	if sessionID != "" {
		t.Errorf("expected empty session ID on error, got %q", sessionID)
	}
	if questions != nil {
		t.Errorf("expected nil questions on error, got %v", questions)
	}

	// No session should be saved
	// We can't easily check this without knowing the session ID
}

func TestEngineMultiTurnFullLifecycle(t *testing.T) {
	store, _ := setupTestStore(t)
	provider := &engineMockProvider{
		responses: []*TurnResponse{
			{
				Questions: []Question{{Text: "What is your name?", Type: QuestionTypeFreeform}},
				Progress:  33,
			},
			{
				Questions: []Question{{Text: "What is your age?", Type: QuestionTypeFreeform}},
				Progress:  66,
			},
			{
				Questions: nil,
				Progress:  100,
				Result: &TurnResult{
					Data:    json.RawMessage(`{"name":"Alice","age":30}`),
					Summary: "Collected name and age",
				},
			},
		},
	}
	engine := NewEngine(provider, store)
	ctx := context.Background()

	type UserInfo struct {
		Name string `json:"name"`
		Age  int    `json:"age"`
	}

	// Turn 1: Start
	sessionID, questions, err := engine.Start(ctx, &Goal{
		Description:  "Collect user info",
		ResultSchema: UserInfo{},
	})
	if err != nil {
		t.Fatalf("Start error: %v", err)
	}
	if len(questions) != 1 {
		t.Fatalf("expected 1 question, got %d", len(questions))
	}

	// Turn 2: Submit answer
	resp, err := engine.Submit(ctx, sessionID, "Alice")
	if err != nil {
		t.Fatalf("Submit 1 error: %v", err)
	}
	if resp.Done {
		t.Error("expected not done after first submit")
	}
	if resp.Progress != 66 {
		t.Errorf("expected progress 66, got %d", resp.Progress)
	}

	// Turn 3: Submit final answer -> auto-finalize
	resp, err = engine.Submit(ctx, sessionID, "30")
	if err != nil {
		t.Fatalf("Submit 2 error: %v", err)
	}
	if !resp.Done {
		t.Error("expected Done=true after 100% progress")
	}
	if resp.Result == nil {
		t.Fatal("expected non-nil Result")
	}
	if resp.Result.Summary != "Collected name and age" {
		t.Errorf("expected summary 'Collected name and age', got %q", resp.Result.Summary)
	}
	if resp.Progress != 100 {
		t.Errorf("expected progress 100, got %d", resp.Progress)
	}
}

// Helper function
func contains(s, substr string) bool {
	return len(s) >= len(substr) && (s == substr || len(s) > 0 && containsSubstr(s, substr))
}

func containsSubstr(s, substr string) bool {
	for i := 0; i <= len(s)-len(substr); i++ {
		if s[i:i+len(substr)] == substr {
			return true
		}
	}
	return false
}
