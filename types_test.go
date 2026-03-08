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
