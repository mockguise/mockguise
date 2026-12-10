// Package matcher implements HTTP request matching and specificity scoring against stub definitions.
package matcher

import (
	"context"
	"fmt"
	"regexp"
	"slices"
	"strings"
	"sync"

	"github.com/mockguise/mockguise/internal/core"
)

const (
	scoreMethodExact = 10
	scorePathExact   = 30
	scorePathPrefix  = 20
	scorePathRegex   = 10
	scoreHeaderMatch = 2
	scoreQueryMatch  = 2
)

var _ core.RequestMatcher = (*Engine)(nil)

// Engine evaluates incoming requests against candidate stubs and selects the best match.
type Engine struct {
	mu         sync.RWMutex
	regexCache map[string]*regexp.Regexp
	scenarios  core.ScenarioStore
}

// NewEngine creates a new request matching Engine with an initialized regex cache.
func NewEngine() *Engine {
	return &Engine{
		regexCache: make(map[string]*regexp.Regexp),
	}
}

// NewEngineWithScenarios creates a new request matching Engine backed by a ScenarioStore.
func NewEngineWithScenarios(scenarios core.ScenarioStore) *Engine {
	return &Engine{
		regexCache: make(map[string]*regexp.Regexp),
		scenarios:  scenarios,
	}
}

// Match evaluates stubs against req and returns the highest-priority, most-specific match.
func (e *Engine) Match(ctx context.Context, req core.IncomingRequest, stubs []core.Stub) (core.MatchResult, error) {
	if err := ctx.Err(); err != nil {
		return core.MatchResult{}, fmt.Errorf("match aborted: %w", err)
	}

	var (
		hasBest   bool
		bestStub  core.Stub
		bestScore int
	)

	for _, stub := range stubs {
		if err := ctx.Err(); err != nil {
			return core.MatchResult{}, fmt.Errorf("match aborted: %w", err)
		}

		matched, score, err := e.matchStub(ctx, req, stub)
		if err != nil {
			return core.MatchResult{}, err
		}
		if !matched {
			continue
		}

		if isBetterMatch(score, stub, hasBest, bestScore, bestStub) {
			hasBest = true
			bestStub = stub
			bestScore = score
		}
	}

	if !hasBest {
		return core.MatchResult{Matched: false}, nil
	}

	return core.MatchResult{
		Matched: true,
		Stub:    bestStub.Clone(),
		Score:   bestScore,
	}, nil
}

func isBetterMatch(candidateScore int, candidate core.Stub, hasBest bool, bestScore int, best core.Stub) bool {
	if !hasBest {
		return true
	}
	if candidate.Priority != best.Priority {
		return candidate.Priority > best.Priority
	}
	if candidateScore != bestScore {
		return candidateScore > bestScore
	}
	return candidate.LoadOrder < best.LoadOrder
}

func (e *Engine) matchStub(ctx context.Context, req core.IncomingRequest, stub core.Stub) (bool, int, error) {
	ok, err := e.matchScenario(ctx, stub.Scenario)
	if err != nil || !ok {
		return false, 0, err
	}

	ok, methodScore := matchMethod(stub.Request.Method, req.Method)
	if !ok {
		return false, 0, nil
	}

	ok, pathScore, err := e.matchPath(stub.Request.Path, req.Path)
	if err != nil || !ok {
		return false, 0, err
	}

	ok, headerScore, err := e.matchHeaders(stub.Request.Headers, req)
	if err != nil || !ok {
		return false, 0, err
	}

	ok, queryScore, err := e.matchQuery(stub.Request.Query, req.Query)
	if err != nil || !ok {
		return false, 0, err
	}

	return true, methodScore + pathScore + headerScore + queryScore, nil
}

