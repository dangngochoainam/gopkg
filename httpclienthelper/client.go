package httpclienthelper

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"time"

	"github.com/dangngochoainam/gopkg/commonhelper"
	"github.com/dangngochoainam/gopkg/loghelper"
)

// HttpClient is the public interface for making outbound HTTP requests.
type HttpClient interface {
	Get(ctx context.Context, rawURL string, opts ...RequestOption) (*Response, error)
	Post(ctx context.Context, rawURL string, body interface{}, opts ...RequestOption) (*Response, error)
	Put(ctx context.Context, rawURL string, body interface{}, opts ...RequestOption) (*Response, error)
	Delete(ctx context.Context, rawURL string, opts ...RequestOption) (*Response, error)
}

// Response is the normalised response returned by every HttpClient method.
type Response struct {
	StatusCode int
	Headers    http.Header
	Body       []byte
}

// DecodeJSON unmarshals the response body into dst.
func (r *Response) DecodeJSON(dst interface{}) error {
	return json.Unmarshal(r.Body, dst)
}

// IsSuccess returns true for 2xx status codes.
func (r *Response) IsSuccess() bool {
	return r.StatusCode >= 200 && r.StatusCode <= 299
}

// request is the internal input to do().
type request struct {
	method string
	url    string
	body   interface{} // marshalled to JSON when non-nil
	opts   []RequestOption
}

// --- Per-request options ---------------------------------------------------

type requestConfig struct {
	headers map[string]string
	timeout time.Duration
}

// RequestOption customises a single request at call time.
type RequestOption func(*requestConfig)

// WithHeader adds (or overwrites) a single HTTP header for this request.
func WithHeader(key, value string) RequestOption {
	return func(rc *requestConfig) {
		rc.headers[key] = value
	}
}

// WithTimeout overrides the default client timeout for this request.
func WithTimeout(d time.Duration) RequestOption {
	return func(rc *requestConfig) {
		rc.timeout = d
	}
}

// WithBearerToken sets the Authorization header to "Bearer <token>".
func WithBearerToken(token string) RequestOption {
	return func(rc *requestConfig) {
		rc.headers["Authorization"] = "Bearer " + token
	}
}

// WithBasicAuth sets HTTP Basic Authentication credentials.
func WithBasicAuth(user, pass string) RequestOption {
	return func(rc *requestConfig) {
		req := &http.Request{Header: make(http.Header)}
		req.SetBasicAuth(user, pass)
		rc.headers["Authorization"] = req.Header.Get("Authorization")
	}
}

// --- Implementation -------------------------------------------------------

type httpClient struct {
	cfg httpClientConfig
	raw *http.Client
}

// NewHttpClientHelper constructs a production-ready HttpClient.
// All options have sensible defaults; pass WithXxx() options to override.
func NewHttpClientHelper(opts ...HttpClientOption) HttpClient {
	cfg := newDefaultConfig()
	for _, opt := range opts {
		opt(&cfg)
	}

	transport := cfg.transport
	if transport == nil {
		transport = newDefaultTransport()
	}

	return &httpClient{
		cfg: cfg,
		raw: &http.Client{
			Transport: transport,
			Timeout:   cfg.timeout, // per-attempt timeout; resets on every Do()
		},
	}
}

// Get is a convenience wrapper for HTTP GET.
func (c *httpClient) Get(ctx context.Context, rawURL string, opts ...RequestOption) (*Response, error) {
	return c.do(ctx, &request{method: http.MethodGet, url: rawURL, opts: opts})
}

// Post is a convenience wrapper for HTTP POST.
func (c *httpClient) Post(ctx context.Context, rawURL string, body interface{}, opts ...RequestOption) (*Response, error) {
	return c.do(ctx, &request{method: http.MethodPost, url: rawURL, body: body, opts: opts})
}

// Put is a convenience wrapper for HTTP PUT.
func (c *httpClient) Put(ctx context.Context, rawURL string, body interface{}, opts ...RequestOption) (*Response, error) {
	return c.do(ctx, &request{method: http.MethodPut, url: rawURL, body: body, opts: opts})
}

