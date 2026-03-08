package llmqa

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/cenkalti/backoff/v5"
)

func TestRetrySucceedsOnFirstAttempt(t *testing.T) {
	calls := 0
	op := func() (string, error) {
		calls++
		return "ok", nil
	}

	result, err := callWithRetry(context.Background(), op, 3)
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
	if result != "ok" {
		t.Errorf("expected 'ok', got %q", result)
	}
	if calls != 1 {
		t.Errorf("expected 1 call, got %d", calls)
	}
}

func TestRetrySucceedsAfterTransientFailure(t *testing.T) {
	calls := 0
	op := func() (string, error) {
		calls++
		if calls < 3 {
			return "", errors.New("transient error")
		}
		return "ok", nil
	}

	result, err := callWithRetry(context.Background(), op, 5)
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
	if result != "ok" {
		t.Errorf("expected 'ok', got %q", result)
	}
	if calls != 3 {
		t.Errorf("expected 3 calls, got %d", calls)
	}
}

func TestRetryStopsOnPermanentError(t *testing.T) {
	calls := 0
	permErr := errors.New("bad request")
	op := func() (string, error) {
		calls++
		return "", backoff.Permanent(permErr)
	}

	_, err := callWithRetry(context.Background(), op, 5)
	if err == nil {
		t.Fatal("expected error, got nil")
	}
	if !errors.Is(err, permErr) {
		t.Errorf("expected permanent error, got %v", err)
	}
	if calls != 1 {
		t.Errorf("expected 1 call, got %d", calls)
	}
}

func TestRetryRespectsContextCancellation(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	calls := 0
	op := func() (string, error) {
		calls++
		if calls == 2 {
			cancel()
		}
		return "", errors.New("transient")
	}

	_, err := callWithRetry(ctx, op, 10)
	if err == nil {
		t.Fatal("expected error from cancelled context")
	}
	if calls > 3 {
		t.Errorf("expected retry to stop promptly after cancellation, got %d calls", calls)
	}
}

func TestRetryRespectsMaxRetries(t *testing.T) {
	calls := 0
	op := func() (string, error) {
		calls++
		return "", errors.New("always fails")
	}

	start := time.Now()
	_, err := callWithRetry(context.Background(), op, 3)
	elapsed := time.Since(start)

	if err == nil {
		t.Fatal("expected error after max retries")
	}
	if calls != 3 {
		t.Errorf("expected 3 calls (maxRetries), got %d", calls)
	}
	// Should complete relatively quickly with ZeroBackOff in tests
	if elapsed > 10*time.Second {
		t.Errorf("retry took too long: %v", elapsed)
	}
}
