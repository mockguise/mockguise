package matcher_test

import (
	"context"
	"errors"
	"sync"
	"testing"

	"github.com/mockguise/mockguise/internal/core"
	"github.com/mockguise/mockguise/internal/matcher"
	"github.com/mockguise/mockguise/internal/storage"
)

const (
	methodGET        = "GET"
	methodPOST       = "POST"
	pathTest         = "/test"
	pathV1Users      = "/v1/users"
	pathAPIV1Prefix  = "/api/v1/*"
	pathAPIV1Users   = "/api/v1/users"
	pathUserOne      = "/users/1"
	scenarioUsers    = "users"
	stubBeforeCreate = "before-create"
	headerXTest      = "X-Test"
	queryTag         = "tag"
	queryPage        = "page"
	valSample        = "val"
)

var errScenarioBoom = errors.New("scenario store down")

type pathTestCase struct {
	name      string
	matcher   core.StringMatcher
	reqPath   string
	wantMatch bool
	wantScore int
}

func runPathCases(t *testing.T, engine *matcher.Engine, cases []pathTestCase) {
	t.Helper()
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			stubs := []core.Stub{{
				ID:      "p1",
				Request: core.RequestPattern{Path: tc.matcher},
			}}
			res, err := engine.Match(context.Background(), core.IncomingRequest{Path: tc.reqPath}, stubs)
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if res.Matched != tc.wantMatch || res.Score != tc.wantScore {
				t.Fatalf("got (matched=%v, score=%d), want (matched=%v, score=%d)",
					res.Matched, res.Score, tc.wantMatch, tc.wantScore)
			}
		})
	}
}

func TestEngine_Match_Methods(t *testing.T) {
	t.Parallel()

	engine := matcher.NewEngine()
	tests := []struct {
		name      string
		pattern   string
		reqMethod string
		wantMatch bool
		wantScore int
	}{
		{name: "exact match", pattern: methodGET, reqMethod: methodGET, wantMatch: true, wantScore: 10},
		{name: "case insensitive", pattern: "post", reqMethod: methodPOST, wantMatch: true, wantScore: 10},
		{name: "empty wildcard", pattern: "", reqMethod: "DELETE", wantMatch: true, wantScore: 0},
		{name: "star wildcard", pattern: "*", reqMethod: "PATCH", wantMatch: true, wantScore: 0},
		{name: "mismatch", pattern: methodGET, reqMethod: methodPOST, wantMatch: false, wantScore: 0},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			stubs := []core.Stub{{
				ID:      "m1",
				Request: core.RequestPattern{Method: tc.pattern},
			}}
			res, err := engine.Match(context.Background(), core.IncomingRequest{Method: tc.reqMethod}, stubs)
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if res.Matched != tc.wantMatch || res.Score != tc.wantScore {
				t.Fatalf("got (matched=%v, score=%d), want (matched=%v, score=%d)",
					res.Matched, res.Score, tc.wantMatch, tc.wantScore)
			}
		})
	}
}

func TestEngine_Match_Paths_ExactAndWildcard(t *testing.T) {
	t.Parallel()

	engine := matcher.NewEngine()
	runPathCases(t, engine, []pathTestCase{
		{
			name:      "wildcard empty",
			matcher:   core.StringMatcher{},
			reqPath:   "/anything/here",
			wantMatch: true,
			wantScore: 0,
		},
		{
			name:      "exact explicit",
			matcher:   core.StringMatcher{Operator: core.MatchExact, Value: pathV1Users},
			reqPath:   pathV1Users,
			wantMatch: true,
			wantScore: 30,
		},
		{
			name:      "exact default operator",
			matcher:   core.StringMatcher{Value: pathV1Users},
			reqPath:   pathV1Users,
			wantMatch: true,
			wantScore: 30,
		},
		{
			name:      "exact mismatch",
			matcher:   core.StringMatcher{Operator: core.MatchExact, Value: pathV1Users},
			reqPath:   "/v1/orders",
			wantMatch: false,
		},
	})
}

