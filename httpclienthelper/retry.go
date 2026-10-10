package httpclienthelper

import (
	"context"
	"math"
	"math/rand"
	"net/http"
	"strconv"
	"time"
)

type retryConfig struct {
	maxAttempts  int
	initialDelay time.Duration
	maxDelay     time.Duration
	multiplier   float64
}

// shouldRetry returns true for transient failures that are safe to retry.
// 4xx errors (except 429) are caller errors and must NOT be retried.
func shouldRetry(err error, statusCode int) bool {
	if err != nil {
		return true
	}
	return statusCode == http.StatusTooManyRequests || statusCode >= 500
}

// parseRetryAfter parses the Retry-After header value.
// Supports delta-seconds (integer) and RFC1123 date formats.
// Returns zero duration when the header is absent or unparseable.
func parseRetryAfter(header string) time.Duration {
	if header == "" {
		return 0
	}
	// Try delta-seconds first.
	if secs, err := strconv.Atoi(header); err == nil {
		return time.Duration(secs) * time.Second
	}
	// Try RFC1123 date.
	if t, err := http.ParseTime(header); err == nil {
		d := time.Until(t)
		if d > 0 {
			return d
		}
	}
	return 0
}

// jitterDelay computes a full-jitter exponential backoff delay.
//
//	sleep = random_between(0, min(maxDelay, initialDelay * multiplier^attempt))
//
// This is the formula recommended by AWS and Google to spread load under
// thundering-herd conditions.
func jitterDelay(attempt int, initial, max time.Duration, multiplier float64) time.Duration {
	cap := float64(initial) * math.Pow(multiplier, float64(attempt))
	if cap > float64(max) {
		cap = float64(max)
	}
	return time.Duration(rand.Float64() * cap) //nolint:gosec // non-cryptographic jitter
}

// doWithRetry executes fn up to cfg.maxAttempts times, applying full-jitter
// exponential backoff between attempts.  It respects ctx cancellation and
// Retry-After headers.
func doWithRetry(ctx context.Context, cfg retryConfig, fn func() (*http.Response, error)) (*http.Response, error) {
	var (
		resp *http.Response
		err  error
	)

	for attempt := 0; attempt < cfg.maxAttempts; attempt++ {
		resp, err = fn()

		statusCode := 0
		if resp != nil {
			statusCode = resp.StatusCode
		}

		if !shouldRetry(err, statusCode) {
			return resp, err
		}

		// Last attempt — return whatever we got.
		if attempt == cfg.maxAttempts-1 {
			break
		}

		// Honour Retry-After from the server when present.
		delay := jitterDelay(attempt, cfg.initialDelay, cfg.maxDelay, cfg.multiplier)
		if resp != nil {
			if ra := parseRetryAfter(resp.Header.Get("Retry-After")); ra > 0 && ra < cfg.maxDelay {
				delay = ra
			}
			// Drain and close the body before retrying to allow connection reuse.
			_ = resp.Body.Close()
		}

		select {
		case <-ctx.Done():
			return nil, ctx.Err()
		case <-time.After(delay):
		}
	}

	return resp, err
}
