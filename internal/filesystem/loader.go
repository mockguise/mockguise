package filesystem

import (
	"bytes"
	"context"
	"encoding/base64"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"maps"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"

	"gopkg.in/yaml.v3"

	"github.com/mockguise/mockguise/internal/core"
	"github.com/mockguise/mockguise/internal/response"
)

var _ core.StubLoader = (*Loader)(nil)

const (
	defaultMethod = "*"
	defaultStatus = 200
	minHTTPStatus = 100
	maxHTTPStatus = 599
)

// Loader loads and statically validates YAML stub definitions from a directory tree.
type Loader struct{}

// NewLoader creates a new filesystem stub Loader.
func NewLoader() *Loader {
	return &Loader{}
}

// Load validates and loads all YAML stub files recursively under dir in lexicographical path order.
// It fails fast on the first I/O or validation error.
func (l *Loader) Load(ctx context.Context, dir string) ([]core.Stub, error) {
	files, err := collectYAMLFiles(ctx, dir)
	if err != nil {
		return nil, err
	}

	stubs := make([]core.Stub, 0)
	for _, relPath := range files {
		if err := ctx.Err(); err != nil {
			return nil, fmt.Errorf("load stubs: %w", err)
		}

		fileStubs, valErrs, err := loadFile(dir, relPath, len(stubs))
		if err != nil {
			return nil, err
		}
		if len(valErrs) > 0 {
			return nil, fmt.Errorf("%w: %w", core.ErrInvalidStub, valErrs[0])
		}
		stubs = append(stubs, fileStubs...)
	}

	return stubs, nil
}

// Validate recursively scans dir and returns all static validation errors across all YAML files.
func (l *Loader) Validate(ctx context.Context, dir string) ([]core.ValidationError, error) {
	files, err := collectYAMLFiles(ctx, dir)
	if err != nil {
		return nil, err
	}

	allErrs := make([]core.ValidationError, 0)
	for _, relPath := range files {
		if err := ctx.Err(); err != nil {
			return nil, fmt.Errorf("validate stubs: %w", err)
		}

		_, valErrs, err := loadFile(dir, relPath, 0)
		if err != nil {
			return nil, err
		}
		allErrs = append(allErrs, valErrs...)
	}

	return allErrs, nil
}

func collectYAMLFiles(ctx context.Context, dir string) ([]string, error) {
	if err := ctx.Err(); err != nil {
		return nil, fmt.Errorf("collect yaml files: %w", err)
	}

	var files []string
	err := filepath.WalkDir(dir, func(path string, d fs.DirEntry, walkErr error) error {
		if walkErr != nil {
			return walkErr
		}
		if err := ctx.Err(); err != nil {
			return fmt.Errorf("walk directory: %w", err)
		}
		if d.IsDir() || !isYAMLFile(d.Name()) {
			return nil
		}
		rel, err := filepath.Rel(dir, path)
		if err != nil {
			return fmt.Errorf("relative path for %s: %w", path, err)
		}
		files = append(files, filepath.ToSlash(rel))
		return nil
	})
	if err != nil {
		return nil, fmt.Errorf("walk directory %s: %w", dir, err)
	}

	slices.Sort(files)
	return files, nil
}

func isYAMLFile(name string) bool {
	ext := filepath.Ext(name)
	return strings.EqualFold(ext, ".yaml") || strings.EqualFold(ext, ".yml")
}

func loadFile(dir, relPath string, baseOrder int) ([]core.Stub, []core.ValidationError, error) {
	fullPath := filepath.Join(dir, filepath.FromSlash(relPath))
	data, err := os.ReadFile(fullPath) //nolint:gosec // path is discovered via filepath.WalkDir under dir
	if err != nil {
		return nil, nil, fmt.Errorf("read %s: %w", relPath, err)
	}

	rawStubs, parseErrs := decodeYAMLDocuments(relPath, data)
	if len(parseErrs) > 0 {
		return nil, parseErrs, nil
	}

	stubs := make([]core.Stub, 0, len(rawStubs))
	var valErrs []core.ValidationError
	for i, ys := range rawStubs {
		stub, errs := convertStub(relPath, i, baseOrder+i, ys)
		if len(errs) > 0 {
			valErrs = append(valErrs, errs...)
			continue
		}
		stubs = append(stubs, stub)
	}

	return stubs, valErrs, nil
}

