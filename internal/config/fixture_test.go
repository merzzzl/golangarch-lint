package config_test

import (
	"fmt"
	"os"
	"path/filepath"
	"testing"
)

func loadConfig(t *testing.T, data []byte) (*Config, error) {
	t.Helper()
	root := t.TempDir()
	path := filepath.Join(root, "input.yml")

	if err := os.WriteFile(path, data, 0o600); err != nil {
		return nil, fmt.Errorf("writing config fixture: %w", err)
	}

	cfg, err := Load(root, path, LoadOptions{Raw: true, Metadata: nil})
	if err != nil {
		return nil, fmt.Errorf("loading config fixture: %w", err)
	}

	if err := cfg.Validate(); err != nil {
		return nil, fmt.Errorf("validating config fixture: %w", err)
	}

	return cfg, nil
}