func (e *Engine) matchScenario(ctx context.Context, scenario *core.ScenarioConfig) (bool, error) {
	if scenario == nil || scenario.RequiredState == "" {
		return true, nil
	}
	if e.scenarios == nil {
		return scenario.RequiredState == core.DefaultScenarioState, nil
	}

	state, err := e.scenarios.GetState(ctx, scenario.Name)
	if err != nil {
		return false, fmt.Errorf("get scenario state: %w", err)
	}
	return state == scenario.RequiredState, nil
}

func matchMethod(patternMethod, reqMethod string) (bool, int) {
	if patternMethod == "" || patternMethod == "*" {
		return true, 0
	}
	if strings.EqualFold(patternMethod, reqMethod) {
		return true, scoreMethodExact
	}
	return false, 0
}

func (e *Engine) matchPath(m core.StringMatcher, reqPath string) (bool, int, error) {
	if m.Operator == "" && m.Value == "" {
		return true, 0, nil
	}

	switch m.Operator {
	case "", core.MatchExact:
		return reqPath == m.Value, scorePathExact, nil
	case core.MatchPrefix:
		prefix := strings.TrimSuffix(m.Value, "*")
		return strings.HasPrefix(reqPath, prefix), scorePathPrefix, nil
	case core.MatchRegex:
		re, err := e.compileRegex(m.Value)
		if err != nil {
			return false, 0, err
		}
		return re.MatchString(reqPath), scorePathRegex, nil
	case core.MatchContains, core.MatchAbsent:
		return false, 0, fmt.Errorf("unsupported path operator %q: %w", m.Operator, core.ErrInvalidPattern)
	default:
		return false, 0, fmt.Errorf("unknown path operator %q: %w", m.Operator, core.ErrInvalidPattern)
	}
}

func (e *Engine) matchHeaders(patterns map[string]core.StringMatcher, req core.IncomingRequest) (bool, int, error) {
	score := 0
	for name, matcher := range patterns {
		values, present := req.HeaderValues(name)
		ok, err := e.matchValues(matcher, values, present)
		if err != nil || !ok {
			return false, 0, err
		}
		score += scoreHeaderMatch
	}
	return true, score, nil
}

func (e *Engine) matchQuery(patterns map[string]core.StringMatcher, query map[string][]string) (bool, int, error) {
	score := 0
	for name, matcher := range patterns {
		values, present := query[name]
		ok, err := e.matchValues(matcher, values, present)
		if err != nil || !ok {
			return false, 0, err
		}
		score += scoreQueryMatch
	}
	return true, score, nil
}

func (e *Engine) matchValues(m core.StringMatcher, values []string, present bool) (bool, error) {
	switch m.Operator {
	case core.MatchAbsent:
		return !present, nil
	case "", core.MatchExact:
		return present && slices.Contains(values, m.Value), nil
	case core.MatchContains:
		return present && slices.ContainsFunc(values, func(v string) bool {
			return strings.Contains(v, m.Value)
		}), nil
	case core.MatchRegex:
		re, err := e.compileRegex(m.Value)
		if err != nil {
			return false, err
		}
		return present && slices.ContainsFunc(values, re.MatchString), nil
	case core.MatchPrefix:
		return false, fmt.Errorf("unsupported value operator %q: %w", m.Operator, core.ErrInvalidPattern)
	default:
		return false, fmt.Errorf("unknown value operator %q: %w", m.Operator, core.ErrInvalidPattern)
	}
}

func (e *Engine) compileRegex(pattern string) (*regexp.Regexp, error) {
	e.mu.RLock()
	re, ok := e.regexCache[pattern]
	e.mu.RUnlock()
	if ok {
		return re, nil
	}

	compiled, err := regexp.Compile(pattern)
	if err != nil {
		return nil, fmt.Errorf("compile regex %q: %w", pattern, core.ErrInvalidPattern)
	}

	e.mu.Lock()
	if existing, exists := e.regexCache[pattern]; exists {
		e.mu.Unlock()
		return existing, nil
	}
	e.regexCache[pattern] = compiled
	e.mu.Unlock()

	return compiled, nil
}
