package core

import (
	"slices"
	"strings"
)

// IncomingRequest is the transport-agnostic representation of an HTTP request.
type IncomingRequest struct {
	Method  string
	Path    string
	Headers map[string][]string
	Query   map[string][]string
	Body    []byte
}

// HeaderValues performs a case-insensitive lookup for the named header and returns a copy of its values.
func (r IncomingRequest) HeaderValues(name string) ([]string, bool) {
	if vals, ok := r.Headers[name]; ok {
		return slices.Clone(vals), true
	}
	for k, vals := range r.Headers {
		if strings.EqualFold(k, name) {
			return slices.Clone(vals), true
		}
	}
	return nil, false
}
