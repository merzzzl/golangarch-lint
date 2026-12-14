package controller_test

import (
	"fmt"
	"path/filepath"
	"testing"

	"github.com/merzzzl/golangarch-lint/internal/config"
)

func loadConfig(t *testing.T, data []byte) (*config.Config, error) {
	t.Helper()
	root := t.TempDir()

	writeSource(t, root, ".golangarch.yml", string(data))

	cfg, err := config.Load(root, filepath.Join(root, ".golangarch.yml"), config.LoadOptions{Raw: true, Metadata: nil})
	if err != nil {
		return nil, fmt.Errorf("loading config fixture: %w", err)
	}

	if err := cfg.Validate(); err != nil {
		return nil, fmt.Errorf("validating config fixture: %w", err)
	}

	return cfg, nil
}
