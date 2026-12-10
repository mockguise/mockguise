package storage

import (
	"context"
	"fmt"
	"sync"

	"github.com/mockguise/mockguise/internal/core"
)

var _ core.ScenarioStore = (*MemoryScenarioStore)(nil)

// MemoryScenarioStore is a thread-safe in-memory implementation of core.ScenarioStore.
type MemoryScenarioStore struct {
	mu     sync.RWMutex
	states map[string]string
}

// NewMemoryScenarioStore creates an empty MemoryScenarioStore.
func NewMemoryScenarioStore() *MemoryScenarioStore {
	return &MemoryScenarioStore{
		states: make(map[string]string),
	}
}

// GetState returns the current state for the named scenario, defaulting to core.DefaultScenarioState.
func (s *MemoryScenarioStore) GetState(ctx context.Context, name string) (string, error) {
	if err := checkContext(ctx); err != nil {
		return "", err
	}
	if name == "" {
		return "", fmt.Errorf("%w: scenario name is empty", core.ErrInvalidStub)
	}

	s.mu.RLock()
	defer s.mu.RUnlock()

	if state, ok := s.states[name]; ok {
		return state, nil
	}
	return core.DefaultScenarioState, nil
}

// SetState updates the current state for the named scenario.
func (s *MemoryScenarioStore) SetState(ctx context.Context, name, state string) error {
	if err := checkContext(ctx); err != nil {
		return err
	}
	if name == "" || state == "" {
		return core.ErrInvalidStub
	}

	s.mu.Lock()
	s.states[name] = state
	s.mu.Unlock()
	return nil
}

// Reset clears all scenario states back to their initial default.
func (s *MemoryScenarioStore) Reset(ctx context.Context) error {
	if err := checkContext(ctx); err != nil {
		return err
	}

	s.mu.Lock()
	clear(s.states)
	s.mu.Unlock()
	return nil
}
