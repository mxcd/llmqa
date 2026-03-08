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
