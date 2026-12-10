// Package core defines the domain models, sentinel errors, and port interfaces for mockguise.
package core

import (
	"errors"
	"strconv"
	"strings"
)

var (
	// ErrStubNotFound indicates that a requested stub does not exist in the store.
	ErrStubNotFound = errors.New("stub not found")

	// ErrDuplicateStubID indicates that a stub with the same ID already exists.
	ErrDuplicateStubID = errors.New("duplicate stub id")

	// ErrInvalidStub indicates that a stub definition is missing required fields or is malformed.
	ErrInvalidStub = errors.New("invalid stub")

	// ErrInvalidPattern indicates that a request matching pattern (such as a regex) is invalid.
	ErrInvalidPattern = errors.New("invalid pattern")

	// ErrNoMatchingStub indicates that no stub matched an incoming request.
	ErrNoMatchingStub = errors.New("no matching stub")
)

// ValidationError describes a static validation failure in a stub definition.
type ValidationError struct {
	File    string
	Line    int
	Field   string
	Message string
}

// Error implements the error interface.
func (e ValidationError) Error() string {
	var b strings.Builder
	if e.File != "" {
		b.WriteString(e.File)
		if e.Line > 0 {
			b.WriteByte(':')
			b.WriteString(strconv.Itoa(e.Line))
		}
		b.WriteString(": ")
	}
	if e.Field != "" {
		b.WriteString(e.Field)
		b.WriteString(": ")
	}
	b.WriteString(e.Message)
	return b.String()
}
