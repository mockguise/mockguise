package main

import (
	"bytes"
	"context"
	"errors"
	"net"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/mockguise/mockguise/internal/server"
)

const (
	cmdServe        = "serve"
	cmdValidate     = "validate"
	flagMappingsDir = "--mappings-dir"
	flagHost        = "--host"
	flagPort        = "--port"
	loopbackHost    = "127.0.0.1"
)

var errMockServeFailure = errors.New("mock serve failure")

func TestRunUsageAndUnknownCommands(t *testing.T) {
	t.Parallel()

	t.Run("no args", func(t *testing.T) {
		t.Parallel()
		var stdout, stderr bytes.Buffer
		if code := run(nil, &stdout, &stderr); code != 1 {
			t.Fatalf("expected exit 1, got %d", code)
		}
		if !strings.Contains(stderr.String(), "Usage:") {
			t.Fatalf("expected usage in stderr, got %q", stderr.String())
		}
	})

	t.Run("unknown command", func(t *testing.T) {
		t.Parallel()
		var stdout, stderr bytes.Buffer
		if code := run([]string{"bogus"}, &stdout, &stderr); code != 1 {
			t.Fatalf("expected exit 1, got %d", code)
		}
		if !strings.Contains(stderr.String(), "unknown command: bogus") {
			t.Fatalf("expected unknown command message, got %q", stderr.String())
		}
	})

	t.Run("help command", func(t *testing.T) {
		t.Parallel()
		var stdout, stderr bytes.Buffer
		if code := run([]string{"help"}, &stdout, &stderr); code != 0 {
			t.Fatalf("expected exit 0, got %d", code)
		}
		if !strings.Contains(stdout.String(), "Usage:") {
			t.Fatalf("expected usage in stdout, got %q", stdout.String())
		}
	})
}

func TestRunValidateValidMappings(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()
	err := os.WriteFile(filepath.Join(dir, "ok.yaml"), []byte("request:\n  path: /ok\n"), 0o600)
	if err != nil {
		t.Fatalf("write file: %v", err)
	}

	var stdout, stderr bytes.Buffer
	code := run([]string{cmdValidate, flagMappingsDir, dir}, &stdout, &stderr)
	if code != 0 {
		t.Fatalf("expected exit 0, got %d (stderr: %s)", code, stderr.String())
	}
	if !strings.Contains(stdout.String(), "are valid") {
		t.Fatalf("expected valid confirmation, got %q", stdout.String())
	}
}

func TestRunValidateInvalidMappings(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "a.yaml"), []byte("response:\n  status: 999\n"), 0o600); err != nil {
		t.Fatalf("write a.yaml: %v", err)
	}
	if err := os.WriteFile(filepath.Join(dir, "b.yaml"), []byte("unknownKey: true\n"), 0o600); err != nil {
		t.Fatalf("write b.yaml: %v", err)
	}

	var stdout, stderr bytes.Buffer
	code := run([]string{cmdValidate, flagMappingsDir, dir}, &stdout, &stderr)
	if code != 1 {
		t.Fatalf("expected exit 1, got %d", code)
	}
	out := stderr.String()
	if !strings.Contains(out, "a.yaml:0 (response.status):") {
		t.Errorf("expected formatted field error in stderr, got %q", out)
	}
	if !strings.Contains(out, "b.yaml:1:") {
		t.Errorf("expected formatted unknown-field error in stderr, got %q", out)
	}
}

func TestRunValidateErrorsAndFlags(t *testing.T) {
	t.Parallel()

	t.Run("missing directory", func(t *testing.T) {
		t.Parallel()
		dir := filepath.Join(t.TempDir(), "missing")
		var stdout, stderr bytes.Buffer
		if code := run([]string{cmdValidate, flagMappingsDir, dir}, &stdout, &stderr); code != 1 {
			t.Fatalf("expected exit 1, got %d", code)
		}
		if !strings.Contains(stderr.String(), "validate failed:") {
			t.Fatalf("expected validate failed message, got %q", stderr.String())
		}
	})

	t.Run("validate help flag", func(t *testing.T) {
		t.Parallel()
		var stdout, stderr bytes.Buffer
		if code := run([]string{cmdValidate, "--help"}, &stdout, &stderr); code != 0 {
			t.Fatalf("expected exit 0, got %d", code)
		}
	})

	t.Run("validate unknown flag", func(t *testing.T) {
		t.Parallel()
		var stdout, stderr bytes.Buffer
		if code := run([]string{cmdValidate, "--no-such-flag"}, &stdout, &stderr); code != 1 {
			t.Fatalf("expected exit 1, got %d", code)
		}
	})
}

