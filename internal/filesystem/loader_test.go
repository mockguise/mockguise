package filesystem_test

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"testing"

	"github.com/mockguise/mockguise/internal/core"
	"github.com/mockguise/mockguise/internal/filesystem"
)

func writeTestFile(t *testing.T, dir, relPath, content string) {
	t.Helper()
	full := filepath.Join(dir, filepath.FromSlash(relPath))
	if err := os.MkdirAll(filepath.Dir(full), 0o750); err != nil {
		t.Fatalf("mkdir %s: %v", full, err)
	}
	if err := os.WriteFile(full, []byte(content), 0o600); err != nil {
		t.Fatalf("write %s: %v", full, err)
	}
}

func assertInvalidStubCase(t *testing.T, name, content string) {
	t.Helper()
	dir := t.TempDir()
	writeTestFile(t, dir, "bad.yaml", content)

	loader := filesystem.NewLoader()
	valErrs, err := loader.Validate(context.Background(), dir)
	if err != nil {
		t.Fatalf("%s: Validate returned unexpected error: %v", name, err)
	}
	if len(valErrs) == 0 {
		t.Fatalf("%s: expected validation errors, got none", name)
	}

	_, loadErr := loader.Load(context.Background(), dir)
	if !errors.Is(loadErr, core.ErrInvalidStub) {
		t.Fatalf("%s: expected core.ErrInvalidStub from Load, got: %v", name, loadErr)
	}
}

func TestLoaderEmptyDir(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()
	loader := filesystem.NewLoader()

	stubs, err := loader.Load(context.Background(), dir)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(stubs) != 0 {
		t.Fatalf("expected 0 stubs, got %d", len(stubs))
	}

	valErrs, err := loader.Validate(context.Background(), dir)
	if err != nil {
		t.Fatalf("unexpected validate error: %v", err)
	}
	if len(valErrs) != 0 {
		t.Fatalf("expected 0 validation errors, got %d", len(valErrs))
	}
}

func TestLoaderSingleStubMetadataAndResponse(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()
	writeTestFile(t, dir, "users/get.yaml", `
name: Get user
priority: 10
request:
  method: get
  path: /api/users/1
response:
  headers:
    Content-Type: application/json
  body: '{"id":1}'
`)
	writeTestFile(t, dir, "users/readme.txt", "ignored")

	stubs, err := filesystem.NewLoader().Load(context.Background(), dir)
	if err != nil {
		t.Fatalf("Load failed: %v", err)
	}
	if len(stubs) != 1 {
		t.Fatalf("expected 1 stub, got %d", len(stubs))
	}

	s := stubs[0]
	if s.ID != "users/get.yaml#0" || s.Source != "users/get.yaml" || s.LoadOrder != 0 {
		t.Errorf("unexpected metadata: %+v", s)
	}
	if s.Name != "Get user" || s.Priority != 10 || s.Request.Method != "GET" {
		t.Errorf("unexpected stub fields: %+v", s)
	}
	if s.Request.Path != (core.StringMatcher{Operator: core.MatchExact, Value: "/api/users/1"}) {
		t.Errorf("unexpected path matcher: %+v", s.Request.Path)
	}
	if s.Response.Status != 200 || s.Response.Body != `{"id":1}` {
		t.Errorf("unexpected response: %+v", s.Response)
	}
}

func TestLoaderHeaderAndQueryMatchers(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()
	writeTestFile(t, dir, "matchers.yaml", `
request:
  headers:
    Accept: application/json
    X-Trace:
      contains: trace-
    X-Custom:
      regex: "^foo-[0-9]+$"
    X-Absent:
      absent: true
  query:
    role: admin
`)

	stubs, err := filesystem.NewLoader().Load(context.Background(), dir)
	if err != nil {
		t.Fatalf("Load failed: %v", err)
	}
	h := stubs[0].Request.Headers
	if h["Accept"] != (core.StringMatcher{Operator: core.MatchExact, Value: "application/json"}) {
		t.Errorf("unexpected Accept matcher: %+v", h["Accept"])
	}
	if h["X-Trace"] != (core.StringMatcher{Operator: core.MatchContains, Value: "trace-"}) {
		t.Errorf("unexpected X-Trace matcher: %+v", h["X-Trace"])
	}
	if h["X-Custom"] != (core.StringMatcher{Operator: core.MatchRegex, Value: "^foo-[0-9]+$"}) {
		t.Errorf("unexpected X-Custom matcher: %+v", h["X-Custom"])
	}
	if h["X-Absent"] != (core.StringMatcher{Operator: core.MatchAbsent}) {
		t.Errorf("unexpected X-Absent matcher: %+v", h["X-Absent"])
	}
	if stubs[0].Request.Query["role"] != (core.StringMatcher{Operator: core.MatchExact, Value: "admin"}) {
		t.Errorf("unexpected query matcher: %+v", stubs[0].Request.Query["role"])
	}
}