func TestEngine_Match_Paths_PrefixAndRegex(t *testing.T) {
	t.Parallel()

	engine := matcher.NewEngine()
	runPathCases(t, engine, []pathTestCase{
		{
			name:      "prefix with star",
			matcher:   core.StringMatcher{Operator: core.MatchPrefix, Value: pathAPIV1Prefix},
			reqPath:   "/api/v1/items/42",
			wantMatch: true,
			wantScore: 20,
		},
		{
			name:      "prefix without star",
			matcher:   core.StringMatcher{Operator: core.MatchPrefix, Value: "/api/v1/"},
			reqPath:   "/api/v1/items",
			wantMatch: true,
			wantScore: 20,
		},
		{
			name:      "prefix mismatch",
			matcher:   core.StringMatcher{Operator: core.MatchPrefix, Value: pathAPIV1Prefix},
			reqPath:   "/api/v2/items",
			wantMatch: false,
		},
		{
			name:      "regex hits",
			matcher:   core.StringMatcher{Operator: core.MatchRegex, Value: `^/users/\d+$`},
			reqPath:   "/users/123",
			wantMatch: true,
			wantScore: 10,
		},
		{
			name:      "regex misses",
			matcher:   core.StringMatcher{Operator: core.MatchRegex, Value: `^/users/\d+$`},
			reqPath:   "/users/abc",
			wantMatch: false,
		},
	})
}

type headerQueryCase struct {
	name      string
	matchers  map[string]core.StringMatcher
	wantMatch bool
	wantScore int
}

func runHeaderCases(t *testing.T, engine *matcher.Engine, req core.IncomingRequest, cases []headerQueryCase) {
	t.Helper()
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			stubs := []core.Stub{{
				ID: "h1",
				Request: core.RequestPattern{
					Method:  methodGET,
					Path:    core.StringMatcher{Operator: core.MatchExact, Value: pathTest},
					Headers: tc.matchers,
				},
			}}
			res, err := engine.Match(context.Background(), req, stubs)
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if res.Matched != tc.wantMatch || res.Score != tc.wantScore {
				t.Fatalf("got (matched=%v, score=%d), want (matched=%v, score=%d)",
					res.Matched, res.Score, tc.wantMatch, tc.wantScore)
			}
		})
	}
}

func TestEngine_Match_Headers(t *testing.T) {
	t.Parallel()

	engine := matcher.NewEngine()
	req := core.IncomingRequest{
		Method: methodGET,
		Path:   pathTest,
		Headers: map[string][]string{
			"X-Custom-Header": {"alpha", "beta-token"},
			"Accept":          {"application/json"},
		},
	}

	runHeaderCases(t, engine, req, []headerQueryCase{
		{
			name:      "case-insensitive exact multi-value",
			matchers:  map[string]core.StringMatcher{"x-custom-header": {Operator: core.MatchExact, Value: "beta-token"}},
			wantMatch: true,
			wantScore: 42,
		},
		{
			name:      "contains",
			matchers:  map[string]core.StringMatcher{"Accept": {Operator: core.MatchContains, Value: "json"}},
			wantMatch: true,
			wantScore: 42,
		},
		{
			name:      "regex",
			matchers:  map[string]core.StringMatcher{"X-Custom-Header": {Operator: core.MatchRegex, Value: `^beta-\w+$`}},
			wantMatch: true,
			wantScore: 42,
		},
		{
			name:      "absent when missing",
			matchers:  map[string]core.StringMatcher{"Authorization": {Operator: core.MatchAbsent}},
			wantMatch: true,
			wantScore: 42,
		},
		{
			name:      "absent fails when present",
			matchers:  map[string]core.StringMatcher{"accept": {Operator: core.MatchAbsent}},
			wantMatch: false,
		},
		{
			name:      "exact fails when missing",
			matchers:  map[string]core.StringMatcher{"X-Missing": {Operator: core.MatchExact, Value: "1"}},
			wantMatch: false,
		},
	})
}

func runQueryCases(t *testing.T, engine *matcher.Engine, req core.IncomingRequest, cases []headerQueryCase) {
	t.Helper()
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			stubs := []core.Stub{{
				ID: "q1",
				Request: core.RequestPattern{
					Method: methodGET,
					Path:   core.StringMatcher{Operator: core.MatchExact, Value: "/search"},
					Query:  tc.matchers,
				},
			}}
			res, err := engine.Match(context.Background(), req, stubs)
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if res.Matched != tc.wantMatch || res.Score != tc.wantScore {
				t.Fatalf("got (matched=%v, score=%d), want (matched=%v, score=%d)",
					res.Matched, res.Score, tc.wantMatch, tc.wantScore)
			}
		})
	}
}

