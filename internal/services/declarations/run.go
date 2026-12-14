package declarations

import (
	"fmt"
	"go/ast"
	"go/token"
	"strings"

	"github.com/merzzzl/golangarch-lint/internal/helpers"
	"github.com/merzzzl/golangarch-lint/internal/models"
)

func (s *Service) runChecks(input *models.ASTInput, sources *models.SourceSet[models.Layout, models.Patterns], rep *models.Report) {
	for rel, selection := range sources.Files {
		for _, rule := range selection.Layouts {
			lists := map[string][]string{}
			valid := true

			for i, list := range []*models.Patterns{rule.Options.Types, rule.Options.Vars, rule.Options.Consts, rule.Options.Funcs} {
				kind := []string{"type", "var", "const", "func"}[i]

				if list == nil {
					continue
				}

				for _, pattern := range *list {
					expanded, err := expandPrefix(pattern, rel)
					if err != nil {
						rep.Violations = append(rep.Violations, models.Violation{
							Severity: "error", Check: "layout-prefix", Rule: rule.Path, Path: rel, Pos: rel,
							Message: fmt.Sprintf("%s: %v", rule.Path, err),
						})
						valid = false

						break
					}

					lists[kind] = append(lists[kind], expanded)
				}
			}

			if valid {
				s.runCheckFile(input, rel, rule.Path, lists, rep)
			}
		}
	}
}

func (s *Service) runCheckFile(input *models.ASTInput, rel, address string, lists map[string][]string, rep *models.Report) {
	for _, decl := range input.Files[rel].Decls {
		switch d := decl.(type) {
		case *ast.FuncDecl:
			name := d.Name.Name
			if d.Recv != nil {
				name = receiverName(d.Recv.List[0].Type) + "." + name
			}

			s.runCheckName(input, rel, address, "func", name, d.Name.Pos(), lists["func"], rep)
		case *ast.GenDecl:
			for _, spec := range d.Specs {
				switch v := spec.(type) {
				case *ast.TypeSpec:
					s.runCheckName(input, rel, address, "type", v.Name.Name, v.Name.Pos(), lists["type"], rep)
				case *ast.ValueSpec:
					kind := "var"
					if d.Tok == token.CONST {
						kind = "const"
					}

					for _, name := range v.Names {
						s.runCheckName(input, rel, address, kind, name.Name, name.Pos(), lists[kind], rep)
					}
				default:
					// Import specs are checked by the independent imports service.
				}
			}
		default:
			// Only functions and grouped declarations are checked.
		}
	}
}

func (*Service) runCheckName(input *models.ASTInput, rel, address, kind, name string, position token.Pos, allow []string, rep *models.Report) {
	for _, pattern := range allow {
		if helpers.GlobMatch(pattern, name) {
			return
		}
	}

	pos := input.Fset.Position(position)
	rep.Violations = append(rep.Violations, models.Violation{
		Severity: "error", Check: kind + "-decl-denied", Rule: address, Path: rel,
		Pos:     fmt.Sprintf("%s:%d:%d", rel, pos.Line, pos.Column),
		Message: fmt.Sprintf("%s %q is not allowed by %s (allowed: %s)", kind, name, address, strings.Join(allow, ", ")),
	})
}
