package main

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

const (
	cmdValidate     = "validate"
	flagMappingsDir = "--mappings-dir"
)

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
