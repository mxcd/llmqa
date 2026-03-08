package llmqa

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	openrouter "github.com/revrost/go-openrouter"
)

// TestOpenRouterProvider_ImplementsProvider is a compile-time interface satisfaction check.
func TestOpenRouterProvider_ImplementsProvider(t *testing.T) {
	var _ Provider = (*OpenRouterProvider)(nil)
}

func TestNewOpenRouterProvider_Defaults(t *testing.T) {
	p := NewOpenRouterProvider("test-key")

	if p.model != "openai/gpt-4o" {
		t.Errorf("expected default model 'openai/gpt-4o', got %q", p.model)
	}
	if p.maxRetries != 3 {
		t.Errorf("expected default maxRetries 3, got %d", p.maxRetries)
	}
	if p.client == nil {
		t.Error("expected client to be non-nil")
	}
}

func TestNewOpenRouterProvider_WithModel(t *testing.T) {
	p := NewOpenRouterProvider("test-key", WithModel("anthropic/claude-3.5-sonnet"))

	if p.model != "anthropic/claude-3.5-sonnet" {
		t.Errorf("expected model 'anthropic/claude-3.5-sonnet', got %q", p.model)
	}
}

func TestNewOpenRouterProvider_WithMaxRetries(t *testing.T) {
	p := NewOpenRouterProvider("test-key", WithMaxRetries(5))

	if p.maxRetries != 5 {
		t.Errorf("expected maxRetries 5, got %d", p.maxRetries)
	}
}

func TestOpenRouterProvider_BuildsCorrectRequest(t *testing.T) {
	var capturedBody []byte

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		body, _ := io.ReadAll(r.Body)
		capturedBody = body

		resp := openrouter.ChatCompletionResponse{
			Choices: []openrouter.ChatCompletionChoice{
				{
					Message: openrouter.ChatCompletionMessage{
						Content: openrouter.Content{Text: `{"questions":[{"text":"What is your name?","type":"freeform"}],"progress":10}`},
					},
				},
			},
		}
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(resp)
	}))
	defer server.Close()

	p := NewOpenRouterProvider("test-key",
		WithModel("openai/gpt-4o"),
		withBaseURL(server.URL),
		withHTTPClient(server.Client()),
	)

	goal := &Goal{Description: "Collect user profile information"}
	schema := json.RawMessage(`{"type":"object","properties":{"name":{"type":"string"}}}`)
	req := &GenerateRequest{
		Goal:             goal,
		ResultSchemaJSON: schema,
	}

	_, err := p.GenerateQuestions(context.Background(), req)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	// Parse captured request body
	var reqBody map[string]any
	if err := json.Unmarshal(capturedBody, &reqBody); err != nil {
		t.Fatalf("failed to parse request body: %v", err)
	}

	// Check model
	if reqBody["model"] != "openai/gpt-4o" {
		t.Errorf("expected model 'openai/gpt-4o', got %v", reqBody["model"])
	}

	// Check messages contain system message with goal description
	messages, ok := reqBody["messages"].([]any)
	if !ok || len(messages) == 0 {
		t.Fatal("expected messages array in request")
	}
	firstMsg, ok := messages[0].(map[string]any)
	if !ok {
		t.Fatal("expected first message to be an object")
	}
	if firstMsg["role"] != "system" {
		t.Errorf("expected first message role 'system', got %v", firstMsg["role"])
	}
	content, ok := firstMsg["content"].(string)
	if !ok {
		t.Fatal("expected system message content to be a string")
	}
	if len(content) == 0 {
		t.Error("expected non-empty system message content")
	}

	// Check response_format has json_schema type with strict:true
	respFormat, ok := reqBody["response_format"].(map[string]any)
	if !ok {
		t.Fatal("expected response_format in request")
	}
	if respFormat["type"] != "json_schema" {
		t.Errorf("expected response_format type 'json_schema', got %v", respFormat["type"])
	}
	jsonSchema, ok := respFormat["json_schema"].(map[string]any)
	if !ok {
		t.Fatal("expected json_schema in response_format")
	}
	if jsonSchema["strict"] != true {
		t.Errorf("expected strict:true in json_schema, got %v", jsonSchema["strict"])
	}
}

