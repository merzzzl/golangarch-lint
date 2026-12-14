package controller

import (
	"fmt"
	"io/fs"
	"path/filepath"
	"strings"
)

// docsCommand is copyable from the project root, even for an external config.
func docsCommand(root, configPath string) (string, error) {
	if configPath == "" {
		return "golangarch-lint --docs .", nil
	}

	if strings.ContainsAny(configPath, "\r\n") {
		return "", fmt.Errorf("%w: configuration path cannot contain a newline", fs.ErrInvalid)
	}

	root, err := filepath.Abs(root)
	if err != nil {
		return "", fmt.Errorf("resolving docs root: %w", err)
	}

	filename, err := filepath.Abs(configPath)
	if err != nil {
		return "", fmt.Errorf("resolving docs config: %w", err)
	}

	rel, err := filepath.Rel(root, filename)
	if err != nil {
		return "", fmt.Errorf("relativizing docs config: %w", err)
	}

	quoted := "'" + strings.ReplaceAll(filepath.ToSlash(rel), "'", "'\"'\"'") + "'"

	return "golangarch-lint --docs --config " + quoted + " .", nil
}
