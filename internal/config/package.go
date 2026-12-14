// Package config loads, validates and formats draft-01 architecture policies.
package config

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"
)

const versionCurrent Version = "draft-01"

// Configuration errors distinguish invalid policies from filesystem failures.
var (
	ErrUnsupportedVersion = errors.New("unsupported config version")
	ErrMultipleDocuments  = errors.New("config must contain exactly one YAML document")
	ErrConfigNotFound     = errors.New("config not found")
	ErrModuleNotFound     = errors.New("module path not found in go.mod")
	ErrPatternType        = errors.New("pattern must be a YAML string")
	ErrLoadOptions        = errors.New("expected at most one configuration options value")
	ErrLayerName          = errors.New("expected nonempty exact layer name")
	ErrDuplicateLayer     = errors.New("duplicate layer")
	ErrUnknownLayer       = errors.New("unknown layer")
	ErrFileSelector       = errors.New("expected package directory, not file selector")
	ErrBranchDeclarations = errors.New("layout branch cannot contain declaration lists")
	ErrEmptySelector      = errors.New("expected nonempty array")
	ErrRelativePath       = errors.New("expected relative path")
	ErrParentTraversal    = errors.New("parent traversal is forbidden")
	ErrRootPlaceholder    = errors.New("$module is unsupported; use ${root} in imports")
	ErrPlaceholder        = errors.New("unknown or misplaced placeholder")
	ErrFormatSemantics    = errors.New("formatting would change configuration semantics")
)

// Load strictly decodes a policy, resolving module imports unless Raw is selected.
// Call Validate on the result before using it. Load never formats or writes.
func Load(root, configPath string, options ...LoadOptions) (*Config, error) {
	if len(options) > 1 {
		return nil, ErrLoadOptions
	}

	data, filename, err := readConfig(root, configPath)
	if err != nil {
		return nil, err
	}

	cfg, err := configParse(data)
	if err != nil {
		return nil, err
	}

	if len(options) == 1 {
		option := options[0]
		if option.Metadata != nil {
			option.Metadata.Path = filename
			option.Metadata.Data = data
		}

		if option.Raw {
			return cfg, nil
		}
	}

	module, err := os.ReadFile(filepath.Join(root, "go.mod"))
	if err != nil {
		return nil, fmt.Errorf("reading go.mod: %w", err)
	}

	modulePath := ""

	for line := range strings.SplitSeq(string(module), "\n") {
		const commentParts = 2

		fields := strings.Fields(strings.SplitN(line, "//", commentParts)[0])
		if len(fields) == 2 && fields[0] == "module" {
			modulePath = fields[1]
			if strings.HasPrefix(modulePath, `"`) {
				modulePath, err = strconv.Unquote(modulePath)
				if err != nil {
					return nil, fmt.Errorf("reading module path: %w", err)
				}
			}

			break
		}
	}

	if modulePath == "" {
		return nil, ErrModuleNotFound
	}

	for i := range cfg.Rules {
		for j := range cfg.Rules[i].Imports {
			cfg.Rules[i].Imports[j] = strings.ReplaceAll(cfg.Rules[i].Imports[j], "${root}", modulePath)
		}
	}

	return cfg, nil
}

// Format returns canonical YAML bytes without writing files or requiring a module.
func (*Config) Format(data []byte) ([]byte, error) {
	return formatBytes(data)
}

// Validate checks the already loaded model without decoding input or performing IO.
func (c *Config) Validate() error { return c.configValidate() }
