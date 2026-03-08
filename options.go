package llmqa

import (
	"net/http"
	"time"
)

// EngineOption configures an Engine.
type EngineOption func(*Engine)

// WithTTL sets the session TTL (default: 24h).
func WithTTL(d time.Duration) EngineOption {
	return func(e *Engine) {
		e.ttl = d
	}
}

// WithInputScanning enables or disables input prompt injection scanning (default: true).
func WithInputScanning(enabled bool) EngineOption {
	return func(e *Engine) {
		e.inputScanningEnabled = enabled
	}
}

// WithOutputValidation enables or disables output leakage validation (default: true).
func WithOutputValidation(enabled bool) EngineOption {
	return func(e *Engine) {
		e.outputValidationEnabled = enabled
	}
}

// ProviderOption configures an OpenRouterProvider.
type ProviderOption func(*OpenRouterProvider)

// WithModel sets the LLM model to use (default: "openai/gpt-4o").
func WithModel(model string) ProviderOption {
	return func(p *OpenRouterProvider) {
		p.model = model
	}
}

// WithMaxRetries sets the maximum number of retry attempts (default: 3).
func WithMaxRetries(n int) ProviderOption {
	return func(p *OpenRouterProvider) {
		p.maxRetries = n
	}
}

// withBaseURL sets the API base URL (used for testing with httptest).
func withBaseURL(url string) ProviderOption {
	return func(p *OpenRouterProvider) {
		p.baseURL = url
	}
}

// withHTTPClient sets a custom HTTP client (used for testing).
func withHTTPClient(client *http.Client) ProviderOption {
	return func(p *OpenRouterProvider) {
		p.httpClient = client
	}
}
