package llmqa

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"

	openrouter "github.com/revrost/go-openrouter"
	"github.com/revrost/go-openrouter/jsonschema"
)

// Compile-time check that OpenRouterProvider implements Provider.
var _ Provider = (*OpenRouterProvider)(nil)

// OpenRouterProvider implements Provider using the OpenRouter API.
type OpenRouterProvider struct {
	client     *openrouter.Client
	model      string
	maxRetries int
	baseURL    string
	httpClient *http.Client
}

// NewOpenRouterProvider creates a new OpenRouter-backed Provider.
// It applies sensible defaults and then any options provided.
func NewOpenRouterProvider(apiKey string, opts ...ProviderOption) *OpenRouterProvider {
	p := &OpenRouterProvider{
		model:      "openai/gpt-4o",
		maxRetries: 3,
	}

	for _, opt := range opts {
		opt(p)
	}

	// Build the openrouter client config
	config := openrouter.DefaultConfig(apiKey)
	if p.baseURL != "" {
		config.BaseURL = p.baseURL
	}
	if p.httpClient != nil {
		config.HTTPClient = p.httpClient
	}
	p.client = openrouter.NewClientWithConfig(*config)

	return p
}

// GenerateQuestions sends a structured output request to OpenRouter and returns
// the parsed TurnResponse containing the next batch of questions.
func (p *OpenRouterProvider) GenerateQuestions(ctx context.Context, req *GenerateRequest) (*TurnResponse, error) {
	// Use explicit system prompt if provided, otherwise build from goal.
	systemPrompt := req.SystemPrompt
	if systemPrompt == "" {
		systemPrompt = buildSystemPrompt(req.Goal, req.ResultSchemaJSON)
	}

	// Assemble messages: system first, then conversation history.
	messages := []openrouter.ChatCompletionMessage{
		{
			Role:    openrouter.ChatMessageRoleSystem,
			Content: openrouter.Content{Text: systemPrompt},
		},
	}

	// Append conversation history from req.Messages.
	for _, msg := range req.Messages {
		messages = append(messages, openrouter.ChatCompletionMessage{
			Role:    msg.Role,
			Content: openrouter.Content{Text: msg.Content},
		})
	}

	// Generate JSON schema for TurnResponse (the LLM's response shape).
	turnResponseSchema, err := jsonschema.GenerateSchemaForType(TurnResponse{})
	if err != nil {
		return nil, err
	}

	// Build the chat completion request with structured output.
	chatReq := openrouter.ChatCompletionRequest{
		Model:    p.model,
		Messages: messages,
		ResponseFormat: &openrouter.ChatCompletionResponseFormat{
			Type: openrouter.ChatCompletionResponseFormatTypeJSONSchema,
			JSONSchema: &openrouter.ChatCompletionResponseFormatJSONSchema{
				Name:   "turn_response",
				Schema: turnResponseSchema,
				Strict: true,
			},
		},
		Provider: &openrouter.ChatProvider{
			RequireParameters: true,
		},
	}

	// Execute with retry.
	op := func() (openrouter.ChatCompletionResponse, error) {
		return p.client.CreateChatCompletion(ctx, chatReq)
	}

	resp, err := callWithRetry(ctx, op, p.maxRetries)
	if err != nil {
		return nil, err
	}

	// Parse response content as TurnResponse.
	if len(resp.Choices) == 0 {
		return nil, errors.New("llmqa: no choices in response")
	}

	content := resp.Choices[0].Message.Content.Text
	if content == "" {
		return nil, errors.New("llmqa: empty response content")
	}

	var turnResp TurnResponse
	if err := json.Unmarshal([]byte(content), &turnResp); err != nil {
		return nil, err
	}

	return &turnResp, nil
}
