package server_test

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"net"
	"net/http"
	"net/http/httptest"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/mockguise/mockguise/internal/core"
	"github.com/mockguise/mockguise/internal/matcher"
	"github.com/mockguise/mockguise/internal/response"
	"github.com/mockguise/mockguise/internal/server"
	"github.com/mockguise/mockguise/internal/storage"
)

var errStubFailure = errors.New("stub failure")

type failingStore struct {
	err error
}

func (f failingStore) List(_ context.Context) ([]core.Stub, error) {
	return nil, f.err
}

func (f failingStore) Get(_ context.Context, _ string) (core.Stub, error) {
	return core.Stub{}, f.err
}

type failingMatcher struct {
	err error
}

func (f failingMatcher) Match(_ context.Context, _ core.IncomingRequest, _ []core.Stub) (core.MatchResult, error) {
	return core.MatchResult{}, f.err
}

type failingBuilder struct {
	err error
}

func (f failingBuilder) Build(
	_ context.Context,
	_ core.IncomingRequest,
	_ core.ResponseDefinition,
) (core.RenderedResponse, error) {
	return core.RenderedResponse{}, f.err
}

type errReader struct{}

func (errReader) Read(_ []byte) (int, error) {
	return 0, errStubFailure
}

func (errReader) Close() error {
	return nil
}

func newTestServer(t *testing.T) *httptest.Server {
	t.Helper()
	store := storage.NewMemoryStubStore()
	err := store.Save(context.Background(), core.Stub{
		ID: "users-get",
		Request: core.RequestPattern{
			Method: http.MethodGet,
			Path:   core.StringMatcher{Operator: core.MatchExact, Value: "/api/users"},
			Headers: map[string]core.StringMatcher{
				"X-Tenant": {Operator: core.MatchExact, Value: "acme"},
			},
			Query: map[string]core.StringMatcher{
				"role": {Operator: core.MatchExact, Value: "admin"},
			},
		},
		Response: core.ResponseDefinition{
			Status:  http.StatusCreated,
			Headers: map[string]string{"Content-Type": "application/json", "X-Mock": "yes"},
			Body:    `{"users":["alice"]}`,
		},
	})
	if err != nil {
		t.Fatalf("save stub: %v", err)
	}

	srv := server.New(server.Config{}, store, matcher.NewEngine(), response.NewStaticBuilder())
	return httptest.NewServer(srv.Handler())
}

func TestServerHealth(t *testing.T) {
	t.Parallel()
	ts := newTestServer(t)
	defer ts.Close()

	req, err := http.NewRequestWithContext(context.Background(), http.MethodGet, ts.URL+"/health", nil)
	if err != nil {
		t.Fatalf("new request: %v", err)
	}
	resp, err := ts.Client().Do(req)
	if err != nil {
		t.Fatalf("do request: %v", err)
	}
	defer func() { _ = resp.Body.Close() }()

	if resp.StatusCode != http.StatusOK {
		t.Fatalf("expected 200, got %d", resp.StatusCode)
	}
	if ct := resp.Header.Get("Content-Type"); ct != "application/json" {
		t.Fatalf("expected application/json, got %q", ct)
	}
	body, _ := io.ReadAll(resp.Body)
	if string(body) != `{"status":"ok"}` {
		t.Fatalf("unexpected health body: %s", body)
	}
}

func TestServerMatchedRequest(t *testing.T) {
	t.Parallel()
	ts := newTestServer(t)
	defer ts.Close()

	req, err := http.NewRequestWithContext(
		context.Background(),
		http.MethodGet,
		ts.URL+"/api/users?role=admin",
		strings.NewReader("ignored"),
	)
	if err != nil {
		t.Fatalf("new request: %v", err)
	}
	req.Header.Set("X-Tenant", "acme")

	resp, err := ts.Client().Do(req)
	if err != nil {
		t.Fatalf("do request: %v", err)
	}
	defer func() { _ = resp.Body.Close() }()

	if resp.StatusCode != http.StatusCreated {
		t.Fatalf("expected 201, got %d", resp.StatusCode)
	}
	if resp.Header.Get("X-Mock") != "yes" {
		t.Fatalf("expected X-Mock header")
	}
	body, _ := io.ReadAll(resp.Body)
	if string(body) != `{"users":["alice"]}` {
		t.Fatalf("unexpected body: %s", body)
	}
}

