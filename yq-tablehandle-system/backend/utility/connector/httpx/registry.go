// Package httpx provides named HTTP clients for external services. Every
// service is declared under http.services in configuration; application code
// asks the registry for a client by name instead of building clients ad hoc.
//
// Clients are built on GoFrame's github.com/gogf/gf/v2/net/gclient, so every
// call:
//
//   - injects the OpenTelemetry context (W3C traceparent header) derived from
//     ctx. GoFrame's HTTP server extracts it automatically, so a trace started
//     by an inbound request continues through every downstream HTTP hop;
//   - forwards the request id from ctx as the x-request-id header, matching
//     grpcx, so logs from HTTP, gRPC and async consumers can be correlated;
//   - records client spans, and dumps request/response details once a real
//     OpenTelemetry provider (e.g. an OTLP exporter) is installed.
package httpx

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"sync"
	"time"

	"github.com/gogf/gf/v2/net/gclient"

	"multi-system/yq-tablehandle-system/backend/utility/config"
	"multi-system/yq-tablehandle-system/backend/utility/requestid"
)

// HeaderRequestID carries the request id between HTTP services. It matches
// grpcx.HeaderRequestID so the id survives HTTP -> gRPC -> HTTP chains.
const HeaderRequestID = "x-request-id"

const contentTypeJSON = "application/json; charset=utf-8"

// Registry builds clients from configuration and caches them by name.
type Registry struct {
	mu       sync.RWMutex
	services map[string]config.HTTPService
	clients  map[string]*Client
}

func NewRegistry(cfg config.HTTP) *Registry {
	return &Registry{
		services: cfg.Services,
		clients:  make(map[string]*Client, len(cfg.Services)),
	}
}

// New returns the named client, creating it on first use.
func (r *Registry) New(name string) (*Client, error) {
	r.mu.RLock()
	client, ok := r.clients[name]
	r.mu.RUnlock()
	if ok {
		return client, nil
	}

	r.mu.Lock()
	defer r.mu.Unlock()
	if client, ok = r.clients[name]; ok {
		return client, nil
	}
	service, ok := r.services[name]
	if !ok {
		return nil, fmt.Errorf("http service %q is not configured", name)
	}
	client, err := newClient(name, service)
	if err != nil {
		return nil, err
	}
	r.clients[name] = client
	return client, nil
}

// Names returns configured service names.
func (r *Registry) Names() []string {
	names := make([]string, 0, len(r.services))
	for name := range r.services {
		names = append(names, name)
	}
	return names
}

// Client is a configured HTTP client for one external service. It is safe for
// concurrent use.
type Client struct {
	name    string
	baseURL string
	retry   config.HTTPRetry
	http    *gclient.Client
}

func newClient(name string, service config.HTTPService) (*Client, error) {
	baseURL := strings.TrimRight(service.BaseURL, "/")
	parsed, err := url.Parse(baseURL)
	if err != nil {
		return nil, fmt.Errorf("http service %q has an invalid baseURL: %w", name, err)
	}
	if parsed.Scheme == "" || parsed.Host == "" {
		return nil, fmt.Errorf("http service %q baseURL %q must include a scheme and host", name, baseURL)
	}
	switch service.Auth.Type {
	case "", "bearer", "basic":
	default:
		return nil, fmt.Errorf("http service %q has unsupported auth.type %q", name, service.Auth.Type)
	}

	// Clone the standard transport instead of using gclient.New: gclient's
	// default transport disables TLS verification and keep-alive, which a
	// template should not do silently.
	transport := http.DefaultTransport.(*http.Transport).Clone()
	client := gclient.NewWithHttpClient(&http.Client{
		Transport: transport,
		Timeout:   service.Timeout,
	})
	client.SetContentType(contentTypeJSON).
		SetHeaderMap(service.Headers).
		Use(propagateRequestID)
	switch service.Auth.Type {
	case "bearer":
		client.SetHeader("Authorization", "Bearer "+service.Auth.Token)
	case "basic":
		client.SetBasicAuth(service.Auth.Username, service.Auth.Password)
	}
	return &Client{name: name, baseURL: baseURL, retry: service.Retry, http: client}, nil
}

// propagateRequestID copies the request id from the context into the outgoing
// header. It is appended after gclient's built-in observability middleware,
// which injects the OpenTelemetry traceparent header.
func propagateRequestID(c *gclient.Client, r *http.Request) (*gclient.Response, error) {
	if id := requestid.From(r.Context()); id != "" && r.Header.Get(HeaderRequestID) == "" {
		r.Header.Set(HeaderRequestID, id)
	}
	return c.Next(r)
}

