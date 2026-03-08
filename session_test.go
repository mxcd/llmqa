package llmqa

import (
	"context"
	"encoding/json"
	"testing"
	"time"

	cache "github.com/mxcd/go-cache"
	"github.com/redis/go-redis/v9"

	"github.com/alicebob/miniredis/v2"
)

func setupTestStore(t *testing.T) (*cache.RedisStorageBackend[string, Session], *miniredis.Miniredis) {
	t.Helper()
	s := miniredis.RunT(t)

	store, err := cache.NewRedisStorageBackend[string, Session](
		&cache.RedisStorageBackendOptions[string]{
			RedisOptions: &redis.Options{
				Addr: s.Addr(),
			},
			KeyPrefix: "llmqa:session",
			TTL:       0,
			CacheKey:  &cache.StringCacheKey{},
		},
	)
	if err != nil {
		t.Fatalf("failed to create test store: %v", err)
	}
	t.Cleanup(func() { store.Close() })

	return store, s
}

func setupTestStoreWithTTL(t *testing.T, ttl time.Duration) (*cache.RedisStorageBackend[string, Session], *miniredis.Miniredis) {
	t.Helper()
	s := miniredis.RunT(t)

	store, err := cache.NewRedisStorageBackend[string, Session](
		&cache.RedisStorageBackendOptions[string]{
			RedisOptions: &redis.Options{
				Addr: s.Addr(),
			},
			KeyPrefix: "llmqa:session",
			TTL:       ttl,
			CacheKey:  &cache.StringCacheKey{},
		},
	)
	if err != nil {
		t.Fatalf("failed to create test store: %v", err)
	}
	t.Cleanup(func() { store.Close() })

	return store, s
}

func TestSessionMsgpackRoundTrip(t *testing.T) {
	store, _ := setupTestStore(t)
	ctx := context.Background()

	original := Session{
		ID:               "test-session-1",
		GoalDescription:  "Collect user dietary preferences",
		ResultSchemaJSON: json.RawMessage(`{"type":"object","properties":{"diet":{"type":"string"}}}`),
		Messages: []Message{
			{Role: "assistant", Content: "What is your favorite food?"},
			{Role: "user", Content: "Pizza"},
		},
		Progress: 42,
		Status:   SessionStatusActive,
		LastQuestions: []Question{
			{Text: "What is your favorite food?", Type: QuestionTypeFreeform},
		},
		Result:    nil,
		CreatedAt: time.Date(2026, 3, 8, 12, 0, 0, 0, time.UTC),
	}

	if err := store.Set(ctx, original.ID, original); err != nil {
		t.Fatalf("failed to store session: %v", err)
	}

	retrieved, err := store.Get(ctx, original.ID)
	if err != nil {
		t.Fatalf("failed to retrieve session: %v", err)
	}

	if retrieved.ID != original.ID {
		t.Errorf("expected ID %q, got %q", original.ID, retrieved.ID)
	}
	if retrieved.GoalDescription != original.GoalDescription {
		t.Errorf("expected GoalDescription %q, got %q", original.GoalDescription, retrieved.GoalDescription)
	}
	if string(retrieved.ResultSchemaJSON) != string(original.ResultSchemaJSON) {
		t.Errorf("expected ResultSchemaJSON %s, got %s", original.ResultSchemaJSON, retrieved.ResultSchemaJSON)
	}
	if len(retrieved.Messages) != 2 {
		t.Fatalf("expected 2 messages, got %d", len(retrieved.Messages))
	}
	if retrieved.Messages[0].Role != "assistant" {
		t.Errorf("expected first message role 'assistant', got %q", retrieved.Messages[0].Role)
	}
	if retrieved.Messages[1].Content != "Pizza" {
		t.Errorf("expected second message content 'Pizza', got %q", retrieved.Messages[1].Content)
	}
	if retrieved.Progress != 42 {
		t.Errorf("expected progress 42, got %d", retrieved.Progress)
	}
	if retrieved.Status != SessionStatusActive {
		t.Errorf("expected status %q, got %q", SessionStatusActive, retrieved.Status)
	}
	if len(retrieved.LastQuestions) != 1 {
		t.Fatalf("expected 1 last question, got %d", len(retrieved.LastQuestions))
	}
	if retrieved.LastQuestions[0].Text != "What is your favorite food?" {
		t.Errorf("unexpected question text: %q", retrieved.LastQuestions[0].Text)
	}
	if retrieved.Result != nil {
		t.Error("expected Result to be nil")
	}
	if !retrieved.CreatedAt.Equal(original.CreatedAt) {
		t.Errorf("expected CreatedAt %v, got %v", original.CreatedAt, retrieved.CreatedAt)
	}
}

