package response_test

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"regexp"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/mockguise/mockguise/internal/core"
	"github.com/mockguise/mockguise/internal/response"
)

func TestTemplateBuilderDelegationAndBasics(t *testing.T) {
	t.Parallel()

	t.Run("delegates non-templated response to static builder", func(t *testing.T) {
		t.Parallel()
		builder := response.NewTemplateBuilder(nil)
		req := core.IncomingRequest{Method: http.MethodGet, Path: "/static"}
		res, err := builder.Build(context.Background(), req, core.ResponseDefinition{
			Body: "{{.Request.Method}}",
		})
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if string(res.Body) != "{{.Request.Method}}" {
			t.Fatalf("expected literal body, got %q", string(res.Body))
		}
	})

	t.Run("delegates static error", func(t *testing.T) {
		t.Parallel()
		builder := response.NewTemplateBuilder(response.NewStaticBuilder())
		_, err := builder.Build(context.Background(), core.IncomingRequest{}, core.ResponseDefinition{
			BodyBase64: "!!!",
		})
		if !errors.Is(err, core.ErrInvalidStub) {
			t.Fatalf("expected ErrInvalidStub, got %v", err)
		}
	})

	t.Run("defaults status to 200 and preserves explicit status", func(t *testing.T) {
		t.Parallel()
		builder := response.NewTemplateBuilder(nil)
		req := core.IncomingRequest{Method: http.MethodPost, Path: "/users"}

		res, err := builder.Build(context.Background(), req, core.ResponseDefinition{
			Template: true,
			Body:     "ok",
		})
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if res.Status != http.StatusOK {
			t.Fatalf("expected 200, got %d", res.Status)
		}

		res2, err := builder.Build(context.Background(), req, core.ResponseDefinition{
			Status:   http.StatusCreated,
			Template: true,
			Body:     "created",
		})
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if res2.Status != http.StatusCreated {
			t.Fatalf("expected 201, got %d", res2.Status)
		}
	})
}

func TestTemplateBuilderErrorCases(t *testing.T) {
	t.Parallel()
	builder := response.NewTemplateBuilder(nil)
	req := core.IncomingRequest{Method: http.MethodGet, Path: "/err"}

	cases := []struct {
		name string
		def  core.ResponseDefinition
		want string
	}{
		{
			name: "rejects bodyBase64 with template",
			def:  core.ResponseDefinition{Template: true, BodyBase64: "aGVsbG8="},
		},
		{
			name: "rejects invalid body template syntax",
			def:  core.ResponseDefinition{Template: true, Body: "{{if .Request.Method}}"},
		},
		{
			name: "rejects invalid header template syntax deterministically",
			def: core.ResponseDefinition{
				Template: true,
				Headers:  map[string]string{"Z-Bad": "{{.Broken", "A-Bad": "{{.AlsoBroken"},
			},
			want: "header.A-Bad",
		},
		{
			name: "rejects execution error from helper",
			def:  core.ResponseDefinition{Template: true, Body: `{{randomInt 10 5}}`},
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			_, err := builder.Build(context.Background(), req, tc.def)
			if !errors.Is(err, core.ErrInvalidStub) {
				t.Fatalf("expected ErrInvalidStub, got %v", err)
			}
			if tc.want != "" && !strings.Contains(err.Error(), tc.want) {
				t.Fatalf("expected %q in error, got %v", tc.want, err)
			}
		})
	}
}

func TestTemplateBuilderCancelledContext(t *testing.T) {
	t.Parallel()
	builder := response.NewTemplateBuilder(nil)
	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	_, err := builder.Build(ctx, core.IncomingRequest{}, core.ResponseDefinition{Template: true})
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("expected context.Canceled, got %v", err)
	}
}

