// Package response implements response builders that render stub response definitions.
package response

import (
	"context"
	"encoding/base64"
	"fmt"
	"maps"
	"net/http"

	"github.com/mockguise/mockguise/internal/core"
)

var _ core.ResponseBuilder = (*StaticBuilder)(nil)

// StaticBuilder renders static ResponseDefinition values into concrete RenderedResponse values.
type StaticBuilder struct{}

// NewStaticBuilder creates a new StaticBuilder.
func NewStaticBuilder() *StaticBuilder {
	return &StaticBuilder{}
}

// Build renders def into a RenderedResponse, defaulting status 0 to 200 OK and decoding base64 bodies.
func (b *StaticBuilder) Build(
	ctx context.Context,
	_ core.IncomingRequest,
	def core.ResponseDefinition,
) (core.RenderedResponse, error) {
	if err := ctx.Err(); err != nil {
		return core.RenderedResponse{}, fmt.Errorf("build static response: %w", err)
	}

	if def.BodyBase64 != "" && def.Body != "" {
		return core.RenderedResponse{}, fmt.Errorf(
			"%w: body and bodyBase64 cannot both be set",
			core.ErrInvalidStub,
		)
	}

	status := def.Status
	if status == 0 {
		status = http.StatusOK
	}

	var body []byte
	if def.BodyBase64 != "" {
		decoded, err := base64.StdEncoding.DecodeString(def.BodyBase64)
		if err != nil {
			return core.RenderedResponse{}, fmt.Errorf("%w: decode bodyBase64: %w", core.ErrInvalidStub, err)
		}
		body = decoded
	} else {
		body = []byte(def.Body)
	}

	return core.RenderedResponse{
		Status:  status,
		Headers: maps.Clone(def.Headers),
		Body:    body,
	}, nil
}
