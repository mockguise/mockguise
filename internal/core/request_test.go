package core_test

import (
	"slices"
	"testing"

	"github.com/mockguise/mockguise/internal/core"
)

const (
	testContentTypeJSON = "application/json"
	testCustomIDFirst   = "abc"
)

func TestIncomingRequest_HeaderValues(t *testing.T) {
	t.Parallel()

	req := core.IncomingRequest{
		Method: "GET",
		Path:   "/items",
		Headers: map[string][]string{
			"Content-Type": {testContentTypeJSON},
			"x-custom-id":  {testCustomIDFirst, "def"},
		},
	}

	vals, ok := req.HeaderValues("Content-Type")
	if !ok || !slices.Equal(vals, []string{testContentTypeJSON}) {
		t.Fatalf("exact lookup failed: vals=%v ok=%v", vals, ok)
	}

	vals, ok = req.HeaderValues("X-CUSTOM-ID")
	if !ok || !slices.Equal(vals, []string{testCustomIDFirst, "def"}) {
		t.Fatalf("case-insensitive lookup failed: vals=%v ok=%v", vals, ok)
	}

	// Mutating returned slice must not affect the request.
	vals[0] = "mutated"
	again, ok := req.HeaderValues("x-custom-id")
	if !ok || again[0] != testCustomIDFirst {
		t.Fatalf("underlying header slice was mutated: %v", again)
	}

	if missing, found := req.HeaderValues("Authorization"); found || missing != nil {
		t.Fatalf("expected missing header, got vals=%v ok=%v", missing, found)
	}
}

func TestIncomingRequest_HeaderValuesNilMap(t *testing.T) {
	t.Parallel()

	var req core.IncomingRequest
	if vals, ok := req.HeaderValues("Accept"); ok || vals != nil {
		t.Fatalf("expected nil, false for nil headers, got %v, %v", vals, ok)
	}
}
