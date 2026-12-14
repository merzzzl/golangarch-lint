package config_test

import (
	"errors"
	"os"
	"path/filepath"
	"testing"

	"github.com/merzzzl/golangarch-lint/internal/config"
)

func TestLoadThenValidate(t *testing.T) {
	t.Parallel()

	for _, tt := range []struct {
		failure     error
		name, input string
	}{
		{config.ErrEmptySelector, "empty selector", "version: draft-01\nrules: [{for: []}]"},
		{config.ErrUnsupportedVersion, "unsupported version", "version: unsupported\nrules: []"},
		{config.ErrUnsupportedVersion, "missing version", "rules: []"},
	} {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			root := t.TempDir()
			path := filepath.Join(root, "input.yml")

			if err := os.WriteFile(path, []byte(tt.input), 0o600); err != nil {
				t.Fatal(err)
			}

			cfg, err := Load(root, path, LoadOptions{Raw: true, Metadata: nil})
			if err != nil {
				t.Fatalf("structurally valid YAML must load before semantic validation: %v", err)
			}

			if err := os.Remove(path); err != nil {
				t.Fatal(err)
			}

			if err := cfg.Validate(); !errors.Is(err, tt.failure) {
				t.Fatalf("Validate must check only loaded state: got %v, want %v", err, tt.failure)
			}
		})
	}
}

func TestValidateUsesCurrentModelWithoutIO(t *testing.T) {
	t.Parallel()
	root := t.TempDir()
	path := filepath.Join(root, "input.yml")

	if err := os.WriteFile(path, []byte("version: draft-01\nrules: [{for: ['.']}]"), 0o600); err != nil {
		t.Fatal(err)
	}

	cfg, err := Load(root, path, LoadOptions{Raw: true, Metadata: nil})
	if err != nil {
		t.Fatal(err)
	}

	if err := os.Remove(path); err != nil {
		t.Fatal(err)
	}

	if err := cfg.Validate(); err != nil {
		t.Fatal(err)
	}

	cfg.Rules[0].For = nil
	if err := cfg.Validate(); !errors.Is(err, config.ErrEmptySelector) {
		t.Fatalf("changed model was not validated: %v", err)
	}

	cfg.Rules[0].For = config.Patterns{"."}
	if err := cfg.Validate(); err != nil {
		t.Fatalf("validation unexpectedly reloaded the removed file: %v", err)
	}
}