func decodeYAMLDocuments(relPath string, data []byte) ([]yamlStub, []core.ValidationError) {
	dec := yaml.NewDecoder(bytes.NewReader(data))
	dec.KnownFields(true)

	var stubs []yamlStub
	var valErrs []core.ValidationError

	for {
		var doc yamlDocument
		err := dec.Decode(&doc)
		if errors.Is(err, io.EOF) {
			break
		}
		if err != nil {
			valErrs = append(valErrs, parseYAMLError(relPath, err)...)
			break
		}
		if doc.isEmpty() {
			continue
		}
		docStubs, docErrs := extractDocStubs(relPath, doc)
		stubs = append(stubs, docStubs...)
		valErrs = append(valErrs, docErrs...)
	}

	return stubs, valErrs
}

func extractDocStubs(relPath string, doc yamlDocument) ([]yamlStub, []core.ValidationError) {
	if doc.Stubs != nil {
		if doc.hasStubFields() {
			return nil, []core.ValidationError{{
				File:    relPath,
				Message: `cannot combine "stubs" wrapper with top-level stub fields`,
			}}
		}
		return doc.Stubs, nil
	}

	return []yamlStub{{
		ID:       doc.ID,
		Name:     doc.Name,
		Priority: doc.Priority,
		Scenario: doc.Scenario,
		Request:  doc.Request,
		Response: doc.Response,
	}}, nil
}

func parseYAMLError(relPath string, err error) []core.ValidationError {
	var typeErr *yaml.TypeError
	if errors.As(err, &typeErr) {
		out := make([]core.ValidationError, 0, len(typeErr.Errors))
		for _, msg := range typeErr.Errors {
			line, cleanMsg := extractLinePrefix(msg)
			out = append(out, core.ValidationError{
				File:    relPath,
				Line:    line,
				Message: cleanMsg,
			})
		}
		return out
	}

	line, cleanMsg := extractLinePrefix(strings.TrimPrefix(err.Error(), "yaml: "))
	return []core.ValidationError{{
		File:    relPath,
		Line:    line,
		Message: cleanMsg,
	}}
}

func extractLinePrefix(msg string) (int, string) {
	const prefix = "line "
	if !strings.HasPrefix(msg, prefix) {
		return 0, msg
	}
	rest := strings.TrimPrefix(msg, prefix)
	colonIdx := strings.IndexByte(rest, ':')
	if colonIdx <= 0 {
		return 0, msg
	}
	lineNum, err := strconv.Atoi(rest[:colonIdx])
	if err != nil {
		return 0, msg
	}
	return lineNum, strings.TrimSpace(rest[colonIdx+1:])
}

func convertStub(relPath string, index, loadOrder int, ys yamlStub) (core.Stub, []core.ValidationError) {
	id := ys.ID
	if id == "" {
		id = fmt.Sprintf("%s#%d", relPath, index)
	}

	scenarioCfg, scenarioErrs := convertScenario(relPath, ys.Scenario)
	reqPattern, reqErrs := convertRequest(relPath, ys.Request)
	respDef, respErrs := convertResponse(relPath, ys.Response)

	var allErrs []core.ValidationError
	allErrs = append(allErrs, scenarioErrs...)
	allErrs = append(allErrs, reqErrs...)
	allErrs = append(allErrs, respErrs...)
	if len(allErrs) > 0 {
		return core.Stub{}, allErrs
	}

	return core.Stub{
		ID:        id,
		Name:      ys.Name,
		Priority:  ys.Priority,
		Source:    relPath,
		LoadOrder: loadOrder,
		Scenario:  scenarioCfg,
		Request:   reqPattern,
		Response:  respDef,
	}, nil
}

