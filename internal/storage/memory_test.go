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

const jsonContentType = "application/json"

func makeStub(id string, loadOrder int) core.Stub {
	return core.Stub{
		ID:        id,
		Name:      "stub-" + id,
		LoadOrder: loadOrder,
		Request: core.RequestPattern{
			Method:  "GET",
			Path:    core.StringMatcher{Operator: core.MatchExact, Value: "/" + id},
			Headers: map[string]core.StringMatcher{"X-Stub": {Operator: core.MatchExact, Value: id}},
			Query:   map[string]core.StringMatcher{"q": {Operator: core.MatchExact, Value: "1"}},
		},
		Response: core.ResponseDefinition{
			Status:  200,
			Headers: map[string]string{"Content-Type": jsonContentType},
			Body:    `{"ok":true}`,
		},
	}
}

func TestMemoryStubStore_SaveGetDelete(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	store := storage.NewMemoryStubStore()

	if err := store.Save(ctx, core.Stub{}); !errors.Is(err, core.ErrInvalidStub) {
		t.Fatalf("Save empty ID err = %v, want ErrInvalidStub", err)
	}

	s1 := makeStub("alpha", 1)
	if err := store.Save(ctx, s1); err != nil {
		t.Fatalf("Save alpha failed: %v", err)
	}
	if err := store.Save(ctx, s1); !errors.Is(err, core.ErrDuplicateStubID) {
		t.Fatalf("Save duplicate err = %v, want ErrDuplicateStubID", err)
	}

	got, err := store.Get(ctx, "alpha")
	if err != nil || got.ID != "alpha" {
		t.Fatalf("Get alpha = (%+v, %v)", got, err)
	}
	if _, err := store.Get(ctx, "missing"); !errors.Is(err, core.ErrStubNotFound) {
		t.Fatalf("Get missing err = %v, want ErrStubNotFound", err)
	}

	if err := store.Delete(ctx, "alpha"); err != nil {
		t.Fatalf("Delete alpha failed: %v", err)
	}
	if err := store.Delete(ctx, "alpha"); !errors.Is(err, core.ErrStubNotFound) {
		t.Fatalf("Delete missing err = %v, want ErrStubNotFound", err)
	}
}

func TestMemoryStubStore_ListOrderAndClear(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	store := storage.NewMemoryStubStore()

	input := []core.Stub{
		makeStub("b", 2),
		makeStub("c", 1),
		makeStub("a", 1),
		makeStub("d", 0),
	}
	if err := store.SaveBatch(ctx, input); err != nil {
		t.Fatalf("SaveBatch failed: %v", err)
	}

	listed, err := store.List(ctx)
	if err != nil {
		t.Fatalf("List failed: %v", err)
	}
	wantOrder := []string{"d", "a", "c", "b"}
	if len(listed) != len(wantOrder) {
		t.Fatalf("List len = %d, want %d", len(listed), len(wantOrder))
	}
	for i, wantID := range wantOrder {
		if listed[i].ID != wantID {
			t.Fatalf("listed[%d].ID = %q, want %q", i, listed[i].ID, wantID)
		}
	}

	if err := store.Clear(ctx); err != nil {
		t.Fatalf("Clear failed: %v", err)
	}
	afterClear, err := store.List(ctx)
	if err != nil || len(afterClear) != 0 {
		t.Fatalf("List after Clear = (%v, %v), want empty", afterClear, err)
	}
}

func TestMemoryStubStore_SaveBatchAtomicity(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	store := storage.NewMemoryStubStore()

	if err := store.Save(ctx, makeStub("existing", 1)); err != nil {
		t.Fatalf("Save existing failed: %v", err)
	}

	cases := []struct {
		name  string
		batch []core.Stub
		want  error
	}{
		{
			name:  "empty id in batch",
			batch: []core.Stub{makeStub("new-1", 1), {ID: ""}},
			want:  core.ErrInvalidStub,
		},
		{
			name:  "duplicate id within batch",
			batch: []core.Stub{makeStub("dup", 1), makeStub("dup", 2)},
			want:  core.ErrDuplicateStubID,
		},
		{
			name:  "duplicate id against store",
			batch: []core.Stub{makeStub("new-2", 1), makeStub("existing", 2)},
			want:  core.ErrDuplicateStubID,
		},
	}

	for _, tc := range cases {
		if err := store.SaveBatch(ctx, tc.batch); !errors.Is(err, tc.want) {
			t.Fatalf("%s: err = %v, want %v", tc.name, err, tc.want)
		}
	}

	listed, err := store.List(ctx)
	if err != nil || len(listed) != 1 || listed[0].ID != "existing" {
		t.Fatalf("store mutated after failed SaveBatch: listed=%+v err=%v", listed, err)
	}
}

