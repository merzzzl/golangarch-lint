package imports

import (
	"fmt"
	"slices"
	"strconv"

	"github.com/merzzzl/golangarch-lint/internal/helpers"
	"github.com/merzzzl/golangarch-lint/internal/models"
)

func (*Service) runChecks(input *models.ASTInput, sources *models.SourceSet[models.Layout, models.Patterns], rep *models.Report) {
	for rel, selected := range sources.Files {
		for _, imp := range input.Files[rel].Imports {
			name, _ := strconv.Unquote(imp.Path.Value) // Validated by go/parser.
			for _, rule := range selected.Imports {
				if isStdlibPackage(name) || slices.ContainsFunc(rule.Options, func(pattern string) bool {
					return helpers.GlobMatch(pattern, name)
				}) {
					continue
				}

				pos := input.Fset.Position(imp.Pos())
				rep.Violations = append(rep.Violations, models.Violation{
					Severity: "error", Check: "import-denied", Rule: rule.Path, Path: rel,
					Pos:     fmt.Sprintf("%s:%d:%d", rel, pos.Line, pos.Column),
					Message: fmt.Sprintf("import %q is not allowed by %s", name, rule.Path),
				})
			}
		}
	}
}
