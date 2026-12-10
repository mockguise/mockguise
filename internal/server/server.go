// Package server provides the HTTP runtime adapter that dispatches incoming requests to matched stubs.
package server

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"maps"
	"net"
	"net/http"
	"strconv"
	"time"

	"github.com/mockguise/mockguise/internal/core"
)

const (
	defaultHost              = "0.0.0.0"
	defaultPort              = 8080
	defaultReadHeaderTimeout = 5 * time.Second
	defaultIdleTimeout       = 60 * time.Second
	defaultShutdownTimeout   = 5 * time.Second
	healthPath               = "/health"
	contentTypeJSON          = "application/json"
)

// Config configures the HTTP server host, port, and timeouts.
type Config struct {
	Host              string
	Port              int
	ReadHeaderTimeout time.Duration
	IdleTimeout       time.Duration
	Scenarios         core.ScenarioStore
}

// Server serves HTTP mock responses using a StubReader, RequestMatcher, and ResponseBuilder.
type Server struct {
	cfg       Config
	store     core.StubReader
	matcher   core.RequestMatcher
	builder   core.ResponseBuilder
	scenarios core.ScenarioStore
	handler   http.Handler
}

type healthResponse struct {
	Status string `json:"status"`
}

type notFoundResponse struct {
	Error  string `json:"error"`
	Method string `json:"method"`
	Path   string `json:"path"`
}

type errorResponse struct {
	Error string `json:"error"`
}

// New creates a new Server with normalized configuration defaults.
func New(
	cfg Config,
	store core.StubReader,
	matcher core.RequestMatcher,
	builder core.ResponseBuilder,
) *Server {
	s := &Server{
		cfg:       normalizeConfig(cfg),
		store:     store,
		matcher:   matcher,
		builder:   builder,
		scenarios: cfg.Scenarios,
	}
	s.handler = http.HandlerFunc(s.serveHTTP)
	return s
}

// Handler returns the HTTP handler for use with net/http.Server or httptest.
func (s *Server) Handler() http.Handler {
	return s.handler
}

// ListenAndServe starts the HTTP server and gracefully shuts down when ctx is cancelled.
func (s *Server) ListenAndServe(ctx context.Context) error {
	addr := net.JoinHostPort(s.cfg.Host, strconv.Itoa(s.cfg.Port))
	httpSrv := &http.Server{
		Addr:              addr,
		Handler:           s.handler,
		ReadHeaderTimeout: s.cfg.ReadHeaderTimeout,
		IdleTimeout:       s.cfg.IdleTimeout,
	}

	errCh := make(chan error, 1)
	go func() {
		errCh <- httpSrv.ListenAndServe()
	}()

	select {
	case err := <-errCh:
		if err != nil && !errors.Is(err, http.ErrServerClosed) {
			return fmt.Errorf("listen and serve: %w", err)
		}
		return nil
	case <-ctx.Done():
		shutdownCtx, cancel := context.WithTimeout(context.Background(), defaultShutdownTimeout)
		defer cancel()
		if err := httpSrv.Shutdown(shutdownCtx); err != nil {
			return fmt.Errorf("shutdown server: %w", err)
		}
		if err := <-errCh; err != nil && !errors.Is(err, http.ErrServerClosed) {
			return fmt.Errorf("listen and serve: %w", err)
		}
		return nil
	}
}

func (s *Server) serveHTTP(w http.ResponseWriter, r *http.Request) {
	if r.Method == http.MethodGet && r.URL.Path == healthPath {
		s.handleHealth(w)
		return
	}
	s.handleMock(w, r)
}

func (s *Server) handleHealth(w http.ResponseWriter) {
	writeJSON(w, http.StatusOK, healthResponse{Status: "ok"})
}

func (s *Server) handleMock(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()

	req, err := toIncomingRequest(r)
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, errorResponse{Error: "failed to read request"})
		return
	}

	stubs, err := s.store.List(ctx)
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, errorResponse{Error: "failed to list stubs"})
		return
	}

	matchRes, err := s.matcher.Match(ctx, req, stubs)
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, errorResponse{Error: "failed to match request"})
		return
	}

	if !matchRes.Matched {
		writeJSON(w, http.StatusNotFound, notFoundResponse{
			Error:  "no matching stub found",
			Method: req.Method,
			Path:   req.Path,
		})
		return
	}

	rendered, err := s.builder.Build(ctx, req, matchRes.Stub.Response)
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, errorResponse{Error: "failed to build response"})
		return
	}

	if s.scenarios != nil && matchRes.Stub.Scenario != nil && matchRes.Stub.Scenario.NewState != "" {
		if err := s.scenarios.SetState(ctx, matchRes.Stub.Scenario.Name, matchRes.Stub.Scenario.NewState); err != nil {
			writeJSON(w, http.StatusInternalServerError, errorResponse{Error: "failed to update scenario state"})
			return
		}
	}

	writeRenderedResponse(w, rendered)
}

func normalizeConfig(cfg Config) Config {
	if cfg.Host == "" {
		cfg.Host = defaultHost
	}
	if cfg.Port == 0 {
		cfg.Port = defaultPort
	}
	if cfg.ReadHeaderTimeout == 0 {
		cfg.ReadHeaderTimeout = defaultReadHeaderTimeout
	}
	if cfg.IdleTimeout == 0 {
		cfg.IdleTimeout = defaultIdleTimeout
	}
	return cfg
}

func toIncomingRequest(r *http.Request) (core.IncomingRequest, error) {
	var body []byte
	if r.Body != nil {
		var err error
		body, err = io.ReadAll(r.Body)
		_ = r.Body.Close()
		if err != nil {
			return core.IncomingRequest{}, fmt.Errorf("read request body: %w", err)
		}
	}

	return core.IncomingRequest{
		Method:  r.Method,
		Path:    r.URL.Path,
		Headers: maps.Clone(r.Header),
		Query:   maps.Clone(r.URL.Query()),
		Body:    body,
	}, nil
}

func writeJSON(w http.ResponseWriter, status int, payload any) {
	data, err := json.Marshal(payload)
	if err != nil {
		w.WriteHeader(http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", contentTypeJSON)
	w.WriteHeader(status)
	_, _ = w.Write(data)
}

func writeRenderedResponse(w http.ResponseWriter, rendered core.RenderedResponse) {
	for k, v := range rendered.Headers {
		w.Header().Set(k, v)
	}
	w.WriteHeader(rendered.Status)
	if len(rendered.Body) > 0 {
		_, _ = w.Write(rendered.Body)
	}
}