func TestEngine_Match_Query(t *testing.T) {
	t.Parallel()

	engine := matcher.NewEngine()
	req := core.IncomingRequest{
		Method: methodGET,
		Path:   "/search",
		Query: map[string][]string{
			queryTag:  {"go", "backend-v2"},
			queryPage: {"1"},
		},
	}

	runQueryCases(t, engine, req, []headerQueryCase{
		{
			name:      "exact multi-value",
			matchers:  map[string]core.StringMatcher{queryTag: {Operator: core.MatchExact, Value: "go"}},
			wantMatch: true,
			wantScore: 42,
		},
		{
			name:      "case-sensitive key mismatch",
			matchers:  map[string]core.StringMatcher{"Tag": {Operator: core.MatchExact, Value: "go"}},
			wantMatch: false,
		},
		{
			name:      "contains",
			matchers:  map[string]core.StringMatcher{queryTag: {Operator: core.MatchContains, Value: "end-v"}},
			wantMatch: true,
			wantScore: 42,
		},
		{
			name:      "regex",
			matchers:  map[string]core.StringMatcher{queryPage: {Operator: core.MatchRegex, Value: `^\d+$`}},
			wantMatch: true,
			wantScore: 42,
		},
		{
			name:      "absent when missing",
			matchers:  map[string]core.StringMatcher{"debug": {Operator: core.MatchAbsent}},
			wantMatch: true,
			wantScore: 42,
		},
		{
			name:      "absent fails when present",
			matchers:  map[string]core.StringMatcher{queryPage: {Operator: core.MatchAbsent}},
			wantMatch: false,
		},
	})
}

func TestEngine_Match_Priority(t *testing.T) {
	t.Parallel()

	engine := matcher.NewEngine()
	req := core.IncomingRequest{Method: methodGET, Path: pathAPIV1Users}
	stubs := []core.Stub{
		{
			ID:       "specific-low-prio",
			Priority: 1,
			Request: core.RequestPattern{
				Method: methodGET,
				Path:   core.StringMatcher{Operator: core.MatchExact, Value: pathAPIV1Users},
			},
		},
		{
			ID:       "wildcard-high-prio",
			Priority: 10,
			Request: core.RequestPattern{
				Method: "*",
				Path:   core.StringMatcher{Operator: core.MatchPrefix, Value: "/api/*"},
			},
		},
	}

	res, err := engine.Match(context.Background(), req, stubs)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !res.Matched || res.Stub.ID != "wildcard-high-prio" {
		t.Fatalf("got stub %q (matched=%v), want wildcard-high-prio", res.Stub.ID, res.Matched)
	}
}

func TestEngine_Match_Specificity(t *testing.T) {
	t.Parallel()

	engine := matcher.NewEngine()
	req := core.IncomingRequest{
		Method:  methodGET,
		Path:    pathAPIV1Users,
		Headers: map[string][]string{"X-Env": {"prod"}},
		Query:   map[string][]string{"v": {"1"}},
	}

	stubs := []core.Stub{
		{
			ID:        "prefix-only",
			Priority:  5,
			LoadOrder: 0,
			Request: core.RequestPattern{
				Method: methodGET,
				Path:   core.StringMatcher{Operator: core.MatchPrefix, Value: pathAPIV1Prefix},
			},
		},
		{
			ID:        "exact-with-header-query",
			Priority:  5,
			LoadOrder: 1,
			Request: core.RequestPattern{
				Method:  methodGET,
				Path:    core.StringMatcher{Operator: core.MatchExact, Value: pathAPIV1Users},
				Headers: map[string]core.StringMatcher{"X-Env": {Operator: core.MatchExact, Value: "prod"}},
				Query:   map[string]core.StringMatcher{"v": {Operator: core.MatchExact, Value: "1"}},
			},
		},
	}

	res, err := engine.Match(context.Background(), req, stubs)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !res.Matched || res.Stub.ID != "exact-with-header-query" || res.Score != 44 {
		t.Fatalf("got stub=%q score=%d, want exact-with-header-query score=44", res.Stub.ID, res.Score)
	}
}

