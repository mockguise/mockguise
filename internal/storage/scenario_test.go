package storage_test

import (
	"context"
	"errors"
	"fmt"
	"sync"
	"testing"

	"github.com/mockguise/mockguise/internal/core"
	"github.com/mockguise/mockguise/internal/storage"
)

func TestMemoryScenarioStore_Lifecycle(t *testing.T) {
	t.Parallel()

	ctx := context.Background()
	store := storage.NewMemoryScenarioStore()

	state, err := store.GetState(ctx, "user-lifecycle")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if state != core.DefaultScenarioState {
		t.Fatalf("expected %q, got %q", core.DefaultScenarioState, state)
	}

	if err := store.SetState(ctx, "user-lifecycle", "Created"); err != nil {
		t.Fatalf("set state failed: %v", err)
	}

	state, err = store.GetState(ctx, "user-lifecycle")
	if err != nil {
		t.Fatalf("get state failed: %v", err)
	}
	if state != "Created" {
		t.Fatalf("expected %q, got %q", "Created", state)
	}

	if err := store.Reset(ctx); err != nil {
		t.Fatalf("reset failed: %v", err)
	}

	state, err = store.GetState(ctx, "user-lifecycle")
	if err != nil {
		t.Fatalf("get state after reset failed: %v", err)
	}
	if state != core.DefaultScenarioState {
		t.Fatalf("expected %q after reset, got %q", core.DefaultScenarioState, state)
	}
}

func TestMemoryScenarioStore_ValidationAndContext(t *testing.T) {
	t.Parallel()

	ctx := context.Background()
	store := storage.NewMemoryScenarioStore()

	if _, err := store.GetState(ctx, ""); !errors.Is(err, core.ErrInvalidStub) {
		t.Fatalf("expected ErrInvalidStub for empty get name, got %v", err)
	}
	if err := store.SetState(ctx, "", "Created"); !errors.Is(err, core.ErrInvalidStub) {
		t.Fatalf("expected ErrInvalidStub for empty set name, got %v", err)
	}
	if err := store.SetState(ctx, "flow", ""); !errors.Is(err, core.ErrInvalidStub) {
		t.Fatalf("expected ErrInvalidStub for empty state, got %v", err)
	}

	canceledCtx, cancel := context.WithCancel(ctx)
	cancel()

	if _, err := store.GetState(canceledCtx, "flow"); !errors.Is(err, context.Canceled) {
		t.Fatalf("expected context.Canceled from GetState, got %v", err)
	}
	if err := store.SetState(canceledCtx, "flow", "Next"); !errors.Is(err, context.Canceled) {
		t.Fatalf("expected context.Canceled from SetState, got %v", err)
	}
	if err := store.Reset(canceledCtx); !errors.Is(err, context.Canceled) {
		t.Fatalf("expected context.Canceled from Reset, got %v", err)
	}
}

func TestMemoryScenarioStore_Concurrent(t *testing.T) {
	t.Parallel()

	ctx := context.Background()
	store := storage.NewMemoryScenarioStore()

	const workers = 16
	const iterations = 50

	var wg sync.WaitGroup
	wg.Add(workers)
	for w := range workers {
		go func(id int) {
			defer wg.Done()
			runScenarioWorker(ctx, t, store, id, iterations)
		}(w)
	}
	wg.Wait()
}

func runScenarioWorker(
	ctx context.Context,
	t *testing.T,
	store *storage.MemoryScenarioStore,
	id, iterations int,
) {
	t.Helper()
	name := fmt.Sprintf("scenario-%d", id%4)
	for i := range iterations {
		if err := store.SetState(ctx, name, fmt.Sprintf("state-%d", i)); err != nil {
			t.Errorf("SetState failed: %v", err)
			return
		}
		if _, err := store.GetState(ctx, name); err != nil {
			t.Errorf("GetState failed: %v", err)
			return
		}
		if i%25 != 0 {
			continue
		}
		if err := store.Reset(ctx); err != nil {
			t.Errorf("Reset failed: %v", err)
			return
		}
	}
}
