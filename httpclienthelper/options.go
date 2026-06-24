package httpclienthelper

import (
	"net/http"
	"time"
)

type httpClientConfig struct {
	baseURL             string
	timeout             time.Duration
	defaultHeaders      map[string]string
	maxResponseBodySize int64
	transport           *http.Transport

	// retry
	maxRetries        int
	retryInitialDelay time.Duration
	retryMaxDelay     time.Duration
	retryMultiplier   float64
}

func newDefaultConfig() httpClientConfig {
	return httpClientConfig{
		timeout:             30 * time.Second,
		maxResponseBodySize: 10 * 1024 * 1024, // 10 MB
		maxRetries:          3,
		retryInitialDelay:   100 * time.Millisecond,
		retryMaxDelay:       10 * time.Second,
		retryMultiplier:     2.0,
	}
}

// HttpClientOption is a functional option applied at construction time.
type HttpClientOption func(*httpClientConfig)

// WithBaseURL sets a base URL prepended to every request.
func WithBaseURL(url string) HttpClientOption {
	return func(c *httpClientConfig) {
		c.baseURL = url
	}
}

// WithClientTimeout sets the default per-attempt timeout (http.Client.Timeout).
// This covers the full request lifecycle including body reading and resets for
// each retry attempt. Override for a single call with the WithTimeout request option.
func WithClientTimeout(d time.Duration) HttpClientOption {
	return func(c *httpClientConfig) {
		c.timeout = d
	}
}

// WithRetryConfig configures exponential backoff retry behaviour.
func WithRetryConfig(maxAttempts int, initial, max time.Duration, multiplier float64) HttpClientOption {
	return func(c *httpClientConfig) {
		c.maxRetries = maxAttempts
		c.retryInitialDelay = initial
		c.retryMaxDelay = max
		c.retryMultiplier = multiplier
	}
}

// WithDefaultHeaders sets headers sent with every request.
func WithDefaultHeaders(headers map[string]string) HttpClientOption {
	return func(c *httpClientConfig) {
		c.defaultHeaders = headers
	}
}

// WithMaxResponseBodySize limits how many bytes are read from the response body
// to prevent OOM on malicious or broken responses.
func WithMaxResponseBodySize(bytes int64) HttpClientOption {
	return func(c *httpClientConfig) {
		c.maxResponseBodySize = bytes
	}
}

// WithTransport replaces the underlying http.Transport. Intended for tests.
func WithTransport(t *http.Transport) HttpClientOption {
	return func(c *httpClientConfig) {
		c.transport = t
	}
}