func TestOpenRouterProvider_ParsesResponse(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		resp := openrouter.ChatCompletionResponse{
			Choices: []openrouter.ChatCompletionChoice{
				{
					Message: openrouter.ChatCompletionMessage{
						Content: openrouter.Content{
							Text: `{"questions":[{"text":"What is your favorite color?","type":"multiple_choice","options":["Red","Blue","Green"]},{"text":"What is your age range?","type":"multiple_choice","options":["18-25","26-35","36+"]}],"progress":25}`,
						},
					},
				},
			},
		}
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(resp)
	}))
	defer server.Close()

	p := NewOpenRouterProvider("test-key",
		withBaseURL(server.URL),
		withHTTPClient(server.Client()),
	)

	goal := &Goal{Description: "test"}
	schema := json.RawMessage(`{}`)
	req := &GenerateRequest{
		Goal:             goal,
		ResultSchemaJSON: schema,
	}

	result, err := p.GenerateQuestions(context.Background(), req)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if len(result.Questions) != 2 {
		t.Fatalf("expected 2 questions, got %d", len(result.Questions))
	}
	if result.Questions[0].Text != "What is your favorite color?" {
		t.Errorf("unexpected question text: %q", result.Questions[0].Text)
	}
	if result.Questions[0].Type != QuestionTypeMultipleChoice {
		t.Errorf("expected multiple_choice, got %q", result.Questions[0].Type)
	}
	if len(result.Questions[0].Options) != 3 {
		t.Errorf("expected 3 options, got %d", len(result.Questions[0].Options))
	}
}

func TestOpenRouterProvider_ConvertsTypedMessages(t *testing.T) {
	var capturedBody []byte

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		body, _ := io.ReadAll(r.Body)
		capturedBody = body

		resp := openrouter.ChatCompletionResponse{
			Choices: []openrouter.ChatCompletionChoice{
				{
					Message: openrouter.ChatCompletionMessage{
						Content: openrouter.Content{Text: `{"questions":[{"text":"test","type":"freeform"}],"progress":10}`},
					},
				},
			},
		}
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(resp)
	}))
	defer server.Close()

	p := NewOpenRouterProvider("test-key",
		withBaseURL(server.URL),
		withHTTPClient(server.Client()),
	)

	goal := &Goal{Description: "test"}
	schema := json.RawMessage(`{}`)
	req := &GenerateRequest{
		Goal:             goal,
		Messages: []Message{
			{Role: "user", Content: "My name is Alice"},
			{Role: "assistant", Content: "Great, what is your age?"},
		},
		ResultSchemaJSON: schema,
	}

	_, err := p.GenerateQuestions(context.Background(), req)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	var reqBody map[string]any
	if err := json.Unmarshal(capturedBody, &reqBody); err != nil {
		t.Fatalf("failed to parse request body: %v", err)
	}

	messages, ok := reqBody["messages"].([]any)
	if !ok {
		t.Fatal("expected messages array")
	}

	// System message + 2 conversation messages = 3
	if len(messages) != 3 {
		t.Fatalf("expected 3 messages (system + 2 conversation), got %d", len(messages))
	}

	// Check user message
	userMsg, ok := messages[1].(map[string]any)
	if !ok {
		t.Fatal("expected message to be an object")
	}
	if userMsg["role"] != "user" {
		t.Errorf("expected role 'user', got %v", userMsg["role"])
	}
	content, ok := userMsg["content"].(string)
	if !ok {
		t.Fatal("expected content to be a string")
	}
	if content != "My name is Alice" {
		t.Errorf("expected content 'My name is Alice', got %q", content)
	}

	// Check assistant message
	assistantMsg, ok := messages[2].(map[string]any)
	if !ok {
		t.Fatal("expected message to be an object")
	}
	if assistantMsg["role"] != "assistant" {
		t.Errorf("expected role 'assistant', got %v", assistantMsg["role"])
	}
}

func TestOpenRouterProvider_SetsRequireParameters(t *testing.T) {
	var capturedBody []byte

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		body, _ := io.ReadAll(r.Body)
		capturedBody = body

		resp := openrouter.ChatCompletionResponse{
			Choices: []openrouter.ChatCompletionChoice{
				{
					Message: openrouter.ChatCompletionMessage{
						Content: openrouter.Content{Text: `{"questions":[{"text":"test","type":"freeform"}],"progress":0}`},
					},
				},
			},
		}
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(resp)
	}))
	defer server.Close()

	p := NewOpenRouterProvider("test-key",
		withBaseURL(server.URL),
		withHTTPClient(server.Client()),
	)

	goal := &Goal{Description: "test"}
	schema := json.RawMessage(`{}`)
	req := &GenerateRequest{
		Goal:             goal,
		ResultSchemaJSON: schema,
	}

	_, err := p.GenerateQuestions(context.Background(), req)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	var reqBody map[string]any
	if err := json.Unmarshal(capturedBody, &reqBody); err != nil {
		t.Fatalf("failed to parse request body: %v", err)
	}

	provider, ok := reqBody["provider"].(map[string]any)
	if !ok {
		t.Fatal("expected provider field in request")
	}
	if provider["require_parameters"] != true {
		t.Errorf("expected require_parameters:true, got %v", provider["require_parameters"])
	}
}