func TestEngine_Match_LoadOrderTieBreaker(t *testing.T) {
	t.Parallel()

	engine := matcher.NewEngine()
	req := core.IncomingRequest{Method: methodGET, Path: pathAPIV1Users}
	stubs := []core.Stub{
		{
			ID:        "loaded-second",
			Priority:  5,
			LoadOrder: 2,
			Request: core.RequestPattern{
				Method: methodGET,
				Path:   core.StringMatcher{Operator: core.MatchExact, Value: pathAPIV1Users},
			},
		},
		{
			ID:        "loaded-first",
			Priority:  5,
			LoadOrder: 1,
			Request: core.RequestPattern{
				Method: methodGET,
				Path:   core.StringMatcher{Operator: core.MatchExact, Value: pathAPIV1Users},
			},
		},
	}

	res, err := engine.Match(context.Background(), req, stubs)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !res.Matched || res.Stub.ID != "loaded-first" {
		t.Fatalf("got stub %q, want loaded-first", res.Stub.ID)
	}
}

func TestEngine_Match_NoMatchAndContext(t *testing.T) {
	t.Parallel()

	engine := matcher.NewEngine()
	req := core.IncomingRequest{Method: methodGET, Path: pathTest}

	res, err := engine.Match(context.Background(), req, nil)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if res.Matched {
		t.Fatalf("expected Matched=false, got true")
	}

	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	_, err = engine.Match(ctx, req, []core.Stub{{ID: "s1"}})
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("got err %v, want context.Canceled", err)
	}
}

func TestEngine_Match_InvalidPatterns(t *testing.T) {
	t.Parallel()

	engine := matcher.NewEngine()
	req := core.IncomingRequest{
		Method:  methodGET,
		Path:    pathTest,
		Headers: map[string][]string{headerXTest: {valSample}},
		Query:   map[string][]string{"q": {valSample}},
	}

	cases := []core.Stub{
		{
			ID:      "bad-path-regex",
			Request: core.RequestPattern{Path: core.StringMatcher{Operator: core.MatchRegex, Value: "[unclosed"}},
		},
		{
			ID: "bad-header-regex",
			Request: core.RequestPattern{
				Headers: map[string]core.StringMatcher{headerXTest: {Operator: core.MatchRegex, Value: "(unclosed"}},
			},
		},
		{
			ID: "bad-query-regex",
			Request: core.RequestPattern{
				Query: map[string]core.StringMatcher{"q": {Operator: core.MatchRegex, Value: "*bad"}},
			},
		},
		{
			ID:      "unsupported-path-op",
			Request: core.RequestPattern{Path: core.StringMatcher{Operator: core.MatchContains, Value: "test"}},
		},
		{
			ID: "unsupported-value-op",
			Request: core.RequestPattern{
				Query: map[string]core.StringMatcher{"q": {Operator: core.MatchPrefix, Value: valSample}},
			},
		},
		{
			ID:      "unknown-path-op",
			Request: core.RequestPattern{Path: core.StringMatcher{Operator: "bogus", Value: "test"}},
		},
		{
			ID: "unknown-value-op",
			Request: core.RequestPattern{
				Headers: map[string]core.StringMatcher{headerXTest: {Operator: "bogus", Value: valSample}},
			},
		},
	}

	for _, stub := range cases {
		_, err := engine.Match(context.Background(), req, []core.Stub{stub})
		if !errors.Is(err, core.ErrInvalidPattern) {
			t.Fatalf("stub %q: got err %v, want core.ErrInvalidPattern", stub.ID, err)
		}
	}
}

func TestEngine_Match_Concurrent(t *testing.T) {
	t.Parallel()

	engine := matcher.NewEngine()
	stubs := []core.Stub{
		{
			ID: "regex-stub",
			Request: core.RequestPattern{
				Method:  methodGET,
				Path:    core.StringMatcher{Operator: core.MatchRegex, Value: `^/items/[0-9]+$`},
				Headers: map[string]core.StringMatcher{"X-Trace": {Operator: core.MatchRegex, Value: `^trace-[a-z]+$`}},
			},
		},
	}
	req := core.IncomingRequest{
		Method:  methodGET,
		Path:    "/items/42",
		Headers: map[string][]string{"X-Trace": {"trace-abc"}},
	}

	var wg sync.WaitGroup
	for range 32 {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for range 20 {
				res, err := engine.Match(context.Background(), req, stubs)
				if err != nil || !res.Matched || res.Stub.ID != "regex-stub" {
					t.Errorf("concurrent match failed: res=%+v err=%v", res, err)
					return
				}
			}
		}()
	}
	wg.Wait()
}