func convertScenario(relPath string, sc *yamlScenario) (*core.ScenarioConfig, []core.ValidationError) {
	if sc == nil {
		return nil, nil
	}

	name := strings.TrimSpace(sc.Name)
	requiredState := strings.TrimSpace(sc.RequiredState)
	newState := strings.TrimSpace(sc.NewState)

	var errs []core.ValidationError
	if name == "" {
		errs = append(errs, core.ValidationError{
			File:    relPath,
			Field:   "scenario.name",
			Message: "scenario.name is required",
		})
	}
	if requiredState == "" && newState == "" {
		errs = append(errs, core.ValidationError{
			File:    relPath,
			Field:   "scenario",
			Message: "scenario must define requiredState or newState",
		})
	}
	if len(errs) > 0 {
		return nil, errs
	}

	return &core.ScenarioConfig{
		Name:          name,
		RequiredState: requiredState,
		NewState:      newState,
	}, nil
}

func convertRequest(relPath string, req *yamlRequest) (core.RequestPattern, []core.ValidationError) {
	if req == nil {
		return core.RequestPattern{Method: defaultMethod}, nil
	}

	method := strings.ToUpper(strings.TrimSpace(req.Method))
	if method == "" {
		method = defaultMethod
	}

	var errs []core.ValidationError
	pathMatcher, pathErr := convertPathMatcher(relPath, req)
	if pathErr != nil {
		errs = append(errs, *pathErr)
	}

	headers, hdrErrs := convertMatcherMap(relPath, "request.headers", req.Headers)
	errs = append(errs, hdrErrs...)

	query, qryErrs := convertMatcherMap(relPath, "request.query", req.Query)
	errs = append(errs, qryErrs...)

	return core.RequestPattern{
		Method:  method,
		Path:    pathMatcher,
		Headers: headers,
		Query:   query,
	}, errs
}

func convertPathMatcher(relPath string, req *yamlRequest) (core.StringMatcher, *core.ValidationError) {
	setCount := countNonNilStrings(req.Path, req.PathPrefix, req.PathRegex)
	if setCount > 1 {
		return core.StringMatcher{}, &core.ValidationError{
			File:    relPath,
			Field:   "request",
			Message: "path, pathPrefix, and pathRegex are mutually exclusive",
		}
	}

	switch {
	case req.Path != nil:
		return core.StringMatcher{Operator: core.MatchExact, Value: *req.Path}, nil
	case req.PathPrefix != nil:
		return core.StringMatcher{Operator: core.MatchPrefix, Value: *req.PathPrefix}, nil
	case req.PathRegex != nil:
		if _, err := regexp.Compile(*req.PathRegex); err != nil {
			return core.StringMatcher{}, &core.ValidationError{
				File:    relPath,
				Field:   "request.pathRegex",
				Message: fmt.Sprintf("invalid regex: %v", err),
			}
		}
		return core.StringMatcher{Operator: core.MatchRegex, Value: *req.PathRegex}, nil
	default:
		return core.StringMatcher{}, nil
	}
}

func convertMatcherMap(
	relPath string,
	fieldPrefix string,
	raw map[string]YAMLStringMatcher,
) (map[string]core.StringMatcher, []core.ValidationError) {
	if len(raw) == 0 {
		return nil, nil
	}

	keys := slices.Sorted(maps.Keys(raw))
	out := make(map[string]core.StringMatcher, len(raw))
	var errs []core.ValidationError

	for _, k := range keys {
		matcher, err := convertStringMatcher(relPath, fieldPrefix+"."+k, raw[k])
		if err != nil {
			errs = append(errs, *err)
			continue
		}
		out[k] = matcher
	}
	return out, errs
}

func convertStringMatcher(
	relPath string,
	field string,
	ym YAMLStringMatcher,
) (core.StringMatcher, *core.ValidationError) {
	setCount := countNonNilStrings(ym.Exact, ym.Contains, ym.Regex)
	if ym.Absent != nil {
		setCount++
	}

	if setCount == 0 {
		return core.StringMatcher{}, &core.ValidationError{
			File:    relPath,
			Line:    ym.Line,
			Field:   field,
			Message: "must specify one of exact, contains, regex, or absent",
		}
	}
	if setCount > 1 {
		return core.StringMatcher{}, &core.ValidationError{
			File:    relPath,
			Line:    ym.Line,
			Field:   field,
			Message: "exact, contains, regex, and absent are mutually exclusive",
		}
	}

	return buildStringMatcher(relPath, field, ym)
}