func TestRunServeFlagsAndErrors(t *testing.T) {
	t.Parallel()

	t.Run("serve help flag", func(t *testing.T) {
		t.Parallel()
		var stdout, stderr bytes.Buffer
		if code := run([]string{cmdServe, "--help"}, &stdout, &stderr); code != 0 {
			t.Fatalf("expected exit 0, got %d", code)
		}
	})

	t.Run("serve unknown flag", func(t *testing.T) {
		t.Parallel()
		var stdout, stderr bytes.Buffer
		if code := run([]string{cmdServe, "--unknown-flag"}, &stdout, &stderr); code != 1 {
			t.Fatalf("expected exit 1, got %d", code)
		}
	})

	t.Run("serve invalid mappings dir", func(t *testing.T) {
		t.Parallel()
		dir := filepath.Join(t.TempDir(), "missing")
		var stdout, stderr bytes.Buffer
		if code := run([]string{cmdServe, flagMappingsDir, dir}, &stdout, &stderr); code != 1 {
			t.Fatalf("expected exit 1, got %d", code)
		}
		if !strings.Contains(stderr.String(), "load mappings failed:") {
			t.Fatalf("expected load mappings failed, got %q", stderr.String())
		}
	})

	t.Run("serve runner returns error", func(t *testing.T) {
		t.Parallel()
		dir := t.TempDir()
		if err := os.WriteFile(filepath.Join(dir, "ok.yaml"), []byte("request:\n  path: /ok\n"), 0o600); err != nil {
			t.Fatalf("write file: %v", err)
		}
		var stdout, stderr bytes.Buffer
		code := runWithContext(
			context.Background(),
			[]string{cmdServe, flagMappingsDir, dir, flagHost, loopbackHost, flagPort, "9090"},
			&stdout,
			&stderr,
			func(_ context.Context, _ *server.Server) error {
				return errMockServeFailure
			},
		)
		if code != 1 {
			t.Fatalf("expected exit 1, got %d", code)
		}
		if !strings.Contains(stderr.String(), "server error:") {
			t.Fatalf("expected server error, got %q", stderr.String())
		}
	})
}

func TestRunServeInjectedRunner(t *testing.T) {
	t.Parallel()

	dir := t.TempDir()
	stubYAML := "request:\n  method: GET\n  path: /ping\nresponse:\n  status: 200\n  body: pong\n"
	if err := os.WriteFile(filepath.Join(dir, "ping.yaml"), []byte(stubYAML), 0o600); err != nil {
		t.Fatalf("write file: %v", err)
	}

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	var stdout, stderr bytes.Buffer
	code := runWithContext(
		ctx,
		[]string{cmdServe, flagMappingsDir, dir, flagHost, loopbackHost, flagPort, "8081"},
		&stdout,
		&stderr,
		func(_ context.Context, srv *server.Server) error {
			rec := httptest.NewRecorder()
			req := httptest.NewRequest(http.MethodGet, "/ping", nil)
			srv.Handler().ServeHTTP(rec, req)
			if rec.Code != http.StatusOK || rec.Body.String() != "pong" {
				t.Fatalf("unexpected stub response: %d %q", rec.Code, rec.Body.String())
			}
			return nil
		},
	)
	if code != 0 {
		t.Fatalf("expected exit 0, got %d (stderr: %s)", code, stderr.String())
	}
	if !strings.Contains(stdout.String(), "serving 1 stub(s) on 127.0.0.1:8081") {
		t.Fatalf("unexpected stdout: %q", stdout.String())
	}
}

