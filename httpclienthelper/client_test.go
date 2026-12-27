package httpclienthelper

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	"net"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/dangngochoainam/gopkg/commonhelper"
	"github.com/dangngochoainam/gopkg/loghelper"
)

func TestMain(m *testing.M) {
	_ = loghelper.InitZapLogger("debug", "test")
	os.Exit(m.Run())
}

// newTestServer starts an httptest server and returns it along with a channel
// that receives a snapshot of each incoming *http.Request.
// The request body is buffered so callers can read it after the handler returns.
func newTestServer(t *testing.T, statusCode int, body interface{}) (*httptest.Server, <-chan *http.Request) {
	t.Helper()
	ch := make(chan *http.Request, 1)
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// Buffer the body before cloning so callers can decode it later.
		bodyBytes, _ := io.ReadAll(r.Body)
		clone := r.Clone(r.Context())
		clone.Body = io.NopCloser(bytes.NewReader(bodyBytes))
		ch <- clone
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(statusCode)
		if body != nil {
			_ = json.NewEncoder(w).Encode(body)
		}
	}))
	t.Cleanup(srv.Close)
	return srv, ch
}

// --- curl equivalent test --------------------------------------------------

// redirectTransport returns an *http.Transport whose DialContext always connects
// to targetHost regardless of the host in the request URL. This lets tests use
// the canonical URL (e.g. http://localhost:3000/...) while traffic is handled
// by an httptest.Server running on a random port.
func redirectTransport(targetHost string) *http.Transport {
	return &http.Transport{
		DialContext: func(ctx context.Context, network, _ string) (net.Conn, error) {
			return (&net.Dialer{}).DialContext(ctx, network, targetHost)
		},
	}
}

// TestWithHeader_XRequestID reproduces the following curl command:
//
//	curl --location 'http://localhost:3000/api/users/online' \
//	     --header 'X-Request-ID: request_id'
func TestWithHeader_XRequestID(t *testing.T) {
	srv, reqs := newTestServer(t, http.StatusOK, map[string]string{"status": "ok"})

	srvURL, _ := url.Parse(srv.URL)
	client := NewHttpClientHelper(WithTransport(redirectTransport(srvURL.Host)))
	resp, err := client.Get(context.Background(), "http://localhost:3000/api/users/online",
		WithHeader("X-Request-ID", "request_id"),
	)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !resp.IsSuccess() {
		t.Fatalf("expected 2xx, got %d", resp.StatusCode)
	}

	req := <-reqs
	if got := req.Header.Get("X-Request-ID"); got != "request_id" {
		t.Errorf("X-Request-ID: want %q, got %q", "request_id", got)
	}
	if req.URL.Path != "/api/users/online" {
		t.Errorf("path: want /api/users/online, got %s", req.URL.Path)
	}
	if req.Method != http.MethodGet {
		t.Errorf("method: want GET, got %s", req.Method)
	}
}

// --- RequestOption tests ---------------------------------------------------

func TestWithHeader_MultipleHeaders(t *testing.T) {
	srv, reqs := newTestServer(t, http.StatusOK, nil)

	client := NewHttpClientHelper(WithBaseURL(srv.URL))
	_, err := client.Get(context.Background(), "/",
		WithHeader("X-Custom-One", "valueOne"),
		WithHeader("X-Custom-Two", "valueTwo"),
	)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	req := <-reqs
	if got := req.Header.Get("X-Custom-One"); got != "valueOne" {
		t.Errorf("X-Custom-One: want valueOne, got %q", got)
	}
	if got := req.Header.Get("X-Custom-Two"); got != "valueTwo" {
		t.Errorf("X-Custom-Two: want valueTwo, got %q", got)
	}
}

func TestWithBearerToken(t *testing.T) {
	srv, reqs := newTestServer(t, http.StatusOK, nil)

	client := NewHttpClientHelper(WithBaseURL(srv.URL))
	_, err := client.Get(context.Background(), "/protected",
		WithBearerToken("my-secret-token"),
	)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	req := <-reqs
	want := "Bearer my-secret-token"
	if got := req.Header.Get("Authorization"); got != want {
		t.Errorf("Authorization: want %q, got %q", want, got)
	}
}

func TestWithBasicAuth(t *testing.T) {
	srv, reqs := newTestServer(t, http.StatusOK, nil)

	client := NewHttpClientHelper(WithBaseURL(srv.URL))
	_, err := client.Get(context.Background(), "/basic",
		WithBasicAuth("admin", "password123"),
	)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	req := <-reqs
	authHeader := req.Header.Get("Authorization")
	if !strings.HasPrefix(authHeader, "Basic ") {
		t.Errorf("Authorization: expected Basic scheme, got %q", authHeader)
	}
	user, pass, ok := req.BasicAuth()
	if !ok {
		t.Fatal("BasicAuth(): could not parse credentials")
	}
	if user != "admin" || pass != "password123" {
		t.Errorf("BasicAuth credentials: want admin/password123, got %s/%s", user, pass)
	}
}