func TestServerNotFound(t *testing.T) {
	t.Parallel()
	ts := newTestServer(t)
	defer ts.Close()

	req, err := http.NewRequestWithContext(context.Background(), http.MethodPost, ts.URL+"/unknown", nil)
	if err != nil {
		t.Fatalf("new request: %v", err)
	}
	resp, err := ts.Client().Do(req)
	if err != nil {
		t.Fatalf("do request: %v", err)
	}
	defer func() { _ = resp.Body.Close() }()

	if resp.StatusCode != http.StatusNotFound {
		t.Fatalf("expected 404, got %d", resp.StatusCode)
	}
	var payload map[string]string
	if err := json.NewDecoder(resp.Body).Decode(&payload); err != nil {
		t.Fatalf("decode 404 json: %v", err)
	}
	if payload["error"] != "no matching stub found" || payload["method"] != "POST" || payload["path"] != "/unknown" {
		t.Fatalf("unexpected 404 payload: %v", payload)
	}
}

func TestServerInternalErrors(t *testing.T) {
	t.Parallel()

	matchedStore := storage.NewMemoryStubStore()
	_ = matchedStore.Save(context.Background(), core.Stub{
		ID: "s1",
		Request: core.RequestPattern{
			Method: http.MethodGet,
			Path:   core.StringMatcher{Operator: core.MatchExact, Value: "/any"},
		},
	})

	cases := []struct {
		name    string
		store   core.StubReader
		matcher core.RequestMatcher
		builder core.ResponseBuilder
		req     *http.Request
	}{
		{
			name:    "body read error",
			store:   storage.NewMemoryStubStore(),
			matcher: matcher.NewEngine(),
			builder: response.NewStaticBuilder(),
			req:     httptest.NewRequest(http.MethodPost, "/any", errReader{}),
		},
		{
			name:    "store error",
			store:   failingStore{err: errStubFailure},
			matcher: matcher.NewEngine(),
			builder: response.NewStaticBuilder(),
			req:     httptest.NewRequest(http.MethodGet, "/any", nil),
		},
		{
			name:    "matcher error",
			store:   storage.NewMemoryStubStore(),
			matcher: failingMatcher{err: errStubFailure},
			builder: response.NewStaticBuilder(),
			req:     httptest.NewRequest(http.MethodGet, "/any", nil),
		},
		{
			name:    "builder error",
			store:   matchedStore,
			matcher: matcher.NewEngine(),
			builder: failingBuilder{err: errStubFailure},
			req:     httptest.NewRequest(http.MethodGet, "/any", nil),
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			srv := server.New(server.Config{}, tc.store, tc.matcher, tc.builder)
			rec := httptest.NewRecorder()
			srv.Handler().ServeHTTP(rec, tc.req)
			if rec.Code != http.StatusInternalServerError {
				t.Fatalf("expected 500, got %d", rec.Code)
			}
		})
	}
}

func TestServerListenAndServeGracefulShutdown(t *testing.T) {
	t.Parallel()

	port := findFreePort(t)
	srv := server.New(
		server.Config{Host: "127.0.0.1", Port: port},
		storage.NewMemoryStubStore(),
		matcher.NewEngine(),
		response.NewStaticBuilder(),
	)

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	errCh := make(chan error, 1)
	go func() {
		errCh <- srv.ListenAndServe(ctx)
	}()

	addr := net.JoinHostPort("127.0.0.1", strconv.Itoa(port))
	waitForHealth(t, "http://"+addr+"/health")

	cancel()
	select {
	case err := <-errCh:
		if err != nil {
			t.Fatalf("expected nil error on graceful shutdown, got %v", err)
		}
	case <-time.After(3 * time.Second):
		t.Fatal("server did not shut down in time")
	}
}

func TestServerListenAndServeBindError(t *testing.T) {
	t.Parallel()

	ln, err := (&net.ListenConfig{}).Listen(context.Background(), "tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatalf("listen: %v", err)
	}
	defer func() { _ = ln.Close() }()

	port := ln.Addr().(*net.TCPAddr).Port
	srv := server.New(
		server.Config{Host: "127.0.0.1", Port: port},
		storage.NewMemoryStubStore(),
		matcher.NewEngine(),
		response.NewStaticBuilder(),
	)

	err = srv.ListenAndServe(context.Background())
	if err == nil {
		t.Fatal("expected bind error, got nil")
	}
}

func findFreePort(t *testing.T) int {
	t.Helper()
	ln, err := (&net.ListenConfig{}).Listen(context.Background(), "tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatalf("find free port: %v", err)
	}
	defer func() { _ = ln.Close() }()
	return ln.Addr().(*net.TCPAddr).Port
}

func waitForHealth(t *testing.T, url string) {
	t.Helper()
	client := &http.Client{Timeout: 200 * time.Millisecond}
	deadline := time.Now().Add(2 * time.Second)
	for time.Now().Before(deadline) {
		req, _ := http.NewRequestWithContext(context.Background(), http.MethodGet, url, nil)
		resp, err := client.Do(req)
		if err == nil {
			_ = resp.Body.Close()
			if resp.StatusCode == http.StatusOK {
				return
			}
		}
		time.Sleep(20 * time.Millisecond)
	}
	t.Fatalf("health endpoint %s did not become ready", url)
}
