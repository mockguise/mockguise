package core

import "maps"

// MatchOperator defines how a string field in an incoming request is matched.
type MatchOperator string

const (
	// MatchExact requires the target value to equal the expected value.
	MatchExact MatchOperator = "exact"

	// MatchPrefix requires the target value to start with the expected value.
	MatchPrefix MatchOperator = "prefix"

	// MatchRegex requires the target value to match the expected regular expression.
	MatchRegex MatchOperator = "regex"

	// MatchContains requires the target value to contain the expected substring.
	MatchContains MatchOperator = "contains"

	// MatchAbsent requires the target header or query parameter to be absent.
	MatchAbsent MatchOperator = "absent"
)

// StringMatcher pairs a MatchOperator with its expected pattern value.
type StringMatcher struct {
	Operator MatchOperator
	Value    string
}

// RequestPattern defines the matching criteria for an incoming request.
type RequestPattern struct {
	Method  string
	Path    StringMatcher
	Headers map[string]StringMatcher
	Query   map[string]StringMatcher
}

// DefaultScenarioState is the initial state of any scenario before any transition occurs.
const DefaultScenarioState = "Started"

// ScenarioConfig defines WireMock-style stateful scenario preconditions and transitions for a stub.
type ScenarioConfig struct {
	Name          string
	RequiredState string
	NewState      string
}

// Stub represents a mock endpoint mapping and its configured response.
type Stub struct {
	ID        string
	Name      string
	Priority  int
	Source    string
	LoadOrder int
	Scenario  *ScenarioConfig
	Request   RequestPattern
	Response  ResponseDefinition
}

// Clone returns a deep copy of the Stub so callers cannot share mutable map state.
func (s Stub) Clone() Stub {
	cloned := s
	if s.Scenario != nil {
		sc := *s.Scenario
		cloned.Scenario = &sc
	}
	cloned.Request.Headers = maps.Clone(s.Request.Headers)
	cloned.Request.Query = maps.Clone(s.Request.Query)
	cloned.Response.Headers = maps.Clone(s.Response.Headers)
	return cloned
}