// Delete is a convenience wrapper for HTTP DELETE.
func (c *httpClient) Delete(ctx context.Context, rawURL string, opts ...RequestOption) (*Response, error) {
	return c.do(ctx, &request{method: http.MethodDelete, url: rawURL, opts: opts})
}

// do executes the request with retry protection.
func (c *httpClient) do(ctx context.Context, req *request) (*Response, error) {
	rc := &requestConfig{
		headers: make(map[string]string),
		timeout: c.cfg.timeout,
	}
	for _, opt := range req.opts {
		opt(rc)
	}

	// Resolve URL (prepend base URL when set).
	rawURL := req.url
	if c.cfg.baseURL != "" {
		rawURL = c.cfg.baseURL + rawURL
	}

	// Use a cloned client when per-request timeout overrides the default.
	// Shallow copy shares the underlying transport and connection pool.
	rawClient := c.raw
	if rc.timeout != c.cfg.timeout {
		clone := *c.raw
		clone.Timeout = rc.timeout
		rawClient = &clone
	}

	retryCfg := retryConfig{
		maxAttempts:  c.cfg.maxRetries,
		initialDelay: c.cfg.retryInitialDelay,
		maxDelay:     c.cfg.retryMaxDelay,
		multiplier:   c.cfg.retryMultiplier,
	}

	start := time.Now()

	resp, err := doWithRetry(ctx, retryCfg, func() (*http.Response, error) {
		return c.executeOnce(ctx, req.method, rawURL, req.body, rc, rawClient)
	})

	duration := time.Since(start)

	if err != nil {
		loghelper.Logger.WithContext(ctx).Infof("http_client method=%s url=%s error=%v duration=%s", req.method, rawURL, err, duration)
		return nil, err
	}

	defer func() { _ = resp.Body.Close() }()
	limitedBody := io.LimitReader(resp.Body, c.cfg.maxResponseBodySize)
	bodyBytes, readErr := io.ReadAll(limitedBody)
	if readErr != nil {
		return nil, fmt.Errorf("httpclienthelper: reading response body: %w", readErr)
	}

	loghelper.Logger.WithContext(ctx).Infof("http_client method=%s url=%s status=%d duration=%s", req.method, rawURL, resp.StatusCode, duration)

	return &Response{
		StatusCode: resp.StatusCode,
		Headers:    resp.Header,
		Body:       bodyBytes,
	}, nil
}

// executeOnce builds and fires a single HTTP request using the provided client.
// Timeout is managed by client.Timeout (http.Client.Timeout), which covers the
// full lifecycle including body reading and resets for each Do() call.
func (c *httpClient) executeOnce(ctx context.Context, method, rawURL string, body interface{}, rc *requestConfig, client *http.Client) (*http.Response, error) {
	// Encode body to JSON when provided.
	var bodyReader io.Reader
	if body != nil {
		data, err := json.Marshal(body)
		if err != nil {
			return nil, fmt.Errorf("httpclienthelper: marshalling request body: %w", err)
		}
		bodyReader = bytes.NewReader(data)
	}

	httpReq, err := http.NewRequestWithContext(ctx, method, rawURL, bodyReader)
	if err != nil {
		return nil, fmt.Errorf("httpclienthelper: building request: %w", err)
	}

	// Default headers first, then per-request headers (allowing override).
	for k, v := range c.cfg.defaultHeaders {
		httpReq.Header.Set(k, v)
	}
	for k, v := range rc.headers {
		httpReq.Header.Set(k, v)
	}
	if body != nil {
		httpReq.Header.Set("Content-Type", "application/json")
	}

	// Forward trace ID from gRPC context to the outbound HTTP request.
	if traceID := ctx.Value(commonhelper.TRACE_ID); traceID != nil {
		httpReq.Header.Set("X-Trace-Id", fmt.Sprintf("%v", traceID))
	}

	return client.Do(httpReq)
}
