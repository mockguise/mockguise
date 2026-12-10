// Package storage provides thread-safe in-memory persistence adapters for stubs.
package storage

import (
	"cmp"
	"context"
	"fmt"
	"slices"
	"sync"

	"github.com/mockguise/mockguise/internal/core"
)

var _ core.StubStore = (*MemoryStubStore)(nil)

// MemoryStubStore is a thread-safe in-memory implementation of core.StubStore.
type MemoryStubStore struct {
	mu    sync.RWMutex
	stubs map[string]core.Stub
}

// NewMemoryStubStore creates an empty MemoryStubStore.
func NewMemoryStubStore() *MemoryStubStore {
	return &MemoryStubStore{
		stubs: make(map[string]core.Stub),
	}
}

// List returns all stored stubs sorted by LoadOrder ascending, then ID ascending.
func (s *MemoryStubStore) List(ctx context.Context) ([]core.Stub, error) {
	if err := checkContext(ctx); err != nil {
		return nil, err
	}

	s.mu.RLock()
	defer s.mu.RUnlock()

	out := make([]core.Stub, 0, len(s.stubs))
	for _, stub := range s.stubs {
		out = append(out, stub.Clone())
	}
	slices.SortFunc(out, compareStubs)
	return out, nil
}

// Get returns a defensive copy of the stub with the given ID, or core.ErrStubNotFound.
func (s *MemoryStubStore) Get(ctx context.Context, id string) (core.Stub, error) {
	if err := checkContext(ctx); err != nil {
		return core.Stub{}, err
	}

	s.mu.RLock()
	defer s.mu.RUnlock()

	stub, ok := s.stubs[id]
	if !ok {
		return core.Stub{}, core.ErrStubNotFound
	}
	return stub.Clone(), nil
}

// Save stores a new stub, returning core.ErrInvalidStub if ID is empty or core.ErrDuplicateStubID if it exists.
func (s *MemoryStubStore) Save(ctx context.Context, stub core.Stub) error {
	if err := checkContext(ctx); err != nil {
		return err
	}
	if stub.ID == "" {
		return core.ErrInvalidStub
	}

	s.mu.Lock()
	defer s.mu.Unlock()

	if _, exists := s.stubs[stub.ID]; exists {
		return core.ErrDuplicateStubID
	}
	s.stubs[stub.ID] = stub.Clone()
	return nil
}

// SaveBatch atomically validates and stores all provided stubs.
func (s *MemoryStubStore) SaveBatch(ctx context.Context, stubs []core.Stub) error {
	if err := checkContext(ctx); err != nil {
		return err
	}

	s.mu.Lock()
	defer s.mu.Unlock()

	if err := validateBatch(stubs, s.stubs); err != nil {
		return err
	}
	for _, stub := range stubs {
		s.stubs[stub.ID] = stub.Clone()
	}
	return nil
}

// Delete removes the stub with the given ID, or returns core.ErrStubNotFound if missing.
func (s *MemoryStubStore) Delete(ctx context.Context, id string) error {
	if err := checkContext(ctx); err != nil {
		return err
	}

	s.mu.Lock()
	defer s.mu.Unlock()

	if _, ok := s.stubs[id]; !ok {
		return core.ErrStubNotFound
	}
	delete(s.stubs, id)
	return nil
}

// ReplaceAll atomically replaces all stored stubs with the provided slice after validating them.
func (s *MemoryStubStore) ReplaceAll(ctx context.Context, stubs []core.Stub) error {
	if err := checkContext(ctx); err != nil {
		return err
	}

	next := make(map[string]core.Stub, len(stubs))
	for _, stub := range stubs {
		if stub.ID == "" {
			return core.ErrInvalidStub
		}
		if _, dup := next[stub.ID]; dup {
			return core.ErrDuplicateStubID
		}
		next[stub.ID] = stub.Clone()
	}

	s.mu.Lock()
	s.stubs = next
	s.mu.Unlock()
	return nil
}

// Clear removes all stubs from the store.
func (s *MemoryStubStore) Clear(ctx context.Context) error {
	if err := checkContext(ctx); err != nil {
		return err
	}

	s.mu.Lock()
	clear(s.stubs)
	s.mu.Unlock()
	return nil
}

func checkContext(ctx context.Context) error {
	if err := ctx.Err(); err != nil {
		return fmt.Errorf("storage context: %w", err)
	}
	return nil
}

func validateBatch(stubs []core.Stub, existing map[string]core.Stub) error {
	seen := make(map[string]struct{}, len(stubs))
	for _, stub := range stubs {
		if stub.ID == "" {
			return core.ErrInvalidStub
		}
		if _, dup := seen[stub.ID]; dup {
			return core.ErrDuplicateStubID
		}
		if _, exists := existing[stub.ID]; exists {
			return core.ErrDuplicateStubID
		}
		seen[stub.ID] = struct{}{}
	}
	return nil
}

func compareStubs(a, b core.Stub) int {
	if c := cmp.Compare(a.LoadOrder, b.LoadOrder); c != 0 {
		return c
	}
	return cmp.Compare(a.ID, b.ID)
}
