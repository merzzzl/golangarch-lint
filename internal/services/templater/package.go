// Package templater generates architecture guidance from effective policies.
package templater

import (
	_ "embed"

	"github.com/merzzzl/golangarch-lint/internal/models"
)

// Service renders the embedded reference and configured architecture rules.
type Service struct {
	cfg *models.Policy
}

const (
	layoutHeadingDepth = 4
	maxHeadingDepth    = 6
)

//go:embed reference.md
var reference string

// New constructs an instruction generator.
func New(cfg *models.Policy) *Service {
	return &Service{cfg: cfg}
}

// Run generates Markdown with optional invocation metadata.
func (s *Service) Run(command ...string) string { return s.runGenerate(command...) }
