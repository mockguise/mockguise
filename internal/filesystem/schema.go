// Package filesystem provides YAML-based stub loading and static validation from disk.
package filesystem

import (
	"errors"
	"fmt"

	"gopkg.in/yaml.v3"
)

var (
	errInvalidMatcherType  = errors.New("matcher must be a string or mapping")
	errUnknownMatcherField = errors.New("unknown matcher field")
)

type yamlDocument struct {
	Stubs    []yamlStub    `yaml:"stubs"`
	ID       string        `yaml:"id"`
	Name     string        `yaml:"name"`
	Priority int           `yaml:"priority"`
	Scenario *yamlScenario `yaml:"scenario"`
	Request  *yamlRequest  `yaml:"request"`
	Response *yamlResponse `yaml:"response"`
}

func (d yamlDocument) isEmpty() bool {
	return d.Stubs == nil &&
		d.ID == "" &&
		d.Name == "" &&
		d.Priority == 0 &&
		d.Scenario == nil &&
		d.Request == nil &&
		d.Response == nil
}

func (d yamlDocument) hasStubFields() bool {
	return d.ID != "" ||
		d.Name != "" ||
		d.Priority != 0 ||
		d.Scenario != nil ||
		d.Request != nil ||
		d.Response != nil
}

type yamlStub struct {
	ID       string        `yaml:"id"`
	Name     string        `yaml:"name"`
	Priority int           `yaml:"priority"`
	Scenario *yamlScenario `yaml:"scenario"`
	Request  *yamlRequest  `yaml:"request"`
	Response *yamlResponse `yaml:"response"`
}

type yamlScenario struct {
	Name          string `yaml:"name"`
	RequiredState string `yaml:"requiredState"`
	NewState      string `yaml:"newState"`
}

type yamlRequest struct {
	Method     string                       `yaml:"method"`
	Path       *string                      `yaml:"path"`
	PathPrefix *string                      `yaml:"pathPrefix"`
	PathRegex  *string                      `yaml:"pathRegex"`
	Headers    map[string]YAMLStringMatcher `yaml:"headers"`
	Query      map[string]YAMLStringMatcher `yaml:"query"`
}

type yamlResponse struct {
	Status     int                       `yaml:"status"`
	Headers    map[string]yamlLineString `yaml:"headers"`
	Body       *yamlLineString           `yaml:"body"`
	BodyBase64 *string                   `yaml:"bodyBase64"`
	Template   bool                      `yaml:"template"`
}

type yamlLineString struct {
	Value string
	Line  int
}

// UnmarshalYAML decodes a scalar string and records its YAML line number.
func (s *yamlLineString) UnmarshalYAML(value *yaml.Node) error {
	var v string
	if err := value.Decode(&v); err != nil {
		return fmt.Errorf("decode string field: %w", err)
	}
	s.Value = v
	s.Line = value.Line
	return nil
}

// YAMLStringMatcher represents a header or query matcher in YAML, supporting
// either a plain string shorthand (exact match) or an explicit matcher object.
type YAMLStringMatcher struct {
	Exact    *string
	Contains *string
	Regex    *string
	Absent   *bool
	Line     int
}

// UnmarshalYAML decodes a scalar string or a mapping of matcher operators.
func (m *YAMLStringMatcher) UnmarshalYAML(value *yaml.Node) error {
	m.Line = value.Line

	if value.Kind == yaml.ScalarNode {
		var exact string
		if err := value.Decode(&exact); err != nil {
			return fmt.Errorf("decode string matcher: %w", err)
		}
		m.Exact = &exact
		return nil
	}

	if value.Kind != yaml.MappingNode {
		return errInvalidMatcherType
	}

	return m.decodeMapping(value)
}

func (m *YAMLStringMatcher) decodeMapping(value *yaml.Node) error {
	for i := 0; i+1 < len(value.Content); i += 2 {
		keyNode := value.Content[i]
		valNode := value.Content[i+1]

		if err := m.decodeField(keyNode.Value, valNode); err != nil {
			return err
		}
	}
	return nil
}

func (m *YAMLStringMatcher) decodeField(key string, valNode *yaml.Node) error {
	switch key {
	case "exact":
		return decodeStringPtr(valNode, &m.Exact)
	case "contains":
		return decodeStringPtr(valNode, &m.Contains)
	case "regex":
		return decodeStringPtr(valNode, &m.Regex)
	case "absent":
		var v bool
		if err := valNode.Decode(&v); err != nil {
			return fmt.Errorf("decode absent matcher: %w", err)
		}
		m.Absent = &v
		return nil
	default:
		return fmt.Errorf("%w %q", errUnknownMatcherField, key)
	}
}

func decodeStringPtr(node *yaml.Node, target **string) error {
	var v string
	if err := node.Decode(&v); err != nil {
		return fmt.Errorf("decode string matcher field: %w", err)
	}
	*target = &v
	return nil
}
