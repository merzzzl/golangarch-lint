// Package selection selects source files and accumulates all matching policies.
package selection

import (
	"github.com/merzzzl/golangarch-lint/internal/models"
)

// Service selects files using configured package and layout selectors.
type Service struct {
	rules []models.PackageRule
}

// New constructs a source selector for the supplied rules.
func New(rules []models.PackageRule) *Service { return &Service{rules: rules} }

// Run selects project files and appends overlap diagnostics.
func (s *Service) Run(root string, rep *models.Report) (*models.SourceSet[models.Layout, models.Patterns], error) {
	return s.runChecks(root, rep)
}
