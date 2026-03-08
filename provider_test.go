package llmqa

import (
	"context"
	"testing"
)

// mockProvider implements the Provider interface for testing.
type mockProvider struct {
	response *TurnResponse
	err      error
}

func (m *mockProvider) GenerateQuestions(ctx context.Context, req *GenerateRequest) (*TurnResponse, error) {
	return m.response, m.err
}

func TestProviderInterfaceMock(t *testing.T) {
	expected := &TurnResponse{
		Questions: []Question{
			{Text: "What is your name?", Type: QuestionTypeFreeform},
		},
	}

	var p Provider = &mockProvider{response: expected}

	resp, err := p.GenerateQuestions(context.Background(), &GenerateRequest{})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(resp.Questions) != 1 {
		t.Fatalf("expected 1 question, got %d", len(resp.Questions))
	}
	if resp.Questions[0].Text != "What is your name?" {
		t.Errorf("unexpected question text: %q", resp.Questions[0].Text)
	}
}
