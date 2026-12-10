package core_test

import (
	"errors"
	"testing"

	"github.com/mockguise/mockguise/internal/core"
)

func TestValidationError_Error(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name string
		err  core.ValidationError
		want string
	}{
		{
			name: "full context",
			err: core.ValidationError{
				File:    "stubs/users.yaml",
				Line:    12,
				Field:   "request.path",
				Message: "must not be empty",
			},
			want: "stubs/users.yaml:12: request.path: must not be empty",
		},
		{
			name: "file without line",
			err: core.ValidationError{
				File:    "stubs/users.yaml",
				Field:   "id",
				Message: "required",
			},
			want: "stubs/users.yaml: id: required",
		},
		{
			name: "field and message only",
			err: core.ValidationError{
				Field:   "status",
				Message: "invalid code",
			},
			want: "status: invalid code",
		},
		{
			name: "message only",
			err: core.ValidationError{
				Message: "unexpected format",
			},
			want: "unexpected format",
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			if got := tc.err.Error(); got != tc.want {
				t.Fatalf("Error() = %q, want %q", got, tc.want)
			}
		})
	}
}

func TestSentinelErrorsAreDistinct(t *testing.T) {
	t.Parallel()

	sentinels := []error{
		core.ErrStubNotFound,
		core.ErrDuplicateStubID,
		core.ErrInvalidStub,
		core.ErrInvalidPattern,
		core.ErrNoMatchingStub,
	}

	for i, left := range sentinels {
		if left == nil {
			t.Fatalf("sentinel[%d] is nil", i)
		}
		for j, right := range sentinels {
			if i != j && errors.Is(left, right) {
				t.Fatalf("sentinel[%d] (%v) unexpectedly matches sentinel[%d] (%v)", i, left, j, right)
			}
		}
	}
}