func TestSessionStatusConstants(t *testing.T) {
	if SessionStatusActive != "active" {
		t.Errorf("expected SessionStatusActive to be 'active', got %q", SessionStatusActive)
	}
	if SessionStatusDone != "done" {
		t.Errorf("expected SessionStatusDone to be 'done', got %q", SessionStatusDone)
	}
}

func TestSessionMultipleSessionsIndependent(t *testing.T) {
	store, _ := setupTestStore(t)
	ctx := context.Background()

	session1 := Session{
		ID:              "session-1",
		GoalDescription: "Goal 1",
		Progress:        25,
		Status:          SessionStatusActive,
		Messages: []Message{
			{Role: "user", Content: "Answer 1"},
		},
		CreatedAt: time.Now().UTC(),
	}

	session2 := Session{
		ID:              "session-2",
		GoalDescription: "Goal 2",
		Progress:        75,
		Status:          SessionStatusDone,
		Messages: []Message{
			{Role: "user", Content: "Answer A"},
			{Role: "user", Content: "Answer B"},
		},
		Result: &Result{
			Data:    json.RawMessage(`{"name":"Bob"}`),
			Summary: "Done",
		},
		CreatedAt: time.Now().UTC(),
	}

	if err := store.Set(ctx, session1.ID, session1); err != nil {
		t.Fatalf("failed to store session1: %v", err)
	}
	if err := store.Set(ctx, session2.ID, session2); err != nil {
		t.Fatalf("failed to store session2: %v", err)
	}

	// Retrieve session 1 and verify it's not contaminated by session 2
	r1, err := store.Get(ctx, "session-1")
	if err != nil {
		t.Fatalf("failed to get session1: %v", err)
	}
	if r1.GoalDescription != "Goal 1" {
		t.Errorf("expected session1 goal 'Goal 1', got %q", r1.GoalDescription)
	}
	if r1.Progress != 25 {
		t.Errorf("expected session1 progress 25, got %d", r1.Progress)
	}
	if len(r1.Messages) != 1 {
		t.Errorf("expected session1 to have 1 message, got %d", len(r1.Messages))
	}

	// Retrieve session 2 and verify it's independent
	r2, err := store.Get(ctx, "session-2")
	if err != nil {
		t.Fatalf("failed to get session2: %v", err)
	}
	if r2.GoalDescription != "Goal 2" {
		t.Errorf("expected session2 goal 'Goal 2', got %q", r2.GoalDescription)
	}
	if r2.Progress != 75 {
		t.Errorf("expected session2 progress 75, got %d", r2.Progress)
	}
	if r2.Result == nil {
		t.Fatal("expected session2 result to be non-nil")
	}
}

func TestSessionTTLExpiration(t *testing.T) {
	ttl := 5 * time.Second
	store, s := setupTestStoreWithTTL(t, ttl)
	ctx := context.Background()

	session := Session{
		ID:              "ttl-session",
		GoalDescription: "TTL test",
		Status:          SessionStatusActive,
		CreatedAt:       time.Now().UTC(),
	}

	if err := store.Set(ctx, session.ID, session); err != nil {
		t.Fatalf("failed to store session: %v", err)
	}

	// Verify it exists
	retrieved, err := store.Get(ctx, session.ID)
	if err != nil {
		t.Fatalf("expected session to exist before TTL: %v", err)
	}
	if retrieved.ID != "ttl-session" {
		t.Errorf("unexpected ID: %q", retrieved.ID)
	}

	// Fast-forward past TTL
	s.FastForward(ttl + time.Second)

	// Verify it's gone
	_, err = store.Get(ctx, session.ID)
	if err == nil {
		t.Error("expected session to be expired after TTL fast-forward")
	}
}