func TestMemoryStubStore_ReplaceAll(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	store := storage.NewMemoryStubStore()

	if err := store.Save(ctx, makeStub("old", 1)); err != nil {
		t.Fatalf("Save old failed: %v", err)
	}

	if err := store.ReplaceAll(ctx, []core.Stub{makeStub("x", 1), {ID: ""}}); !errors.Is(err, core.ErrInvalidStub) {
		t.Fatalf("ReplaceAll empty ID err = %v, want ErrInvalidStub", err)
	}
	dupErr := store.ReplaceAll(ctx, []core.Stub{makeStub("x", 1), makeStub("x", 2)})
	if !errors.Is(dupErr, core.ErrDuplicateStubID) {
		t.Fatalf("ReplaceAll duplicate ID err = %v, want ErrDuplicateStubID", dupErr)
	}

	// Previous state must remain intact after failed ReplaceAll.
	if _, err := store.Get(ctx, "old"); err != nil {
		t.Fatalf("old stub lost after failed ReplaceAll: %v", err)
	}

	if err := store.ReplaceAll(ctx, []core.Stub{makeStub("new-a", 1), makeStub("new-b", 2)}); err != nil {
		t.Fatalf("ReplaceAll valid failed: %v", err)
	}
	if _, err := store.Get(ctx, "old"); !errors.Is(err, core.ErrStubNotFound) {
		t.Fatalf("old stub still present after ReplaceAll: %v", err)
	}
	listed, err := store.List(ctx)
	if err != nil || len(listed) != 2 {
		t.Fatalf("List after ReplaceAll = (%d, %v), want len 2", len(listed), err)
	}
}

func TestMemoryStubStore_DefensiveCopies(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	store := storage.NewMemoryStubStore()

	src := makeStub("iso", 1)
	if err := store.Save(ctx, src); err != nil {
		t.Fatalf("Save failed: %v", err)
	}

	// Mutate caller maps after Save.
	src.Request.Headers["X-Stub"] = core.StringMatcher{Operator: core.MatchAbsent}
	src.Response.Headers["Content-Type"] = "text/plain"

	got, err := store.Get(ctx, "iso")
	if err != nil {
		t.Fatalf("Get failed: %v", err)
	}
	if got.Request.Headers["X-Stub"].Value != "iso" || got.Response.Headers["Content-Type"] != jsonContentType {
		t.Fatalf("stored stub affected by caller mutation: %+v", got)
	}

	// Mutate returned copy from Get and List.
	got.Response.Headers["Content-Type"] = "text/html"
	listed, err := store.List(ctx)
	if err != nil || len(listed) != 1 {
		t.Fatalf("List failed: %v", err)
	}
	listed[0].Request.Query["q"] = core.StringMatcher{Operator: core.MatchAbsent}

	again, err := store.Get(ctx, "iso")
	if err != nil {
		t.Fatalf("second Get failed: %v", err)
	}
	if again.Response.Headers["Content-Type"] != jsonContentType || again.Request.Query["q"].Value != "1" {
		t.Fatalf("stored stub affected by reader mutation: %+v", again)
	}
}

func TestMemoryStubStore_ContextCancelled(t *testing.T) {
	t.Parallel()
	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	store := storage.NewMemoryStubStore()
	stub := makeStub("s1", 1)

	if _, err := store.List(ctx); !errors.Is(err, context.Canceled) {
		t.Fatalf("List err = %v, want context.Canceled", err)
	}
	if _, err := store.Get(ctx, "s1"); !errors.Is(err, context.Canceled) {
		t.Fatalf("Get err = %v, want context.Canceled", err)
	}
	if err := store.Save(ctx, stub); !errors.Is(err, context.Canceled) {
		t.Fatalf("Save err = %v, want context.Canceled", err)
	}
	if err := store.SaveBatch(ctx, []core.Stub{stub}); !errors.Is(err, context.Canceled) {
		t.Fatalf("SaveBatch err = %v, want context.Canceled", err)
	}
	if err := store.Delete(ctx, "s1"); !errors.Is(err, context.Canceled) {
		t.Fatalf("Delete err = %v, want context.Canceled", err)
	}
	if err := store.ReplaceAll(ctx, []core.Stub{stub}); !errors.Is(err, context.Canceled) {
		t.Fatalf("ReplaceAll err = %v, want context.Canceled", err)
	}
	if err := store.Clear(ctx); !errors.Is(err, context.Canceled) {
		t.Fatalf("Clear err = %v, want context.Canceled", err)
	}
}

func TestMemoryStubStore_ConcurrentAccess(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	store := storage.NewMemoryStubStore()

	const workers = 16
	const iterations = 25

	var wg sync.WaitGroup
	wg.Add(workers)

	for w := range workers {
		go func(workerID int) {
			defer wg.Done()
			runConcurrentWorker(ctx, t, store, workerID, iterations)
		}(w)
	}

	wg.Wait()

	listed, err := store.List(ctx)
	if err != nil {
		t.Fatalf("final List failed: %v", err)
	}
	if len(listed) != workers*iterations {
		t.Fatalf("final List len = %d, want %d", len(listed), workers*iterations)
	}
}

func runConcurrentWorker(
	ctx context.Context,
	t *testing.T,
	store *storage.MemoryStubStore,
	workerID int,
	iterations int,
) {
	t.Helper()
	for i := range iterations {
		id := fmt.Sprintf("w-%d-%d", workerID, i)
		if err := store.Save(ctx, makeStub(id, i)); err != nil {
			t.Errorf("Save %s failed: %v", id, err)
			return
		}
		if _, err := store.Get(ctx, id); err != nil {
			t.Errorf("Get %s failed: %v", id, err)
			return
		}
		if _, err := store.List(ctx); err != nil {
			t.Errorf("List failed: %v", err)
			return
		}
	}
}
