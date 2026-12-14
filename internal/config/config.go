package config

import (
	"bytes"
	"errors"
	"fmt"
	"io"
	"maps"
	"path"
	"slices"
	"strings"

	"gopkg.in/yaml.v3"
)

func configParse(data []byte) (*Config, error) {
	var cfg Config

	decoder := yaml.NewDecoder(bytes.NewReader(data))
	decoder.KnownFields(true)

	if err := decoder.Decode(&cfg); err != nil {
		return nil, configImportsError(data, err)
	}

	var extra any
	if err := decoder.Decode(&extra); !errors.Is(err, io.EOF) {
		return nil, ErrMultipleDocuments
	}

	return &cfg, nil
}

func configImportsError(data []byte, original error) error {
	var raw map[string]yaml.Node
	if yaml.Unmarshal(data, &raw) == nil {
		var rules []map[string]yaml.Node

		node := raw["rules"]
		if node.Decode(&rules) != nil {
			return fmt.Errorf("parsing config: %w", original)
		}

		for i, rule := range rules {
			imports := rule["imports"]
			if imports.Kind == 0 || imports.Tag == "!!null" {
				continue
			}

			var patterns Patterns
			if err := imports.Decode(&patterns); err != nil {
				return fmt.Errorf("rules[%d].imports: %w", i, err)
			}
		}
	}

	return fmt.Errorf("parsing config: %w", original)
}

func (c *Config) configValidate() error {
	if c.Version != versionCurrent {
		return fmt.Errorf("%w: expected string %q", ErrUnsupportedVersion, versionCurrent)
	}

	for _, name := range slices.Sorted(maps.Keys(c.Layouts)) {
		if err := c.configValidateLayouts(c.Layouts[name], "layouts."+name); err != nil {
			return err
		}
	}

	for i := range c.Rules {
		r := &c.Rules[i]

		address := fmt.Sprintf("rules[%d]", i)
		if err := c.configValidateSelectors(r.For, r.Exclude, address); err != nil {
			return err
		}

		if err := c.configValidatePackageSelectors(r.For, address); err != nil {
			return err
		}

		for _, pattern := range r.Imports {
			if err := c.configValidatePattern(pattern, "imports"); err != nil {
				return fmt.Errorf("%s.imports: %w", address, err)
			}
		}

		if r.Layout != nil {
			if err := c.configValidateLayouts(*r.Layout, address+".layout"); err != nil {
				return err
			}
		}
	}

	return c.configValidateAST()
}

func (c *Config) configValidateAST() error {
	names := map[string]bool{}

	for i, rule := range c.AST {
		if strings.TrimSpace(rule.Name) == "" || strings.ContainsAny(rule.Name, "*?[]") {
			return fmt.Errorf("ast[%d].name: %w", i, ErrLayerName)
		}

		if names[rule.Name] {
			return fmt.Errorf("ast[%d].name: %w %q", i, ErrDuplicateLayer, rule.Name)
		}

		names[rule.Name] = true
	}

	for i, rule := range c.AST {
		address := fmt.Sprintf("ast[%d]", i)
		if err := c.configValidateSelectors(rule.For, nil, address); err != nil {
			return err
		}

		if err := c.configValidatePackageSelectors(rule.For, address); err != nil {
			return err
		}

		for _, dependency := range rule.Depends {
			if !names[dependency] {
				return fmt.Errorf("%s.depends: %w %q", address, ErrUnknownLayer, dependency)
			}
		}
	}

	return nil
}

func (*Config) configValidatePackageSelectors(patterns []string, address string) error {
	for _, pattern := range patterns {
		for segment := range strings.SplitSeq(pattern, "/") {
			if strings.HasSuffix(segment, ".go") {
				return fmt.Errorf("%s.for: %w %q", address, ErrFileSelector, pattern)
			}
		}
	}

	return nil
}

func (c *Config) configValidateLayouts(layouts []Layout, parent string) error {
	for i := range layouts {
		node := &layouts[i]

		address := fmt.Sprintf("%s[%d]", parent, i)
		if err := c.configValidateSelectors(node.For, node.Exclude, address); err != nil {
			return err
		}

		if node.Layout != nil {
			if node.HasDeclarations {
				return fmt.Errorf("%s: %w", address, ErrBranchDeclarations)
			}

			if err := c.configValidateLayouts(*node.Layout, address+".layout"); err != nil {
				return err
			}
		}

		for _, list := range []*Patterns{node.Types, node.Vars, node.Consts, node.Funcs} {
			if list == nil {
				continue
			}

			for _, pattern := range *list {
				if err := c.configValidatePattern(pattern, "declaration"); err != nil {
					return fmt.Errorf("%s: %w", address, err)
				}
			}
		}
	}

	return nil
}

func (c *Config) configValidateSelectors(include, exclude []string, address string) error {
	if len(include) == 0 {
		return fmt.Errorf("%s.for: %w", address, ErrEmptySelector)
	}

	for _, pattern := range append(slices.Clone(include), exclude...) {
		if strings.HasPrefix(pattern, "/") || strings.Contains(pattern, ":") {
			return fmt.Errorf("%s: %w %q", address, ErrRelativePath, pattern)
		}

		if slices.Contains(strings.Split(pattern, "/"), "..") {
			return fmt.Errorf("%s: %w: %q", address, ErrParentTraversal, pattern)
		}

		if err := c.configValidatePattern(pattern, "path"); err != nil {
			return fmt.Errorf("%s: %w", address, err)
		}
	}

	return nil
}

func (*Config) configValidatePattern(pattern, kind string) error {
	if strings.Contains(pattern, "$module") {
		return ErrRootPlaceholder
	}

	switch kind {
	case "imports":
		pattern = strings.ReplaceAll(pattern, "${root}", "example.com/root")
	case "declaration":
		pattern = strings.ReplaceAll(pattern, "${public_prefix}", "Prefix")
		pattern = strings.ReplaceAll(pattern, "${private_prefix}", "prefix")
	default:
		// Path selectors do not have placeholders.
	}

	if strings.Contains(pattern, "${") {
		return fmt.Errorf("%w in %q", ErrPlaceholder, pattern)
	}

	if pattern == "" {
		return fmt.Errorf("invalid %s glob: %w: empty glob pattern", kind, path.ErrBadPattern)
	}

	for segment := range strings.SplitSeq(pattern, "/") {
		if _, err := path.Match(segment, ""); err != nil {
			return fmt.Errorf("invalid %s glob: invalid glob %q: %w", kind, pattern, err)
		}
	}

	return nil
}
