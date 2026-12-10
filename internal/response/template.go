package response

import (
	"bytes"
	"context"
	"fmt"
	"maps"
	"net/http"
	"slices"
	"strings"
	"text/template"

	"github.com/mockguise/mockguise/internal/core"
)

var _ core.ResponseBuilder = (*TemplateBuilder)(nil)

// TemplateRequest exposes incoming request attributes to response templates.
type TemplateRequest struct {
	Method       string
	Path         string
	PathSegments []string
	Headers      map[string][]string
	Query        map[string][]string
	Body         string
}

// TemplateContext is the root data object passed to Go text/template execution.
type TemplateContext struct {
	Request TemplateRequest
}

// TemplateBuilder renders dynamic response bodies and headers using Go text/template
// when ResponseDefinition.Template is true, and delegates static responses otherwise.
type TemplateBuilder struct {
	static core.ResponseBuilder
}

// NewTemplateBuilder creates a TemplateBuilder that delegates non-templated responses
// to static. If static is nil, NewStaticBuilder() is used.
func NewTemplateBuilder(static core.ResponseBuilder) *TemplateBuilder {
	if static == nil {
		static = NewStaticBuilder()
	}
	return &TemplateBuilder{static: static}
}

// Build renders def into a RenderedResponse. Non-templated definitions are delegated
// to the underlying static builder.
func (b *TemplateBuilder) Build(
	ctx context.Context,
	req core.IncomingRequest,
	def core.ResponseDefinition,
) (core.RenderedResponse, error) {
	if !def.Template {
		res, err := b.static.Build(ctx, req, def)
		if err != nil {
			return core.RenderedResponse{}, fmt.Errorf("build static response: %w", err)
		}
		return res, nil
	}

	if err := ctx.Err(); err != nil {
		return core.RenderedResponse{}, fmt.Errorf("build template response: %w", err)
	}

	if def.BodyBase64 != "" {
		return core.RenderedResponse{}, fmt.Errorf(
			"%w: template cannot be used with bodyBase64",
			core.ErrInvalidStub,
		)
	}

	status := def.Status
	if status == 0 {
		status = http.StatusOK
	}

	tplCtx := buildTemplateContext(req)
	funcs := buildFuncMap(req, tplCtx.Request.PathSegments)

	body, err := renderTemplate("body", def.Body, funcs, tplCtx)
	if err != nil {
		return core.RenderedResponse{}, fmt.Errorf("%w: %w", core.ErrInvalidStub, err)
	}

	headers, err := renderHeaders(def.Headers, funcs, tplCtx)
	if err != nil {
		return core.RenderedResponse{}, fmt.Errorf("%w: %w", core.ErrInvalidStub, err)
	}

	return core.RenderedResponse{
		Status:  status,
		Headers: headers,
		Body:    []byte(body),
	}, nil
}

// ValidateTemplate parses src using the template engine and helper FuncMap to verify
// syntax and referenced helper names without executing the template.
func ValidateTemplate(src string) error {
	funcs := buildFuncMap(core.IncomingRequest{}, nil)
	if _, err := template.New("validate").Funcs(funcs).Option("missingkey=zero").Parse(src); err != nil {
		return fmt.Errorf("parse template: %w", err)
	}
	return nil
}

func buildTemplateContext(req core.IncomingRequest) TemplateContext {
	return TemplateContext{
		Request: TemplateRequest{
			Method:       req.Method,
			Path:         req.Path,
			PathSegments: splitPathSegments(req.Path),
			Headers:      req.Headers,
			Query:        req.Query,
			Body:         string(req.Body),
		},
	}
}

func splitPathSegments(path string) []string {
	trimmed := strings.Trim(path, "/")
	if trimmed == "" {
		return []string{}
	}
	return strings.Split(trimmed, "/")
}

func renderHeaders(
	src map[string]string,
	funcs template.FuncMap,
	tplCtx TemplateContext,
) (map[string]string, error) {
	if len(src) == 0 {
		return nil, nil
	}

	out := make(map[string]string, len(src))
	for _, key := range slices.Sorted(maps.Keys(src)) {
		rendered, err := renderTemplate("header."+key, src[key], funcs, tplCtx)
		if err != nil {
			return nil, err
		}
		out[key] = rendered
	}
	return out, nil
}

func renderTemplate(
	name, src string,
	funcs template.FuncMap,
	tplCtx TemplateContext,
) (string, error) {
	tmpl, err := template.New(name).Funcs(funcs).Option("missingkey=zero").Parse(src)
	if err != nil {
		return "", fmt.Errorf("parse %s template: %w", name, err)
	}

	var buf bytes.Buffer
	if err := tmpl.Execute(&buf, tplCtx); err != nil {
		return "", fmt.Errorf("execute %s template: %w", name, err)
	}
	return buf.String(), nil
}