func TestRunServeTemplatedStub(t *testing.T) {
	t.Parallel()

	dir := t.TempDir()
	stubYAML := "request:\n  method: GET\n  pathPrefix: /greet\n" +
		"response:\n  status: 200\n  template: true\n  body: \"hello {{pathSegment 1}}\"\n"
	if err := os.WriteFile(filepath.Join(dir, "greet.yaml"), []byte(stubYAML), 0o600); err != nil {
		t.Fatalf("write file: %v", err)
	}

	var stdout, stderr bytes.Buffer
	code := runWithContext(
		context.Background(),
		[]string{cmdServe, flagMappingsDir, dir, flagHost, loopbackHost, flagPort, "8082"},
		&stdout,
		&stderr,
		func(_ context.Context, srv *server.Server) error {
			rec := httptest.NewRecorder()
			req := httptest.NewRequest(http.MethodGet, "/greet/world", nil)
			srv.Handler().ServeHTTP(rec, req)
			if rec.Code != http.StatusOK || rec.Body.String() != "hello world" {
				t.Fatalf("unexpected templated response: %d %q", rec.Code, rec.Body.String())
			}
			return nil
		},
	)
	if code != 0 {
		t.Fatalf("expected exit 0, got %d (stderr: %s)", code, stderr.String())
	}
}

func TestRunServeRealServerCancel(t *testing.T) {
	t.Parallel()

	dir := t.TempDir()
	stubYAML := "request:\n  method: GET\n  path: /ping\nresponse:\n  status: 200\n  body: pong\n"
	if err := os.WriteFile(filepath.Join(dir, "ping.yaml"), []byte(stubYAML), 0o600); err != nil {
		t.Fatalf("write file: %v", err)
	}

	ln, err := (&net.ListenConfig{}).Listen(context.Background(), "tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatalf("listen: %v", err)
	}
	port := ln.Addr().(*net.TCPAddr).Port
	_ = ln.Close()

	ctx, cancel := context.WithTimeout(context.Background(), 100*time.Millisecond)
	defer cancel()

	var stdout, stderr bytes.Buffer
	code := runWithContext(
		ctx,
		[]string{cmdServe, flagMappingsDir, dir, flagHost, loopbackHost, flagPort, strconv.Itoa(port)},
		&stdout,
		&stderr,
		defaultServerRunner,
	)
	if code != 0 {
		t.Fatalf("expected exit 0, got %d (stderr: %s)", code, stderr.String())
	}
}

func TestRunServeWithScenarios(t *testing.T) {
	t.Parallel()

	dir := t.TempDir()
	stubYAML := `
stubs:
  - id: fail-first
    scenario:
      name: retry-flow
      requiredState: Started
      newState: Ready
    request:
      method: GET
      path: /data
    response:
      status: 503
  - id: succeed-next
    scenario:
      name: retry-flow
      requiredState: Ready
    request:
      method: GET
      path: /data
    response:
      status: 200
      body: ok
`
	if err := os.WriteFile(filepath.Join(dir, "retry.yaml"), []byte(stubYAML), 0o600); err != nil {
		t.Fatalf("write file: %v", err)
	}

	var stdout, stderr bytes.Buffer
	code := runWithContext(
		context.Background(),
		[]string{cmdServe, flagMappingsDir, dir},
		&stdout,
		&stderr,
		func(_ context.Context, srv *server.Server) error {
			rec1 := httptest.NewRecorder()
			srv.Handler().ServeHTTP(rec1, httptest.NewRequest(http.MethodGet, "/data", nil))
			if rec1.Code != http.StatusServiceUnavailable {
				t.Fatalf("expected 503 on first call, got %d", rec1.Code)
			}

			rec2 := httptest.NewRecorder()
			srv.Handler().ServeHTTP(rec2, httptest.NewRequest(http.MethodGet, "/data", nil))
			if rec2.Code != http.StatusOK || rec2.Body.String() != "ok" {
				t.Fatalf("expected 200 ok on second call, got %d %q", rec2.Code, rec2.Body.String())
			}
			return nil
		},
	)
	if code != 0 {
		t.Fatalf("expected exit 0, got %d (stderr: %s)", code, stderr.String())
	}
}
