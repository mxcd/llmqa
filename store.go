package llmqa

import (
	"context"
	"errors"
	"sync"
)

// Store abstracts session persistence. Implementations can use in-memory storage,
// Redis, or any other backend.
type Store interface {
	Get(ctx context.Context, key string) (*Session, error)
	Set(ctx context.Context, key string, session Session) error
	Delete(ctx context.Context, key string) error
}

// MemoryStore is a simple in-memory Store backed by sync.Map.
type MemoryStore struct {
	data sync.Map
}

// NewMemoryStore creates a new in-memory session store.
func NewMemoryStore() *MemoryStore {
	return &MemoryStore{}
}

func (m *MemoryStore) Get(_ context.Context, key string) (*Session, error) {
	val, ok := m.data.Load(key)
	if !ok {
		return nil, errors.New("llmqa: session not found")
	}
	s := val.(Session)
	return &s, nil
}

func (m *MemoryStore) Set(_ context.Context, key string, session Session) error {
	m.data.Store(key, session)
	return nil
}

func (m *MemoryStore) Delete(_ context.Context, key string) error {
	m.data.Delete(key)
	return nil
}
