package llmqa

import (
	"context"

	cache "github.com/mxcd/go-cache"
)

// RedisStore wraps a go-cache RedisStorageBackend to satisfy the Store interface.
type RedisStore struct {
	backend *cache.RedisStorageBackend[string, Session]
}

// NewRedisStore creates a Store backed by Redis.
func NewRedisStore(backend *cache.RedisStorageBackend[string, Session]) *RedisStore {
	return &RedisStore{backend: backend}
}

func (r *RedisStore) Get(ctx context.Context, key string) (*Session, error) {
	return r.backend.Get(ctx, key)
}

func (r *RedisStore) Set(ctx context.Context, key string, session Session) error {
	return r.backend.Set(ctx, key, session)
}

func (r *RedisStore) Delete(ctx context.Context, key string) error {
	return r.backend.Remove(ctx, key)
}

// Close closes the underlying Redis connection.
func (r *RedisStore) Close() error {
	return r.backend.Close()
}