func TestTemplateRequestHelpersAndHeaders(t *testing.T) {
	t.Parallel()
	builder := response.NewTemplateBuilder(nil)
	req := core.IncomingRequest{
		Method:  http.MethodPost,
		Path:    "/v1/users/42",
		Headers: map[string][]string{"X-Request-Id": {"req-123"}, "X-Empty": {}},
		Query:   map[string][]string{"tag": {"go", "mock"}, "page": {"3"}, "badPage": {"abc"}},
		Body:    []byte(`{"user":{"name":"Ada","roles":["admin","dev"],"meta":null}}`),
	}

	def := core.ResponseDefinition{
		Status:   http.StatusCreated,
		Template: true,
		Headers:  map[string]string{"Location": "/v1/users/{{pathSegment 2}}"},
		Body: `{{.Request.Method}}|{{.Request.Path}}|{{len .Request.PathSegments}}|` +
			`{{pathSegment 0}}|{{pathSegment -1}}|{{pathSegment 99}}|` +
			`{{query "tag"}}|{{query "missing"}}|{{len (queryAll "tag")}}|` +
			`{{queryInt "page" 1}}|{{queryInt "badPage" 7}}|{{queryInt "none" 9}}|` +
			`{{header "x-request-id"}}|{{header "x-empty"}}|{{header "x-missing"}}`,
	}

	res, err := builder.Build(context.Background(), req, def)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if res.Headers["Location"] != "/v1/users/42" {
		t.Fatalf("unexpected Location header: %q", res.Headers["Location"])
	}
	want := "POST|/v1/users/42|3|v1|||go||2|3|7|9|req-123||"
	if string(res.Body) != want {
		t.Fatalf("got %q, want %q", string(res.Body), want)
	}
}

