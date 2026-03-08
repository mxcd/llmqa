package llmqa

import (
	"context"
	"time"

	cache "github.com/mxcd/go-cache"
)

// Engine orchestrates multi-turn questionnaire sessions.
type Engine struct {
	provider Provider
	store    *cache.RedisStorageBackend[string, Session]
	ttl      time.Duration
}

// NewEngine creates a new Engine with default configuration.
func NewEngine(provider Provider, store *cache.RedisStorageBackend[string, Session], opts ...EngineOption) *Engine {
	e := &Engine{
		provider: provider,
		store:    store,
		ttl:      24 * time.Hour,
	}
	for _, opt := range opts {
		opt(e)
	}
	return e
}

// Start begins a new questionnaire session.
func (e *Engine) Start(ctx context.Context, goal *Goal) (string, []Question, error) {
	// Stub -- will be implemented in GREEN phase
	return "", nil, nil
}

// Submit processes an answer and returns the next questions.
func (e *Engine) Submit(ctx context.Context, sessionID string, answer string) (*SubmitResponse, error) {
	// Stub -- will be implemented in GREEN phase
	return nil, nil
}
