package httpx

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"multi-system/yq-tablehandle-system/backend/utility/config"
	"multi-system/yq-tablehandle-system/backend/utility/requestid"
)

func TestClientSendsHeadersAndDecodesJSON(t *testing.T) {
	var auth, clientHeader, requestID, traceparent string
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		auth = r.Header.Get("Authorization")
		clientHeader = r.Header.Get("X-Client")
		requestID = r.Header.Get(HeaderRequestID)
		traceparent = r.Header.Get("traceparent")
		_, _ = w.Write([]byte(`{"id":7,"name":"demo"}`))
	}))
	defer server.Close()

	registry := NewRegistry(config.HTTP{Services: map[string]config.HTTPService{
		"demo": {
			BaseURL: server.URL,
			Timeout: time.Second,
			Headers: map[string]string{"X-Client": "gf-template"},
			Auth:    config.HTTPAuth{Type: "bearer", Token: "token-123"},
		},
	}})
	client, err := registry.New("demo")
	if err != nil {
		t.Fatalf("New() error = %v", err)
	}

	type item struct {
		ID   int    `json:"id"`
		Name string `json:"name"`
	}
	ctx := requestid.With(context.Background(), "req-123")
	got, err := GetJSON[item](ctx, client, "/items/7")
	if err != nil {
		t.Fatalf("GetJSON() error = %v", err)
	}
	if got.ID != 7 || got.Name != "demo" {
		t.Fatalf("GetJSON() = %+v", got)
	}
	if auth != "Bearer token-123" {
		t.Fatalf("Authorization = %q", auth)
	}
	if clientHeader != "gf-template" {
		t.Fatalf("X-Client = %q", clientHeader)
	}
	if requestID != "req-123" {
		t.Fatalf("%s = %q, want the request id from ctx", HeaderRequestID, requestID)
	}
	assertTraceparent(t, traceparent)
}

// assertTraceparent checks the W3C traceparent format injected by gclient's
// OpenTelemetry middleware: 00-<32 hex trace id>-<16 hex span id>-<flags>.
func assertTraceparent(t *testing.T, value string) {
	t.Helper()
	parts := strings.Split(value, "-")
	if len(parts) != 4 {
		t.Fatalf("traceparent = %q, want 4 dash-separated parts", value)
	}
	if parts[0] != "00" || len(parts[1]) != 32 || len(parts[2]) != 16 {
		t.Fatalf("traceparent = %q, want version 00 with a 32-char trace id and 16-char span id", value)
	}
}

func TestClientPerCallHeadersOverrideDefaults(t *testing.T) {
	var clientHeader, perCall string
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		clientHeader = r.Header.Get("X-Client")
		perCall = r.Header.Get("X-Per-Call")
		_, _ = w.Write([]byte(`{}`))
	}))
	defer server.Close()

	registry := NewRegistry(config.HTTP{Services: map[string]config.HTTPService{
		"demo": {
			BaseURL: server.URL,
			Timeout: time.Second,
			Headers: map[string]string{"X-Client": "default"},
		},
	}})
	client, _ := registry.New("demo")

	resp, err := client.Do(context.Background(), http.MethodGet, "/ping", nil, map[string]string{
		"X-Client":   "override",
		"X-Per-Call": "1",
	})
	if err != nil {
		t.Fatalf("Do() error = %v", err)
	}
	_ = resp.Body.Close()
	if clientHeader != "override" {
		t.Fatalf("X-Client = %q, want the per-call override", clientHeader)
	}
	if perCall != "1" {
		t.Fatalf("X-Per-Call = %q", perCall)
	}

	// The override must not leak into the shared client.
	if _, err := client.Do(context.Background(), http.MethodGet, "/ping", nil, nil); err != nil {
		t.Fatalf("Do() error = %v", err)
	}
	if clientHeader != "default" {
		t.Fatalf("X-Client after per-call override = %q, want default", clientHeader)
	}
}

func TestClientReturnsHTTPErrorFor4xx(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		http.Error(w, `{"error":"not found"}`, http.StatusNotFound)
	}))
	defer server.Close()

	registry := NewRegistry(config.HTTP{Services: map[string]config.HTTPService{
		"demo": {BaseURL: server.URL, Timeout: time.Second},
	}})
	client, _ := registry.New("demo")

	_, err := GetJSON[map[string]any](context.Background(), client, "/missing")
	var httpErr *HTTPError
	if !errors.As(err, &httpErr) {
		t.Fatalf("error = %v, want *HTTPError", err)
	}
	if httpErr.StatusCode != http.StatusNotFound {
		t.Fatalf("StatusCode = %d", httpErr.StatusCode)
	}
}

func TestClientRetries5xx(t *testing.T) {
	var calls int32
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if atomic.AddInt32(&calls, 1) < 3 {
			http.Error(w, "temporary", http.StatusBadGateway)
			return
		}
		_, _ = w.Write([]byte(`{"ok":true}`))
	}))
	defer server.Close()

	registry := NewRegistry(config.HTTP{Services: map[string]config.HTTPService{
		"flaky": {
			BaseURL: server.URL,
			Timeout: time.Second,
			Retry:   config.HTTPRetry{Max: 3, Backoff: time.Millisecond},
		},
	}})
	client, _ := registry.New("flaky")

	got, err := GetJSON[map[string]bool](context.Background(), client, "/ping")
	if err != nil {
		t.Fatalf("GetJSON() error = %v", err)
	}
	if !(*got)["ok"] {
		t.Fatalf("response = %v", *got)
	}
	if calls != 3 {
		t.Fatalf("server calls = %d, want 3", calls)
	}
}

func TestRegistryRejectsUnknownService(t *testing.T) {
	registry := NewRegistry(config.HTTP{})
	if _, err := registry.New("missing"); err == nil {
		t.Fatal("expected an error for an unknown service")
	}
}
