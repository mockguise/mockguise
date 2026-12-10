package core_test

import (
	"testing"

	"github.com/mockguise/mockguise/internal/core"
)

func TestStub_Clone(t *testing.T) {
	t.Parallel()

	orig := core.Stub{
		ID:        "stub-1",
		Name:      "Get User",
		Priority:  5,
		Source:    "users.yaml",
		LoadOrder: 2,
		Request: core.RequestPattern{
			Method: "GET",
			Path: core.StringMatcher{
				Operator: core.MatchExact,
				Value:    "/users/1",
			},
			Headers: map[string]core.StringMatcher{
				"Accept": {Operator: core.MatchContains, Value: "json"},
			},
			Query: map[string]core.StringMatcher{
				"expand": {Operator: core.MatchExact, Value: "roles"},
			},
		},
		Response: core.ResponseDefinition{
			Status:  200,
			Headers: map[string]string{"Content-Type": testContentTypeJSON},
			Body:    `{"id":1}`,
		},
	}

	cloned := orig.Clone()
	cloned.Request.Headers["Accept"] = core.StringMatcher{Operator: core.MatchAbsent}
	cloned.Request.Query["extra"] = core.StringMatcher{Operator: core.MatchPrefix, Value: "a"}
	cloned.Response.Headers["Content-Type"] = "text/plain"

	if orig.Request.Headers["Accept"].Operator != core.MatchContains {
		t.Fatalf("original request headers mutated: %+v", orig.Request.Headers)
	}
	if _, exists := orig.Request.Query["extra"]; exists {
		t.Fatalf("original request query mutated: %+v", orig.Request.Query)
	}
	if orig.Response.Headers["Content-Type"] != testContentTypeJSON {
		t.Fatalf("original response headers mutated: %+v", orig.Response.Headers)
	}
}

func TestStub_CloneNilMaps(t *testing.T) {
	t.Parallel()

	orig := core.Stub{ID: "nil-maps"}
	cloned := orig.Clone()

	if cloned.Request.Headers != nil || cloned.Request.Query != nil || cloned.Response.Headers != nil {
		t.Fatalf("expected nil maps to remain nil, got %+v", cloned)
	}
	if cloned.Scenario != nil {
		t.Fatalf("expected nil scenario to remain nil, got %+v", cloned.Scenario)
	}
}

func TestStub_CloneScenario(t *testing.T) {
	t.Parallel()

	orig := core.Stub{
		ID: "scenario-stub",
		Scenario: &core.ScenarioConfig{
			Name:          "user-lifecycle",
			RequiredState: core.DefaultScenarioState,
			NewState:      "Created",
		},
	}

	cloned := orig.Clone()
	if cloned.Scenario == nil {
		t.Fatal("expected cloned scenario to be non-nil")
	}
	cloned.Scenario.RequiredState = "Mutated"
	cloned.Scenario.NewState = "Deleted"

	if orig.Scenario.RequiredState != core.DefaultScenarioState {
		t.Fatalf("original scenario RequiredState mutated: %q", orig.Scenario.RequiredState)
	}
	if orig.Scenario.NewState != "Created" {
		t.Fatalf("original scenario NewState mutated: %q", orig.Scenario.NewState)
	}
}