func TestTemplateJSONPathHelper(t *testing.T) {
	t.Parallel()
	builder := response.NewTemplateBuilder(nil)
	req := core.IncomingRequest{
		Body: []byte(`{"user":{"name":"Ada","roles":["admin","dev"],"meta":null}}`),
	}

	res, err := builder.Build(context.Background(), req, core.ResponseDefinition{
		Template: true,
		Body: `{{jsonPath .Request.Body "$.user.name"}}|` +
			`{{jsonPath .Request.Body "user.roles.1"}}|` +
			`{{jsonPath .Request.Body "$.user.meta"}}|` +
			`{{jsonPath .Request.Body "$.user.nope"}}|` +
			`{{jsonPath .Request.Body "$.user.roles.9"}}|` +
			`{{jsonPath .Request.Body "$.user.name.sub"}}|` +
			`{{len (jsonPath "[1,2]" "$")}}|` +
			`{{jsonPath "{bad" "$.a"}}|` +
			`{{jsonPath "" "$.a"}}`,
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if string(res.Body) != "Ada|dev|||||2||" {
		t.Fatalf("unexpected jsonPath output: %q", string(res.Body))
	}
}

func TestTemplatePathSegmentsRootAndEmpty(t *testing.T) {
	t.Parallel()
	builder := response.NewTemplateBuilder(nil)

	for _, p := range []string{"", "/"} {
		res, err := builder.Build(context.Background(), core.IncomingRequest{Path: p}, core.ResponseDefinition{
			Template: true,
			Body:     "{{len .Request.PathSegments}}",
		})
		if err != nil {
			t.Fatalf("path %q error: %v", p, err)
		}
		if string(res.Body) != "0" {
			t.Fatalf("path %q expected 0 segments, got %s", p, string(res.Body))
		}
	}
}

func TestTemplateGenerators(t *testing.T) {
	t.Parallel()
	builder := response.NewTemplateBuilder(nil)

	res, err := builder.Build(context.Background(), core.IncomingRequest{}, core.ResponseDefinition{
		Template: true,
		Body: `{{uuid}}|{{now}}|{{now "unix"}}|{{now "unixMilli"}}|` +
			`{{now "2006-01-02"}}|{{randomInt 5 5}}|{{randomInt 1 10}}`,
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	parts := strings.Split(string(res.Body), "|")
	if len(parts) != 7 {
		t.Fatalf("expected 7 parts, got %d", len(parts))
	}
	uuidRe := regexp.MustCompile(`^[0-9a-f]{8}-[0-9a-f]{4}-4[0-9a-f]{3}-[89ab][0-9a-f]{3}-[0-9a-f]{12}$`)
	if !uuidRe.MatchString(parts[0]) {
		t.Errorf("invalid uuid v4: %q", parts[0])
	}
	if _, err := time.Parse(time.RFC3339, parts[1]); err != nil {
		t.Errorf("invalid RFC3339 now: %q (%v)", parts[1], err)
	}
	if _, err := strconv.ParseInt(parts[2], 10, 64); err != nil {
		t.Errorf("invalid unix now: %q", parts[2])
	}
	if _, err := strconv.ParseInt(parts[3], 10, 64); err != nil {
		t.Errorf("invalid unixMilli now: %q", parts[3])
	}
	if _, err := time.Parse("2006-01-02", parts[4]); err != nil {
		t.Errorf("invalid custom date layout: %q", parts[4])
	}
	if parts[5] != "5" {
		t.Errorf("expected randomInt(5,5)=5, got %q", parts[5])
	}
	v, err := strconv.Atoi(parts[6])
	if err != nil || v < 1 || v > 10 {
		t.Errorf("randomInt(1,10) out of range: %q", parts[6])
	}
}

func TestTemplateMathStringsAndDefault(t *testing.T) {
	t.Parallel()
	builder := response.NewTemplateBuilder(nil)
	req := core.IncomingRequest{Query: map[string][]string{"name": {"Alice"}}}

	res, err := builder.Build(context.Background(), req, core.ResponseDefinition{
		Template: true,
		Body: `{{add 1 2 3}}|{{add}}|{{sub 10 4}}|{{mul 2 3 4}}|{{mul}}|` +
			`{{query "missing" | default "fallback"}}|{{query "name" | default "fallback"}}|` +
			`{{0 | default 42}}|{{lower "HeLLo"}}|{{upper "HeLLo"}}`,
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	want := "6|0|6|24|0|fallback|Alice|42|hello|HELLO"
	if string(res.Body) != want {
		t.Fatalf("got %q, want %q", string(res.Body), want)
	}
}

func TestTemplatePagination(t *testing.T) {
	t.Parallel()
	builder := response.NewTemplateBuilder(nil)
	req := core.IncomingRequest{
		Query: map[string][]string{"page": {"2"}, "pageSize": {"3"}},
	}
	tpl := `{{- $page := queryInt "page" 1 -}}` +
		`{{- $size := queryInt "pageSize" 10 -}}` +
		`{{- $start := add (mul (sub $page 1) $size) 1 -}}` +
		`{{- $end := mul $page $size -}}` +
		`{"page":{{$page}},"items":[{{range $i, $id := seq $start $end}}{{if $i}},{{end}}{"id":{{$id}}}{{end}}]}`

	res, err := builder.Build(context.Background(), req, core.ResponseDefinition{Template: true, Body: tpl})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	var parsed struct {
		Page  int `json:"page"`
		Items []struct {
			ID int `json:"id"`
		} `json:"items"`
	}
	if err := json.Unmarshal(res.Body, &parsed); err != nil {
		t.Fatalf("invalid JSON: %v (%s)", err, string(res.Body))
	}
	if parsed.Page != 2 || len(parsed.Items) != 3 || parsed.Items[0].ID != 4 || parsed.Items[2].ID != 6 {
		t.Fatalf("unexpected pagination output: %+v", parsed)
	}
}

func TestTemplateSeq(t *testing.T) {
	t.Parallel()
	builder := response.NewTemplateBuilder(nil)

	res, err := builder.Build(context.Background(), core.IncomingRequest{}, core.ResponseDefinition{
		Template: true,
		Body:     `{{range seq 3}}{{.}}{{end}}|{{len (seq 0)}}`,
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if string(res.Body) != "012|0" {
		t.Fatalf("expected 012|0, got %q", string(res.Body))
	}

	badCases := []string{`{{seq}}`, `{{seq -1}}`, `{{seq 5 2}}`, `{{seq 10001}}`, `{{seq 1 10001}}`, `{{seq 1 2 3}}`}
	for _, body := range badCases {
		_, err := builder.Build(context.Background(), core.IncomingRequest{}, core.ResponseDefinition{
			Template: true,
			Body:     body,
		})
		if err == nil {
			t.Errorf("expected error for %s", body)
		}
	}
}

func TestValidateTemplate(t *testing.T) {
	t.Parallel()

	if err := response.ValidateTemplate(`hello {{uuid}} {{query "x" | default "y"}}`); err != nil {
		t.Fatalf("expected valid template, got %v", err)
	}
	if err := response.ValidateTemplate(`{{unknownHelper}}`); err == nil {
		t.Fatal("expected error for unknown helper")
	}
	if err := response.ValidateTemplate(`{{if .Request.Method}}`); err == nil {
		t.Fatal("expected error for unclosed block")
	}
}
