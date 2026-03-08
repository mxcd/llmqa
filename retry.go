package llmqa

import (
	"context"
	"errors"

	"github.com/cenkalti/backoff/v5"
	openrouter "github.com/revrost/go-openrouter"
)

// callWithRetry executes an operation with exponential backoff retry.
// It retries transient errors and stops immediately on permanent errors
// (HTTP 4xx except 429). The maxRetries parameter limits the total number
// of attempts (not retries -- 3 means at most 3 calls).
func callWithRetry[T any](ctx context.Context, op func() (T, error), maxRetries int) (T, error) {
	wrappedOp := func() (T, error) {
		result, err := op()
		if err != nil && isNonRetryable(err) {
			return result, backoff.Permanent(err)
		}
		return result, err
	}

	return backoff.Retry(ctx, wrappedOp,
		backoff.WithBackOff(backoff.NewExponentialBackOff()),
		backoff.WithMaxTries(uint(maxRetries)),
	)
}

// isNonRetryable checks if an error represents an HTTP 4xx status (except 429 Too Many Requests).
// These errors indicate client-side problems that won't be resolved by retrying.
func isNonRetryable(err error) bool {
	// Check for go-openrouter APIError with HTTP status code.
	var apiErr *openrouter.APIError
	if errors.As(err, &apiErr) {
		code := apiErr.HTTPStatusCode
		return code >= 400 && code < 500 && code != 429
	}

	// Check for go-openrouter RequestError with HTTP status code.
	var reqErr *openrouter.RequestError
	if errors.As(err, &reqErr) {
		code := reqErr.HTTPStatusCode
		return code >= 400 && code < 500 && code != 429
	}

	return false
}