func TestWithTimeout_PerRequest(t *testing.T) {
	// Server that delays longer than the per-request timeout.
	slow := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		time.Sleep(200 * time.Millisecond)
		w.WriteHeader(http.StatusOK)
	}))
	t.Cleanup(slow.Close)

	// Build client with no retries so the timeout failure is immediate.
	client := NewHttpClientHelper(
		WithBaseURL(slow.URL),
		WithRetryConfig(1, 0, 0, 1),
	)
	_, err := client.Get(context.Background(), "/slow",
		WithTimeout(50*time.Millisecond),
	)
	if err == nil {
		t.Fatal("expected timeout error, got nil")
	}
}

// --- HttpClientOption tests ------------------------------------------------

func TestWithBaseURL(t *testing.T) {
	srv, reqs := newTestServer(t, http.StatusOK, nil)

	client := NewHttpClientHelper(WithBaseURL(srv.URL))
	_, err := client.Get(context.Background(), "/path/to/resource")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	req := <-reqs
	if req.URL.Path != "/path/to/resource" {
		t.Errorf("path: want /path/to/resource, got %s", req.URL.Path)
	}
}

func TestWithDefaultHeaders(t *testing.T) {
	srv, reqs := newTestServer(t, http.StatusOK, nil)

	defaultHeaders := map[string]string{
		"X-App-Version": "1.2.3",
		"X-Client-ID":   "test-suite",
	}
	client := NewHttpClientHelper(
		WithBaseURL(srv.URL),
		WithDefaultHeaders(defaultHeaders),
	)

	// Default headers must be present on every request.
	for _, path := range []string{"/first", "/second"} {
		_, err := client.Get(context.Background(), path)
		if err != nil {
			t.Fatalf("unexpected error on %s: %v", path, err)
		}
		req := <-reqs
		if got := req.Header.Get("X-App-Version"); got != "1.2.3" {
			t.Errorf("%s X-App-Version: want 1.2.3, got %q", path, got)
		}
		if got := req.Header.Get("X-Client-ID"); got != "test-suite" {
			t.Errorf("%s X-Client-ID: want test-suite, got %q", path, got)
		}
	}
}

func TestWithDefaultHeaders_OverriddenByRequestOption(t *testing.T) {
	srv, reqs := newTestServer(t, http.StatusOK, nil)

	client := NewHttpClientHelper(
		WithBaseURL(srv.URL),
		WithDefaultHeaders(map[string]string{"X-Env": "default"}),
	)
	_, err := client.Get(context.Background(), "/",
		WithHeader("X-Env", "override"),
	)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	req := <-reqs
	if got := req.Header.Get("X-Env"); got != "override" {
		t.Errorf("X-Env: want override, got %q", got)
	}
}

func TestWithMaxResponseBodySize(t *testing.T) {
	// Server returns a 20-byte body; client limits to 5 bytes.
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte("0123456789ABCDEFGHIJ"))
	}))
	t.Cleanup(srv.Close)

	client := NewHttpClientHelper(
		WithBaseURL(srv.URL),
		WithMaxResponseBodySize(5),
	)
	resp, err := client.Get(context.Background(), "/big")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(resp.Body) != 5 {
		t.Errorf("body length: want 5, got %d", len(resp.Body))
	}
	if string(resp.Body) != "01234" {
		t.Errorf("body content: want %q, got %q", "01234", string(resp.Body))
	}
}

func TestWithClientTimeout(t *testing.T) {
	slow := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		time.Sleep(200 * time.Millisecond)
		w.WriteHeader(http.StatusOK)
	}))
	t.Cleanup(slow.Close)

	client := NewHttpClientHelper(
		WithBaseURL(slow.URL),
		WithClientTimeout(50*time.Millisecond),
		WithRetryConfig(1, 0, 0, 1),
	)
	_, err := client.Get(context.Background(), "/slow")
	if err == nil {
		t.Fatal("expected timeout error, got nil")
	}
}

func TestWithRetryConfig_RetriesOn500(t *testing.T) {
	attempts := 0
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		attempts++
		if attempts < 3 {
			w.WriteHeader(http.StatusInternalServerError)
			return
		}
		w.WriteHeader(http.StatusOK)
	}))
	t.Cleanup(srv.Close)

	client := NewHttpClientHelper(
		WithBaseURL(srv.URL),
		WithRetryConfig(3, 1*time.Millisecond, 10*time.Millisecond, 2.0),
	)
	resp, err := client.Get(context.Background(), "/flaky")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if resp.StatusCode != http.StatusOK {
		t.Errorf("status: want 200, got %d", resp.StatusCode)
	}
	if attempts != 3 {
		t.Errorf("attempts: want 3, got %d", attempts)
	}
}

