package llmqa

import (
	"encoding/json"
	"testing"
)

func TestGoalConstruction(t *testing.T) {
	type Profile struct {
		Name string `json:"name"`
		Age  int    `json:"age"`
	}
	g := Goal{
		Description:  "Collect user diet preferences",
		ResultSchema: Profile{},
	}
	if g.Description != "Collect user diet preferences" {
		t.Errorf("expected Description to be set, got %q", g.Description)
	}
	if g.ResultSchema == nil {
		t.Error("expected ResultSchema to be non-nil")
	}
}

func TestQuestionFreeform(t *testing.T) {
	q := Question{
		Text: "What is your name?",
		Type: QuestionTypeFreeform,
	}
	if q.Type != QuestionTypeFreeform {
		t.Errorf("expected type %q, got %q", QuestionTypeFreeform, q.Type)
	}
	if q.Options != nil {
		t.Error("expected Options to be nil for freeform question")
	}
}

func TestQuestionMultipleChoice(t *testing.T) {
	q := Question{
		Text:    "Pick a color",
		Type:    QuestionTypeMultipleChoice,
		Options: []string{"red", "blue", "green"},
	}
	if q.Type != QuestionTypeMultipleChoice {
		t.Errorf("expected type %q, got %q", QuestionTypeMultipleChoice, q.Type)
	}
	if len(q.Options) != 3 {
		t.Errorf("expected 3 options, got %d", len(q.Options))
	}
}

func TestTurnResponseHoldsQuestions(t *testing.T) {
	original := TurnResponse{
		Questions: []Question{
			{Text: "What is your name?", Type: QuestionTypeFreeform},
			{Text: "Pick a color", Type: QuestionTypeMultipleChoice, Options: []string{"red", "blue"}},
		},
	}

	data, err := json.Marshal(original)
	if err != nil {
		t.Fatalf("marshal failed: %v", err)
	}

	var decoded TurnResponse
	if err := json.Unmarshal(data, &decoded); err != nil {
		t.Fatalf("unmarshal failed: %v", err)
	}

	if len(decoded.Questions) != 2 {
		t.Fatalf("expected 2 questions, got %d", len(decoded.Questions))
	}
	if decoded.Questions[0].Text != "What is your name?" {
		t.Errorf("unexpected text: %q", decoded.Questions[0].Text)
	}
	if decoded.Questions[1].Options == nil {
		t.Error("expected Options to survive round-trip")
	}
}

func TestResultStruct(t *testing.T) {
	type Profile struct {
		Name string
		Age  int
	}
	r := Result{
		Data:    Profile{Name: "Alice", Age: 30},
		Summary: "# Summary\nUser profile collected.",
	}
	if r.Summary != "# Summary\nUser profile collected." {
		t.Errorf("unexpected summary: %q", r.Summary)
	}
	p, ok := r.Data.(Profile)
	if !ok {
		t.Fatal("expected Data to be Profile")
	}
	if p.Name != "Alice" {
		t.Errorf("unexpected name: %q", p.Name)
	}
}

func TestTurnResponseProgressAndResult(t *testing.T) {
	original := TurnResponse{
		Questions: []Question{
			{Text: "How are you?", Type: QuestionTypeFreeform},
		},
		Progress: 42,
		Result: &TurnResult{
			Data:    json.RawMessage(`{"name":"Alice"}`),
			Summary: "Collected profile data",
		},
	}

	data, err := json.Marshal(original)
	if err != nil {
		t.Fatalf("marshal failed: %v", err)
	}

	var decoded TurnResponse
	if err := json.Unmarshal(data, &decoded); err != nil {
		t.Fatalf("unmarshal failed: %v", err)
	}

	if decoded.Progress != 42 {
		t.Errorf("expected progress 42, got %d", decoded.Progress)
	}
	if decoded.Result == nil {
		t.Fatal("expected result to be non-nil")
	}
	if decoded.Result.Summary != "Collected profile data" {
		t.Errorf("unexpected summary: %q", decoded.Result.Summary)
	}
	if string(decoded.Result.Data) != `{"name":"Alice"}` {
		t.Errorf("unexpected data: %s", decoded.Result.Data)
	}
}

func TestTurnResponseWithoutResult(t *testing.T) {
	original := TurnResponse{
		Questions: []Question{
			{Text: "What is your name?", Type: QuestionTypeFreeform},
		},
		Progress: 10,
	}

	data, err := json.Marshal(original)
	if err != nil {
		t.Fatalf("marshal failed: %v", err)
	}

	var decoded TurnResponse
	if err := json.Unmarshal(data, &decoded); err != nil {
		t.Fatalf("unmarshal failed: %v", err)
	}

	if decoded.Progress != 10 {
		t.Errorf("expected progress 10, got %d", decoded.Progress)
	}
	if decoded.Result != nil {
		t.Error("expected result to be nil")
	}
}

func TestMessageJSONRoundTrip(t *testing.T) {
	original := Message{
		Role:    "user",
		Content: "Hello, world!",
	}

	data, err := json.Marshal(original)
	if err != nil {
		t.Fatalf("marshal failed: %v", err)
	}

	var decoded Message
	if err := json.Unmarshal(data, &decoded); err != nil {
		t.Fatalf("unmarshal failed: %v", err)
	}

	if decoded.Role != "user" {
		t.Errorf("expected role 'user', got %q", decoded.Role)
	}
	if decoded.Content != "Hello, world!" {
		t.Errorf("expected content 'Hello, world!', got %q", decoded.Content)
	}
}