func buildStringMatcher(
	relPath string,
	field string,
	ym YAMLStringMatcher,
) (core.StringMatcher, *core.ValidationError) {
	switch {
	case ym.Exact != nil:
		return core.StringMatcher{Operator: core.MatchExact, Value: *ym.Exact}, nil
	case ym.Contains != nil:
		return core.StringMatcher{Operator: core.MatchContains, Value: *ym.Contains}, nil
	case ym.Regex != nil:
		if _, err := regexp.Compile(*ym.Regex); err != nil {
			return core.StringMatcher{}, &core.ValidationError{
				File:    relPath,
				Line:    ym.Line,
				Field:   field + ".regex",
				Message: fmt.Sprintf("invalid regex: %v", err),
			}
		}
		return core.StringMatcher{Operator: core.MatchRegex, Value: *ym.Regex}, nil
	default:
		if !*ym.Absent {
			return core.StringMatcher{}, &core.ValidationError{
				File:    relPath,
				Line:    ym.Line,
				Field:   field + ".absent",
				Message: "absent must be true when specified",
			}
		}
		return core.StringMatcher{Operator: core.MatchAbsent}, nil
	}
}

func convertResponse(relPath string, resp *yamlResponse) (core.ResponseDefinition, []core.ValidationError) {
	if resp == nil {
		return core.ResponseDefinition{Status: defaultStatus}, nil
	}

	var errs []core.ValidationError
	status := resp.Status
	if status == 0 {
		status = defaultStatus
	} else if status < minHTTPStatus || status > maxHTTPStatus {
		errs = append(errs, core.ValidationError{
			File:    relPath,
			Field:   "response.status",
			Message: fmt.Sprintf("status must be between %d and %d, got %d", minHTTPStatus, maxHTTPStatus, status),
		})
	}

	var body, bodyBase64 string
	switch {
	case resp.Body != nil && resp.BodyBase64 != nil:
		errs = append(errs, core.ValidationError{
			File:    relPath,
			Field:   "response",
			Message: "body and bodyBase64 are mutually exclusive",
		})
	case resp.Body != nil:
		body = resp.Body.Value
	case resp.BodyBase64 != nil:
		if _, err := base64.StdEncoding.DecodeString(*resp.BodyBase64); err != nil {
			errs = append(errs, core.ValidationError{
				File:    relPath,
				Field:   "response.bodyBase64",
				Message: fmt.Sprintf("invalid base64: %v", err),
			})
		} else {
			bodyBase64 = *resp.BodyBase64
		}
	}

	if resp.Template {
		errs = append(errs, validateResponseTemplates(relPath, resp)...)
	}

	return core.ResponseDefinition{
		Status:     status,
		Headers:    convertResponseHeaders(resp.Headers),
		Body:       body,
		BodyBase64: bodyBase64,
		Template:   resp.Template,
	}, errs
}

func convertResponseHeaders(raw map[string]yamlLineString) map[string]string {
	if len(raw) == 0 {
		return nil
	}
	out := make(map[string]string, len(raw))
	for k, v := range raw {
		out[k] = v.Value
	}
	return out
}

func validateResponseTemplates(relPath string, resp *yamlResponse) []core.ValidationError {
	var errs []core.ValidationError
	if resp.BodyBase64 != nil {
		errs = append(errs, core.ValidationError{
			File:    relPath,
			Field:   "response",
			Message: "template cannot be used with bodyBase64",
		})
	}
	if resp.Body != nil {
		if err := response.ValidateTemplate(resp.Body.Value); err != nil {
			errs = append(errs, core.ValidationError{
				File:    relPath,
				Line:    resp.Body.Line,
				Field:   "response.body",
				Message: err.Error(),
			})
		}
	}
	for _, key := range slices.Sorted(maps.Keys(resp.Headers)) {
		hdr := resp.Headers[key]
		if err := response.ValidateTemplate(hdr.Value); err != nil {
			errs = append(errs, core.ValidationError{
				File:    relPath,
				Line:    hdr.Line,
				Field:   "response.headers." + key,
				Message: err.Error(),
			})
		}
	}
	return errs
}

func countNonNilStrings(vals ...*string) int {
	count := 0
	for _, v := range vals {
		if v != nil {
			count++
		}
	}
	return count
}
