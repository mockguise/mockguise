package core

import "context"

// StubReader provides read-only access to stored stubs.
type StubReader interface {
	List(ctx context.Context) ([]Stub, error)
	Get(ctx context.Context, id string) (Stub, error)
}

// StubWriter provides mutating operations on stored stubs.
type StubWriter interface {
	Save(ctx context.Context, stub Stub) error
	SaveBatch(ctx context.Context, stubs []Stub) error
	Delete(ctx context.Context, id string) error
	ReplaceAll(ctx context.Context, stubs []Stub) error
	Clear(ctx context.Context) error
}

// StubStore combines read and write access to stored stubs.
type StubStore interface {
	StubReader
	StubWriter
}

// MatchResult represents the outcome of matching an IncomingRequest against candidate stubs.
type MatchResult struct {
	Matched bool
	Stub    Stub
	Score   int
}

// RequestMatcher evaluates candidate stubs against an incoming request.
type RequestMatcher interface {
	Match(ctx context.Context, req IncomingRequest, stubs []Stub) (MatchResult, error)
}

// ResponseBuilder renders a ResponseDefinition into a concrete RenderedResponse.
type ResponseBuilder interface {
	Build(ctx context.Context, req IncomingRequest, def ResponseDefinition) (RenderedResponse, error)
}

// StubLoader loads and statically validates stub definitions from a directory.
type StubLoader interface {
	Load(ctx context.Context, dir string) ([]Stub, error)
	Validate(ctx context.Context, dir string) ([]ValidationError, error)
}

// ScenarioStore manages named scenario states for stateful request matching and transitions.
type ScenarioStore interface {
	GetState(ctx context.Context, name string) (string, error)
	SetState(ctx context.Context, name, state string) error
	Reset(ctx context.Context) error
}