func TestLoaderMultiDocAndStubsWrapperAndOrder(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()

	writeTestFile(t, dir, "b/second.yml", `
stubs:
  - id: explicit-id
    request:
      pathPrefix: /v1/
    response:
      status: 201
      bodyBase64: aGVsbG8=
  - request:
      pathRegex: "^/v2/[0-9]+$"
    response:
      status: 204
`)
	writeTestFile(t, dir, "a/first.yaml", `
---
# leading empty doc
---
request: {}
response: {}
---
id: doc-two
request:
  method: POST
  headers:
    X-Env:
      exact: prod
response:
  status: 202
`)

	stubs, err := filesystem.NewLoader().Load(context.Background(), dir)
	if err != nil {
		t.Fatalf("Load failed: %v", err)
	}
	if len(stubs) != 4 {
		t.Fatalf("expected 4 stubs, got %d", len(stubs))
	}

	expectedIDs := []string{"a/first.yaml#0", "doc-two", "explicit-id", "b/second.yml#1"}
	for i, wantID := range expectedIDs {
		if stubs[i].ID != wantID || stubs[i].LoadOrder != i {
			t.Errorf("stub[%d] = (%q, %d), want (%q, %d)", i, stubs[i].ID, stubs[i].LoadOrder, wantID, i)
		}
	}
}

func TestLoaderNilRequestAndResponse(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()
	writeTestFile(t, dir, "minimal.yaml", `id: minimal`)

	stubs, err := filesystem.NewLoader().Load(context.Background(), dir)
	if err != nil {
		t.Fatalf("Load failed: %v", err)
	}
	if len(stubs) != 1 || stubs[0].Request.Method != "*" || stubs[0].Response.Status != 200 {
		t.Errorf("unexpected defaults: %+v", stubs)
	}
}

func TestLoaderYAMLParseValidationErrors(t *testing.T) {
	t.Parallel()
	cases := []struct {
		name    string
		content string
	}{
		{name: "unknown top-level field", content: "unknownField: 123\n"},
		{name: "invalid yaml syntax", content: "request: [\n"},
		{name: "combine stubs and top-level fields", content: "id: conflict\nstubs:\n  - id: child\n"},
		{name: "unknown matcher field", content: "request:\n  query:\n    q:\n      prefix: foo\n"},
		{name: "invalid matcher type", content: "request:\n  query:\n    q:\n      - a\n      - b\n"},
		{name: "invalid absent type", content: "request:\n  headers:\n    X-Test:\n      absent: \"not-a-bool\"\n"},
		{name: "invalid exact type", content: "request:\n  headers:\n    X-Test:\n      exact: [1, 2]\n"},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			assertInvalidStubCase(t, tc.name, tc.content)
		})
	}
}

func TestLoaderRequestValidationErrors(t *testing.T) {
	t.Parallel()
	cases := []struct {
		name    string
		content string
	}{
		{name: "mutually exclusive path fields", content: "request:\n  path: /a\n  pathPrefix: /b\n"},
		{name: "invalid pathRegex", content: "request:\n  pathRegex: \"[unclosed\"\n"},
		{name: "empty header matcher object", content: "request:\n  headers:\n    X-Test: {}\n"},
		{
			name:    "mutually exclusive header matcher fields",
			content: "request:\n  headers:\n    X-Test:\n      exact: a\n      contains: b\n",
		},
		{name: "invalid header regex", content: "request:\n  headers:\n    X-Test:\n      regex: \"[bad\"\n"},
		{name: "absent false", content: "request:\n  headers:\n    X-Test:\n      absent: false\n"},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			assertInvalidStubCase(t, tc.name, tc.content)
		})
	}
}

func TestLoaderResponseValidationErrors(t *testing.T) {
	t.Parallel()
	cases := []struct {
		name    string
		content string
	}{
		{name: "status too low", content: "response:\n  status: 99\n"},
		{name: "status too high", content: "response:\n  status: 600\n"},
		{
			name:    "body and bodyBase64 mutually exclusive",
			content: "response:\n  body: hello\n  bodyBase64: aGVsbG8=\n",
		},
		{name: "invalid bodyBase64", content: "response:\n  bodyBase64: \"!!!not-base64!!!\"\n"},
		{name: "template with bodyBase64", content: "response:\n  template: true\n  bodyBase64: aGVsbG8=\n"},
		{name: "invalid template body", content: "response:\n  template: true\n  body: \"{{if .Request.Method}}\"\n"},
		{
			name:    "invalid template header",
			content: "response:\n  template: true\n  headers:\n    Location: \"/users/{{.Missing\"\n",
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			assertInvalidStubCase(t, tc.name, tc.content)
		})
	}
}