func TestSessionNilResultAndEmptyMessages(t *testing.T) {
	store, _ := setupTestStore(t)
	ctx := context.Background()

	session := Session{
		ID:              "empty-session",
		GoalDescription: "Edge case test",
		Status:          SessionStatusActive,
		Messages:        nil,
		Result:          nil,
		LastQuestions:    nil,
		CreatedAt:       time.Now().UTC(),
	}

	if err := store.Set(ctx, session.ID, session); err != nil {
		t.Fatalf("failed to store session: %v", err)
	}

	retrieved, err := store.Get(ctx, session.ID)
	if err != nil {
		t.Fatalf("failed to get session: %v", err)
	}

	if retrieved.ID != "empty-session" {
		t.Errorf("expected ID 'empty-session', got %q", retrieved.ID)
	}
	if retrieved.Result != nil {
		t.Error("expected Result to be nil")
	}
	if retrieved.Messages != nil {
		t.Errorf("expected Messages to be nil, got %v", retrieved.Messages)
	}
	if retrieved.LastQuestions != nil {
		t.Errorf("expected LastQuestions to be nil, got %v", retrieved.LastQuestions)
	}
}

// --- New tests for Phase 03-01 ---

func TestSessionPredefinedFieldsSerialization(t *testing.T) {
	store, _ := setupTestStore(t)
	ctx := context.Background()

	original := Session{
		ID:              "predefined-session",
		GoalDescription: "Test with predefined questions",
		Status:          SessionStatusActive,
		Strategy:        StrategyHybrid,
		PredefinedQuestions: []PredefinedQuestion{
			{
				Question: Question{Text: "What is your diet?", Type: QuestionTypeFreeform},
				Mode:     ModeGuidance,
			},
			{
				Question: Question{Text: "Pick cuisine", Type: QuestionTypeMultipleChoice, Options: []string{"Italian", "Japanese"}},
				Mode:     ModePrioritized,
			},
		},
		CoveredQuestions: []int{0},
		CreatedAt:        time.Now().UTC(),
	}

	if err := store.Set(ctx, original.ID, original); err != nil {
		t.Fatalf("failed to store session: %v", err)
	}

	retrieved, err := store.Get(ctx, original.ID)
	if err != nil {
		t.Fatalf("failed to retrieve session: %v", err)
	}

	if retrieved.Strategy != StrategyHybrid {
		t.Errorf("expected strategy %q, got %q", StrategyHybrid, retrieved.Strategy)
	}
	if len(retrieved.PredefinedQuestions) != 2 {
		t.Fatalf("expected 2 predefined questions, got %d", len(retrieved.PredefinedQuestions))
	}
	if retrieved.PredefinedQuestions[0].Text != "What is your diet?" {
		t.Errorf("unexpected text: %q", retrieved.PredefinedQuestions[0].Text)
	}
	if retrieved.PredefinedQuestions[0].Mode != ModeGuidance {
		t.Errorf("expected ModeGuidance, got %q", retrieved.PredefinedQuestions[0].Mode)
	}
	if retrieved.PredefinedQuestions[1].Mode != ModePrioritized {
		t.Errorf("expected ModePrioritized, got %q", retrieved.PredefinedQuestions[1].Mode)
	}
	if len(retrieved.CoveredQuestions) != 1 || retrieved.CoveredQuestions[0] != 0 {
		t.Errorf("expected covered questions [0], got %v", retrieved.CoveredQuestions)
	}
}

func TestSessionWithoutNewFieldsDeserializesWithDefaults(t *testing.T) {
	store, _ := setupTestStore(t)
	ctx := context.Background()

	// Store a session without new fields (simulates old format)
	session := Session{
		ID:              "old-format-session",
		GoalDescription: "Old session",
		Status:          SessionStatusActive,
		CreatedAt:       time.Now().UTC(),
	}

	if err := store.Set(ctx, session.ID, session); err != nil {
		t.Fatalf("failed to store session: %v", err)
	}

	retrieved, err := store.Get(ctx, session.ID)
	if err != nil {
		t.Fatalf("failed to retrieve session: %v", err)
	}

	// New fields should be zero-value defaults
	if retrieved.Strategy != "" {
		t.Errorf("expected empty strategy, got %q", retrieved.Strategy)
	}
	if retrieved.PredefinedQuestions != nil {
		t.Errorf("expected nil PredefinedQuestions, got %v", retrieved.PredefinedQuestions)
	}
	if retrieved.CoveredQuestions != nil {
		t.Errorf("expected nil CoveredQuestions, got %v", retrieved.CoveredQuestions)
	}
}