// Name returns the configured service name.
func (c *Client) Name() string {
	return c.name
}

// Raw exposes the underlying gclient for features this package does not wrap,
// such as form/multipart uploads, response dump and service discovery. Headers
// set on it are shared by every call of this client; clone it for per-call
// changes.
func (c *Client) Raw() *gclient.Client {
	return c.http
}

// Do sends a request and retries network errors and 5xx responses. The body is
// replayed for every attempt. A 4xx or 2xx response is returned to the caller
// as-is; it is the caller's job to inspect the status code and close the body.
func (c *Client) Do(ctx context.Context, method, path string, body []byte, headers map[string]string) (*http.Response, error) {
	target, err := c.resolve(path)
	if err != nil {
		return nil, err
	}

	client := c.http
	if len(headers) > 0 {
		// gclient has no per-request headers, so clone: setting them on the
		// shared client would race with concurrent calls.
		client = c.http.Clone().SetHeaderMap(headers)
	}

	attempts := max(c.retry.Max+1, 1)
	var lastErr error
	for attempt := range attempts {
		var (
			resp *gclient.Response
			err  error
		)
		if len(body) > 0 {
			resp, err = client.DoRequest(ctx, method, target, body)
		} else {
			resp, err = client.DoRequest(ctx, method, target)
		}

		switch {
		case err != nil:
			lastErr = fmt.Errorf("call %s %s: %w", method, target, err)
			if resp != nil {
				_ = resp.Close()
			}
		case resp.StatusCode < http.StatusInternalServerError && resp.StatusCode != http.StatusTooManyRequests:
			return resp.Response, nil
		default:
			raw, _ := io.ReadAll(io.LimitReader(resp.Body, 4096))
			_ = resp.Close()
			lastErr = &HTTPError{
				Method:     method,
				URL:        target,
				StatusCode: resp.StatusCode,
				Body:       strings.TrimSpace(string(raw)),
			}
		}

		if attempt+1 < attempts {
			backoff := c.retry.Backoff * time.Duration(1<<attempt)
			select {
			case <-ctx.Done():
				return nil, ctx.Err()
			case <-time.After(backoff):
			}
		}
	}
	return nil, lastErr
}

// GetJSON issues a GET request and decodes a successful JSON response into T.
func GetJSON[T any](ctx context.Context, client *Client, path string) (*T, error) {
	return doJSON[T](ctx, client, http.MethodGet, path, nil)
}

// PostJSON issues a POST request with a JSON payload and decodes the response.
func PostJSON[T any](ctx context.Context, client *Client, path string, payload any) (*T, error) {
	return doJSON[T](ctx, client, http.MethodPost, path, payload)
}

func doJSON[T any](ctx context.Context, client *Client, method, path string, payload any) (*T, error) {
	var body []byte
	if payload != nil {
		encoded, err := json.Marshal(payload)
		if err != nil {
			return nil, fmt.Errorf("encode request payload: %w", err)
		}
		body = encoded
	}
	resp, err := client.Do(ctx, method, path, body, nil)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	raw, err := io.ReadAll(io.LimitReader(resp.Body, 4<<20))
	if err != nil {
		return nil, fmt.Errorf("read response body: %w", err)
	}
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return nil, &HTTPError{
			Method:     method,
			URL:        resp.Request.URL.String(),
			StatusCode: resp.StatusCode,
			Body:       strings.TrimSpace(string(raw)),
		}
	}
	var result T
	if len(raw) == 0 {
		return &result, nil
	}
	if err := json.Unmarshal(raw, &result); err != nil {
		return nil, fmt.Errorf("decode response from %s: %w", resp.Request.URL, err)
	}
	return &result, nil
}

func (c *Client) resolve(path string) (string, error) {
	if strings.HasPrefix(path, "http://") || strings.HasPrefix(path, "https://") {
		return path, nil
	}
	if !strings.HasPrefix(path, "/") {
		path = "/" + path
	}
	return c.baseURL + path, nil
}

// HTTPError describes a non-success response.
type HTTPError struct {
	Method     string
	URL        string
	StatusCode int
	Body       string
}

func (e *HTTPError) Error() string {
	body := e.Body
	if len(body) > 512 {
		body = body[:512] + "..."
	}
	return fmt.Sprintf("%s %s returned http %d: %s", e.Method, e.URL, e.StatusCode, body)
}