func TestLoaderValidateCollectsAllErrorsAcrossFiles(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()
	writeTestFile(t, dir, "one.yaml", "response:\n  status: 999\n")
	writeTestFile(t, dir, "two.yaml", "request:\n  pathRegex: '['\n")

	valErrs, err := filesystem.NewLoader().Validate(context.Background(), dir)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(valErrs) != 2 {
		t.Fatalf("expected 2 validation errors, got %d: %+v", len(valErrs), valErrs)
	}
}

func TestLoaderMissingDirectoryAndCanceledContext(t *testing.T) {
	t.Parallel()
	loader := filesystem.NewLoader()

	missingDir := filepath.Join(t.TempDir(), "does-not-exist")
	if _, err := loader.Load(context.Background(), missingDir); err == nil {
		t.Fatal("expected error for missing dir in Load")
	}
	if _, err := loader.Validate(context.Background(), missingDir); err == nil {
		t.Fatal("expected error for missing dir in Validate")
	}

	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if _, err := loader.Load(ctx, t.TempDir()); !errors.Is(err, context.Canceled) {
		t.Fatalf("expected context.Canceled from Load, got %v", err)
	}
	if _, err := loader.Validate(ctx, t.TempDir()); !errors.Is(err, context.Canceled) {
		t.Fatalf("expected context.Canceled from Validate, got %v", err)
	}
}

func TestLoaderTemplateValidationWithLineNumbers(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()
	writeTestFile(t, dir, "ok.yaml", `
request:
  path: /users
response:
  template: true
  headers:
    Location: "/users/{{uuid}}"
  body: |
    {"id":"{{uuid}}"}
`)
	writeTestFile(t, dir, "bad.yaml",
		"response:\n  template: true\n  headers:\n    Location: \"{{.Broken\"\n  body: \"{{unknownFunc}}\"\n")

	stubs, err := filesystem.NewLoader().Load(context.Background(), dir)
	if err == nil {
		t.Fatalf("expected Load to fail on bad.yaml, got %d stubs", len(stubs))
	}

	valErrs, err := filesystem.NewLoader().Validate(context.Background(), dir)
	if err != nil {
		t.Fatalf("Validate failed: %v", err)
	}
	if len(valErrs) != 2 {
		t.Fatalf("expected 2 validation errors, got %d: %+v", len(valErrs), valErrs)
	}
	for _, ve := range valErrs {
		if ve.File != "bad.yaml" || ve.Line == 0 {
			t.Errorf("expected bad.yaml with non-zero line, got %+v", ve)
		}
	}
}

func TestLoaderScenarios(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()
	writeTestFile(t, dir, "flow.yaml", `
stubs:
  - id: get-before-create
    scenario:
      name: user-lifecycle
      requiredState: Started
    request:
      method: GET
      path: /users/1
    response:
      status: 404
  - id: create-user
    scenario:
      name: user-lifecycle
      newState: Created
    request:
      method: POST
      path: /users
    response:
      status: 201
`)

	stubs, err := filesystem.NewLoader().Load(context.Background(), dir)
	if err != nil {
		t.Fatalf("unexpected load error: %v", err)
	}
	if len(stubs) != 2 {
		t.Fatalf("expected 2 stubs, got %d", len(stubs))
	}
	if stubs[0].Scenario == nil || stubs[0].Scenario.Name != "user-lifecycle" ||
		stubs[0].Scenario.RequiredState != "Started" || stubs[0].Scenario.NewState != "" {
		t.Fatalf("unexpected first scenario: %+v", stubs[0].Scenario)
	}
	if stubs[1].Scenario == nil || stubs[1].Scenario.Name != "user-lifecycle" ||
		stubs[1].Scenario.RequiredState != "" || stubs[1].Scenario.NewState != "Created" {
		t.Fatalf("unexpected second scenario: %+v", stubs[1].Scenario)
	}
}

func TestLoaderInvalidScenarios(t *testing.T) {
	t.Parallel()

	assertInvalidStubCase(t, "missing scenario name", `
scenario:
  requiredState: Started
request:
  path: /users
`)
	assertInvalidStubCase(t, "blank scenario name", `
scenario:
  name: "   "
  newState: Created
request:
  path: /users
`)
	assertInvalidStubCase(t, "missing requiredState and newState", `
scenario:
  name: user-lifecycle
request:
  path: /users
`)
	assertInvalidStubCase(t, "combine stubs with top-level scenario", `
scenario:
  name: user-lifecycle
  newState: Created
stubs:
  - request:
      path: /users
`)
}
