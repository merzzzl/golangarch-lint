package controller

import (
	"fmt"

	"github.com/merzzzl/golangarch-lint/internal/config"
	"github.com/merzzzl/golangarch-lint/internal/models"
	"github.com/merzzzl/golangarch-lint/internal/services/templater"
)

// Docs generates architecture guidance for the selected invocation.
func (*Controller) Docs(cfg *config.Config, invocation models.Invocation) (string, error) {
	command, err := docsCommand(invocation.Root, invocation.ConfigPath)
	if err != nil {
		return "", fmt.Errorf("building docs command: %w", err)
	}

	return templater.New(lintPolicy(cfg)).Run(command), nil
}
