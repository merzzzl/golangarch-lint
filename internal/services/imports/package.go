// Package imports checks explicit import permissions.
package imports

import (
	"github.com/merzzzl/golangarch-lint/internal/models"
)

// Service validates imports against every matching allowlist.
type Service struct{}

// New constructs an import checker.
func New() *Service { return &Service{} }

// Run appends import findings for the selected syntax trees.
func (s *Service) Run(input *models.ASTInput, sources *models.SourceSet[models.Layout, models.Patterns], rep *models.Report) {
	s.runChecks(input, sources, rep)
}