// --- New tests for Phase 03-01 ---

func TestOpenRouterProvider_EmptySystemPromptUsesDefault(t *testing.T) {
	var capturedBody []byte

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		body, _ := io.ReadAll(r.Body)
		capturedBody = body

		resp := openrouter.ChatCompletionResponse{
			Choices: []openrouter.ChatCompletionChoice{
				{
					Message: openrouter.ChatCompletionMessage{
						Content: openrouter.Content{Text: `{"questions":[{"text":"test","type":"freeform"}],"progress":0}`},
					},
				},
			},
		}
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(resp)
	}))
	defer server.Close()

	p := NewOpenRouterProvider("test-key",
		withBaseURL(server.URL),
		withHTTPClient(server.Client()),
	)

	goal := &Goal{Description: "Test goal for default prompt"}
	schema := json.RawMessage(`{}`)
	req := &GenerateRequest{
		Goal:             goal,
		ResultSchemaJSON: schema,
		// SystemPrompt intentionally empty
	}

	_, err := p.GenerateQuestions(context.Background(), req)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	var reqBody map[string]any
	if err := json.Unmarshal(capturedBody, &reqBody); err != nil {
		t.Fatalf("failed to parse request body: %v", err)
	}

	messages, ok := reqBody["messages"].([]any)
	if !ok || len(messages) == 0 {
		t.Fatal("expected messages array")
	}
	sysMsg, ok := messages[0].(map[string]any)
	if !ok {
		t.Fatal("expected first message to be object")
	}
	content, ok := sysMsg["content"].(string)
	if !ok {
		t.Fatal("expected content to be string")
	}
	// Should contain the goal description (built by buildSystemPrompt)
	if content == "" {
		t.Error("expected non-empty system prompt from buildSystemPrompt")
	}
	if !strings.Contains(content, "Test goal for default prompt") {
		t.Error("expected system prompt to contain goal description from buildSystemPrompt")
	}
}

func TestOpenRouterProvider_CustomSystemPromptOverride(t *testing.T) {
	var capturedBody []byte

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		body, _ := io.ReadAll(r.Body)
		capturedBody = body

		resp := openrouter.ChatCompletionResponse{
			Choices: []openrouter.ChatCompletionChoice{
				{
					Message: openrouter.ChatCompletionMessage{
						Content: openrouter.Content{Text: `{"questions":[],"progress":100,"result":{"data":{"name":"test"},"summary":"done"}}`},
					},
				},
			},
		}
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(resp)
	}))
	defer server.Close()

	p := NewOpenRouterProvider("test-key",
		withBaseURL(server.URL),
		withHTTPClient(server.Client()),
	)

	customPrompt := "CUSTOM FINALIZATION PROMPT: populate result now"
	goal := &Goal{Description: "Should be ignored when SystemPrompt is set"}
	schema := json.RawMessage(`{}`)
	req := &GenerateRequest{
		Goal:             goal,
		ResultSchemaJSON: schema,
		SystemPrompt:     customPrompt,
	}

	_, err := p.GenerateQuestions(context.Background(), req)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	var reqBody map[string]any
	if err := json.Unmarshal(capturedBody, &reqBody); err != nil {
		t.Fatalf("failed to parse request body: %v", err)
	}

	messages, ok := reqBody["messages"].([]any)
	if !ok || len(messages) == 0 {
		t.Fatal("expected messages array")
	}
	sysMsg, ok := messages[0].(map[string]any)
	if !ok {
		t.Fatal("expected first message to be object")
	}
	content, ok := sysMsg["content"].(string)
	if !ok {
		t.Fatal("expected content to be string")
	}
	if content != customPrompt {
		t.Errorf("expected custom system prompt %q, got %q", customPrompt, content)
	}
}