func TestWithRetryConfig_NoRetryOn4xx(t *testing.T) {
	attempts := 0
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		attempts++
		w.WriteHeader(http.StatusBadRequest)
	}))
	t.Cleanup(srv.Close)

	client := NewHttpClientHelper(
		WithBaseURL(srv.URL),
		WithRetryConfig(3, 1*time.Millisecond, 10*time.Millisecond, 2.0),
	)
	resp, err := client.Get(context.Background(), "/bad")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if resp.StatusCode != http.StatusBadRequest {
		t.Errorf("status: want 400, got %d", resp.StatusCode)
	}
	if attempts != 1 {
		t.Errorf("attempts: want 1 (no retry), got %d", attempts)
	}
}

// --- HTTP method tests -----------------------------------------------------

func TestPost_SendsJSONBody(t *testing.T) {
	srv, reqs := newTestServer(t, http.StatusCreated, nil)

	type payload struct {
		Name string `json:"name"`
	}

	client := NewHttpClientHelper(WithBaseURL(srv.URL))
	resp, err := client.Post(context.Background(), "/users", payload{Name: "alice"})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if resp.StatusCode != http.StatusCreated {
		t.Errorf("status: want 201, got %d", resp.StatusCode)
	}

	req := <-reqs
	if req.Method != http.MethodPost {
		t.Errorf("method: want POST, got %s", req.Method)
	}
	if ct := req.Header.Get("Content-Type"); ct != "application/json" {
		t.Errorf("Content-Type: want application/json, got %q", ct)
	}
	var got payload
	if err := json.NewDecoder(req.Body).Decode(&got); err != nil {
		t.Fatalf("decoding request body: %v", err)
	}
	if got.Name != "alice" {
		t.Errorf("body.Name: want alice, got %q", got.Name)
	}
}

func TestPut_SendsJSONBody(t *testing.T) {
	srv, reqs := newTestServer(t, http.StatusOK, nil)

	type payload struct {
		ID   int    `json:"id"`
		Name string `json:"name"`
	}

	client := NewHttpClientHelper(WithBaseURL(srv.URL))
	_, err := client.Put(context.Background(), "/users/1", payload{ID: 1, Name: "bob"})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	req := <-reqs
	if req.Method != http.MethodPut {
		t.Errorf("method: want PUT, got %s", req.Method)
	}
	var got payload
	_ = json.NewDecoder(req.Body).Decode(&got)
	if got.Name != "bob" {
		t.Errorf("body.Name: want bob, got %q", got.Name)
	}
}

func TestDelete(t *testing.T) {
	srv, reqs := newTestServer(t, http.StatusNoContent, nil)

	client := NewHttpClientHelper(WithBaseURL(srv.URL))
	resp, err := client.Delete(context.Background(), "/users/42")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if resp.StatusCode != http.StatusNoContent {
		t.Errorf("status: want 204, got %d", resp.StatusCode)
	}

	req := <-reqs
	if req.Method != http.MethodDelete {
		t.Errorf("method: want DELETE, got %s", req.Method)
	}
}

// --- Context / trace-ID forwarding -----------------------------------------

func TestTraceID_ForwardedFromContext(t *testing.T) {
	srv, reqs := newTestServer(t, http.StatusOK, nil)

	ctx := context.WithValue(context.Background(), commonhelper.TRACE_ID, "trace-abc-123")
	client := NewHttpClientHelper(WithBaseURL(srv.URL))
	_, err := client.Get(ctx, "/traced")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	req := <-reqs
	if got := req.Header.Get("X-Trace-Id"); got != "trace-abc-123" {
		t.Errorf("X-Trace-Id: want trace-abc-123, got %q", got)
	}
}

// --- Response helpers ------------------------------------------------------

func TestResponse_DecodeJSON(t *testing.T) {
	type body struct {
		Message string `json:"message"`
	}

	srv, _ := newTestServer(t, http.StatusOK, body{Message: "hello"})

	client := NewHttpClientHelper(WithBaseURL(srv.URL))
	resp, err := client.Get(context.Background(), "/msg")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	var got body
	if err := resp.DecodeJSON(&got); err != nil {
		t.Fatalf("DecodeJSON: %v", err)
	}
	if got.Message != "hello" {
		t.Errorf("message: want hello, got %q", got.Message)
	}
}

func TestResponse_IsSuccess(t *testing.T) {
	cases := []struct {
		code    int
		success bool
	}{
		{200, true},
		{201, true},
		{299, true},
		{300, false},
		{400, false},
		{500, false},
	}

	for _, tc := range cases {
		r := &Response{StatusCode: tc.code}
		if got := r.IsSuccess(); got != tc.success {
			t.Errorf("IsSuccess(%d): want %v, got %v", tc.code, tc.success, got)
		}
	}
}
