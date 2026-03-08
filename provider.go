package llmqa

import "context"

// Provider abstracts an LLM backend for question generation and result extraction.
// Implementations handle the details of communicating with a specific LLM service
// (e.g., OpenRouter, local models). The interface is intentionally narrow so that
// new backends can be added without changing core library code.
type Provider interface {
	// GenerateQuestions sends a prompt with conversation history and returns
	// the next batch of questions. The response must conform to the question schema.
	GenerateQuestions(ctx context.Context, req *GenerateRequest) (*TurnResponse, error)
}
