package config

import (
	"fmt"

	"gopkg.in/yaml.v3"
)

// Config contains reusable layouts, package rules and optional AST layers.
type Config struct {
	Version Version             `yaml:"version"`
	Layouts map[string][]Layout `yaml:"layouts,omitempty"`
	Rules   []Rule              `yaml:"rules"`
	AST     []ASTRule           `yaml:"ast,omitempty"`
}

// Rule selects packages and restricts their layout and imports.
type Rule struct {
	Layout  *[]Layout `yaml:"layout,omitempty"`
	For     Patterns  `yaml:"for"`
	Exclude Patterns  `yaml:"exclude,omitempty"`
	Imports Patterns  `yaml:"imports,omitempty"`
}

// ASTRule assigns packages to a named layer and lists permitted dependencies.
type ASTRule struct {
	Name    string   `yaml:"name"`
	For     Patterns `yaml:"for"`
	Depends Patterns `yaml:"depends,omitempty"`
}

// Layout describes selectors and optional declaration limits.
type Layout struct {
	Layout          *[]Layout `yaml:"layout,omitempty"`
	Types           *Patterns `yaml:"types,omitempty"`
	Vars            *Patterns `yaml:"vars,omitempty"`
	Consts          *Patterns `yaml:"consts,omitempty"`
	Funcs           *Patterns `yaml:"funcs,omitempty"`
	For             Patterns  `yaml:"for"`
	Exclude         Patterns  `yaml:"exclude,omitempty"`
	HasDeclarations bool      `yaml:"-"`
}

// Patterns is a strictly decoded list of string patterns.
type Patterns []string

// Version holds a decoded string schema identifier.
type Version string

// LoadOptions selects raw loading and optional document metadata.
type LoadOptions struct {
	Metadata *LoadMetadata
	Raw      bool
}

// LoadMetadata describes the invocation, not the effective policy.
type LoadMetadata struct {
	Path string
	Data []byte
}

// UnmarshalYAML preserves the outer decoder's KnownFields and native alias checks.
func (l *Layout) UnmarshalYAML(unmarshal func(any) error) error {
	type full Layout

	var decoded full
	if err := unmarshal(&decoded); err != nil {
		return fmt.Errorf("decoding layout: %w", err)
	}

	var fields map[string]yaml.Node
	if err := unmarshal(&fields); err != nil {
		return fmt.Errorf("decoding layout fields: %w", err)
	}

	*l = Layout(decoded)

	for _, name := range []string{"types", "vars", "consts", "funcs"} {
		if _, ok := fields[name]; ok {
			l.HasDeclarations = true
		}
	}

	return nil
}

// UnmarshalYAML rejects non-string pattern entries.
func (p *Patterns) UnmarshalYAML(unmarshal func(any) error) error {
	var values []any
	if err := unmarshal(&values); err != nil {
		return fmt.Errorf("decoding patterns: %w", err)
	}

	result := make(Patterns, 0, len(values))
	for _, value := range values {
		text, ok := value.(string)
		if !ok {
			return fmt.Errorf("%w, got %T", ErrPatternType, value)
		}

		result = append(result, text)
	}

	*p = result

	return nil
}

// UnmarshalYAML requires a YAML string; Validate checks the supported value.
func (v *Version) UnmarshalYAML(node *yaml.Node) error {
	if node.Kind != yaml.ScalarNode || node.Tag != "!!str" {
		return fmt.Errorf("%w: expected YAML string %q", ErrUnsupportedVersion, versionCurrent)
	}

	*v = Version(node.Value)

	return nil
}
