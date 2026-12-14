// Package layout checks file coverage and package-name bindings.
package layout

import (
	"github.com/merzzzl/golangarch-lint/internal/models"
)

// Service validates layout coverage and package names.
type Service struct{}

// New constructs a layout checker.
func New() *Service { return &Service{} }

// Run appends layout findings for the selected syntax trees.
func (s *Service) Run(input *models.ASTInput, sources *models.SourceSet[models.Layout, models.Patterns], rep *models.Report) {
	s.runChecks(input, sources, rep)
}