type failingScenarioStore struct {
	err error
}

func (f failingScenarioStore) GetState(_ context.Context, _ string) (string, error) {
	return "", f.err
}

func (f failingScenarioStore) SetState(_ context.Context, _, _ string) error {
	return f.err
}

func (f failingScenarioStore) Reset(_ context.Context) error {
	return f.err
}

func scenarioTestStubs() []core.Stub {
	return []core.Stub{
		{
			ID:        stubBeforeCreate,
			LoadOrder: 0,
			Scenario:  &core.ScenarioConfig{Name: scenarioUsers, RequiredState: core.DefaultScenarioState},
			Request: core.RequestPattern{
				Method: methodGET,
				Path:   core.StringMatcher{Operator: core.MatchExact, Value: pathUserOne},
			},
		},
		{
			ID:        "after-create",
			LoadOrder: 1,
			Scenario:  &core.ScenarioConfig{Name: scenarioUsers, RequiredState: "Created"},
			Request: core.RequestPattern{
				Method: methodGET,
				Path:   core.StringMatcher{Operator: core.MatchExact, Value: pathUserOne},
			},
		},
		{
			ID:        "any-state",
			LoadOrder: 2,
			Scenario:  &core.ScenarioConfig{Name: scenarioUsers, NewState: "Reset"},
			Request: core.RequestPattern{
				Method: methodPOST,
				Path:   core.StringMatcher{Operator: core.MatchExact, Value: "/users"},
			},
		},
	}
}

func TestEngine_Match_ScenariosNilStore(t *testing.T) {
	t.Parallel()

	engine := matcher.NewEngine()
	req := core.IncomingRequest{Method: methodGET, Path: pathUserOne}
	res, err := engine.Match(context.Background(), req, scenarioTestStubs())
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !res.Matched || res.Stub.ID != stubBeforeCreate {
		t.Fatalf("expected %s, got %+v", stubBeforeCreate, res)
	}
}

func TestEngine_Match_ScenariosTransitions(t *testing.T) {
	t.Parallel()

	ctx := context.Background()
	stubs := scenarioTestStubs()
	store := storage.NewMemoryScenarioStore()
	engine := matcher.NewEngineWithScenarios(store)

	res, err := engine.Match(ctx, core.IncomingRequest{Method: methodGET, Path: pathUserOne}, stubs)
	if err != nil || !res.Matched || res.Stub.ID != stubBeforeCreate {
		t.Fatalf("expected %s initially, got %+v (err=%v)", stubBeforeCreate, res, err)
	}

	if err := store.SetState(ctx, scenarioUsers, "Created"); err != nil {
		t.Fatalf("SetState failed: %v", err)
	}

	res, err = engine.Match(ctx, core.IncomingRequest{Method: methodGET, Path: pathUserOne}, stubs)
	if err != nil || !res.Matched || res.Stub.ID != "after-create" {
		t.Fatalf("expected after-create after transition, got %+v (err=%v)", res, err)
	}

	res, err = engine.Match(ctx, core.IncomingRequest{Method: methodPOST, Path: "/users"}, stubs)
	if err != nil || !res.Matched || res.Stub.ID != "any-state" {
		t.Fatalf("expected any-state to match regardless of state, got %+v (err=%v)", res, err)
	}
}

func TestEngine_Match_ScenariosError(t *testing.T) {
	t.Parallel()

	engine := matcher.NewEngineWithScenarios(failingScenarioStore{err: errScenarioBoom})
	req := core.IncomingRequest{Method: methodGET, Path: pathUserOne}
	_, err := engine.Match(context.Background(), req, scenarioTestStubs())
	if !errors.Is(err, errScenarioBoom) {
		t.Fatalf("expected errScenarioBoom, got %v", err)
	}
}
