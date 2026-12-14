// Package declarations checks top-level declaration permissions.
package declarations

import (
	"github.com/merzzzl/golangarch-lint/internal/models"
)

// Service validates declarations against every matching layout policy.
type Service struct{}

// New constructs a declaration checker.
func New() *Service { return &Service{} }

// Run appends declaration findings for the selected syntax trees.
func (s *Service) Run(input *models.ASTInput, sources *models.SourceSet[models.Layout, models.Patterns], rep *models.Report) {
	s.runChecks(input, sources, rep)
}
