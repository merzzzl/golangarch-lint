package layout

import (
	"fmt"
	"path"

	"github.com/merzzzl/golangarch-lint/internal/models"
)

func (*Service) runChecks(input *models.ASTInput, sources *models.SourceSet[models.Layout, models.Patterns], rep *models.Report) {
	for rel, selection := range sources.Files {
		for _, address := range selection.Unmatched {
			rep.Violations = append(rep.Violations, models.Violation{
				Severity: "error", Check: "layout-unmatched", Rule: address, Path: rel, Pos: rel,
				Message: fmt.Sprintf("Go source path is not permitted by %s", address),
			})
		}

		file := input.Files[rel]

		dir := path.Dir(rel)
		if file.Name.Name == "main" || dir == "." || file.Name.Name == path.Base(dir) {
			continue
		}

		pos := input.Fset.Position(file.Name.Pos())
		rep.Violations = append(rep.Violations, models.Violation{
			Severity: "error", Check: "package-dir-binding", Path: rel, Rule: "",
			Pos:     fmt.Sprintf("%s:%d:%d", rel, pos.Line, pos.Column),
			Message: fmt.Sprintf("package %q does not match directory %q", file.Name.Name, dir),
		})
	}
}
