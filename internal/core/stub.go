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

// Stub represents a mock endpoint mapping and its configured response.
type Stub struct {
	ID        string
	Name      string
	Priority  int
	Source    string
	LoadOrder int
	Request   RequestPattern
	Response  ResponseDefinition
}

// Clone returns a deep copy of the Stub so callers cannot share mutable map state.
func (s Stub) Clone() Stub {
	cloned := s
	cloned.Request.Headers = maps.Clone(s.Request.Headers)
	cloned.Request.Query = maps.Clone(s.Request.Query)
	cloned.Response.Headers = maps.Clone(s.Response.Headers)
	return cloned
}