func TestSubmitResponseStruct(t *testing.T) {
	resp := SubmitResponse{
		Questions: []Question{
			{Text: "Next question?", Type: QuestionTypeFreeform},
		},
		Progress: 50,
		Done:     false,
		Result:   nil,
	}

	if resp.Progress != 50 {
		t.Errorf("expected progress 50, got %d", resp.Progress)
	}
	if resp.Done {
		t.Error("expected Done to be false")
	}
	if resp.Result != nil {
		t.Error("expected Result to be nil")
	}
	if len(resp.Questions) != 1 {
		t.Errorf("expected 1 question, got %d", len(resp.Questions))
	}
}

func TestGenerateRequestTypedMessages(t *testing.T) {
	// Compile-time check: Messages field accepts []Message
	msgs := []Message{
		{Role: "user", Content: "Hello"},
		{Role: "assistant", Content: "Hi there"},
	}
	req := GenerateRequest{
		Messages: msgs,
	}
	if len(req.Messages) != 2 {
		t.Errorf("expected 2 messages, got %d", len(req.Messages))
	}
	if req.Messages[0].Role != "user" {
		t.Errorf("expected role 'user', got %q", req.Messages[0].Role)
	}
}

// --- New tests for Phase 03-01 ---

func TestQuestionModeConstants(t *testing.T) {
	if ModeGuidance != "guidance" {
		t.Errorf("expected ModeGuidance='guidance', got %q", ModeGuidance)
	}
	if ModeContextual != "contextual" {
		t.Errorf("expected ModeContextual='contextual', got %q", ModeContextual)
	}
	if ModePrioritized != "prioritized" {
		t.Errorf("expected ModePrioritized='prioritized', got %q", ModePrioritized)
	}
}

func TestGenerationStrategyConstants(t *testing.T) {
	if StrategyGenerate != "generate" {
		t.Errorf("expected StrategyGenerate='generate', got %q", StrategyGenerate)
	}
	if StrategyPredefined != "predefined" {
		t.Errorf("expected StrategyPredefined='predefined', got %q", StrategyPredefined)
	}
	if StrategyHybrid != "hybrid" {
		t.Errorf("expected StrategyHybrid='hybrid', got %q", StrategyHybrid)
	}
}

func TestPredefinedQuestionStruct(t *testing.T) {
	pq := PredefinedQuestion{
		Question: Question{
			Text: "What is your diet?",
			Type: QuestionTypeFreeform,
		},
		Mode: ModeGuidance,
	}

	if pq.Text != "What is your diet?" {
		t.Errorf("expected embedded Text, got %q", pq.Text)
	}
	if pq.Mode != ModeGuidance {
		t.Errorf("expected ModeGuidance, got %q", pq.Mode)
	}

	// JSON round-trip to verify tags
	data, err := json.Marshal(pq)
	if err != nil {
		t.Fatalf("marshal failed: %v", err)
	}
	var decoded PredefinedQuestion
	if err := json.Unmarshal(data, &decoded); err != nil {
		t.Fatalf("unmarshal failed: %v", err)
	}
	if decoded.Mode != ModeGuidance {
		t.Errorf("expected mode to survive round-trip, got %q", decoded.Mode)
	}
	if decoded.Text != "What is your diet?" {
		t.Errorf("expected text to survive round-trip, got %q", decoded.Text)
	}
}

func TestGoalPredefinedQuestionsAndStrategy(t *testing.T) {
	g := Goal{
		Description:  "Test goal",
		ResultSchema: struct{}{},
		PredefinedQuestions: []PredefinedQuestion{
			{
				Question: Question{Text: "Q1", Type: QuestionTypeFreeform},
				Mode:     ModePrioritized,
			},
			{
				Question: Question{Text: "Q2", Type: QuestionTypeMultipleChoice, Options: []string{"a", "b"}},
				Mode:     ModeContextual,
			},
		},
		Strategy: StrategyHybrid,
	}

	if len(g.PredefinedQuestions) != 2 {
		t.Errorf("expected 2 predefined questions, got %d", len(g.PredefinedQuestions))
	}
	if g.Strategy != StrategyHybrid {
		t.Errorf("expected StrategyHybrid, got %q", g.Strategy)
	}
}

func TestTurnResponseCoveredQuestions(t *testing.T) {
	tr := TurnResponse{
		Questions: []Question{
			{Text: "test", Type: QuestionTypeFreeform},
		},
		Progress:         50,
		CoveredQuestions: []int{0, 2},
	}

	data, err := json.Marshal(tr)
	if err != nil {
		t.Fatalf("marshal failed: %v", err)
	}

	var decoded TurnResponse
	if err := json.Unmarshal(data, &decoded); err != nil {
		t.Fatalf("unmarshal failed: %v", err)
	}

	if len(decoded.CoveredQuestions) != 2 {
		t.Fatalf("expected 2 covered questions, got %d", len(decoded.CoveredQuestions))
	}
	if decoded.CoveredQuestions[0] != 0 || decoded.CoveredQuestions[1] != 2 {
		t.Errorf("unexpected covered questions: %v", decoded.CoveredQuestions)
	}

	// Without covered questions -- omitempty
	tr2 := TurnResponse{
		Questions: []Question{{Text: "q", Type: QuestionTypeFreeform}},
		Progress:  10,
	}
	data2, _ := json.Marshal(tr2)
	var decoded2 map[string]any
	json.Unmarshal(data2, &decoded2)
	if _, exists := decoded2["covered_questions"]; exists {
		t.Error("covered_questions should be omitted when empty")
	}
}

func TestGenerateRequestSystemPromptField(t *testing.T) {
	req := GenerateRequest{
		SystemPrompt: "custom prompt",
	}
	if req.SystemPrompt != "custom prompt" {
		t.Errorf("expected SystemPrompt to be set, got %q", req.SystemPrompt)
	}
}
