package astcheck

import (
	"go/ast"
	"go/parser"
	"go/token"
	"path/filepath"
	"slices"
	"strings"

	"golang.org/x/tools/go/packages"
)

func (*Service) hintsPatterns(listed []listedPackage, s *snapshot) []string {
	var patterns []string

	for _, pkg := range listed {
		if _, ok := s.policy.members[pkg.ImportPath]; !ok {
			continue
		}

		for _, name := range append(slices.Clone(pkg.GoFiles), pkg.CgoFiles...) {
			tree, _ := parser.ParseFile(token.NewFileSet(), filepath.Join(pkg.Dir, name), nil, parser.ParseComments)
			if tree == nil {
				continue
			}

			for _, group := range tree.Comments {
				marked := false
				for _, comment := range group.List {
					marked = marked || strings.Contains(comment.Text, "golangarch:ast")
				}

				if !marked {
					continue
				}

				hint := &hint{group: group, packages: nil, failure: ""}
				hintParse(hint, s.module)

				if hint.failure == "" {
					patterns = append(patterns, hint.packages...)
				}
			}
		}
	}

	return patterns
}

func (*Service) hintsBind(s *snapshot, loaded []*packages.Package) {
	available := map[string]bool{}

	packages.Visit(loaded, func(pkg *packages.Package) bool {
		available[pkg.PkgPath] = len(pkg.Errors) == 0 && pkg.Types != nil

		return true
	}, nil)

	s.hints = map[*ast.CallExpr]*hint{}
	for _, pkg := range s.packages {
		if _, ok := s.policy.members[pkg.PkgPath]; !ok {
			continue
		}

		for _, file := range pkg.Syntax {
			for _, group := range file.Comments {
				// CommentGroup.Text omits directive-looking lines, so inspect raw comments.
				marked := false
				for _, comment := range group.List {
					marked = marked || strings.Contains(comment.Text, "golangarch:ast")
				}

				if !marked {
					continue
				}

				hint := &hint{group: group, packages: nil, failure: ""}
				hintParse(hint, s.module)

				for _, target := range hint.packages {
					if !available[target] {
						hint.failure = "unknown or unavailable target package: " + target
					}
				}

				var statement ast.Stmt

				ast.Inspect(file, func(node ast.Node) bool {
					if candidate, ok := node.(ast.Stmt); ok &&
						s.fset.Position(candidate.Pos()).Line == s.fset.Position(group.End()).Line+1 &&
						candidate.Pos() > group.End() && (statement == nil || candidate.Pos() < statement.Pos()) {
						statement = candidate
					}

					return true
				})

				var calls []*ast.CallExpr

				switch statement.(type) {
				case *ast.ExprStmt, *ast.AssignStmt, *ast.ReturnStmt, *ast.GoStmt, *ast.DeferStmt:
					ast.Inspect(statement, func(node ast.Node) bool {
						if _, ok := node.(*ast.FuncLit); ok {
							return false
						}

						if call, ok := node.(*ast.CallExpr); ok && !pkg.TypesInfo.Types[call.Fun].IsType() {
							calls = append(calls, call)
						}

						return true
					})
				default:
					// Only the documented single-call statement forms may bind a hint.
				}

				if len(calls) != 1 {
					hint.failure = "hint must precede one call; split multiple calls into separate statements"
				}

				if hint.failure != "" {
					snapshotEmit(s, pkg.PkgPath, group.Pos(), "ast-hint-invalid", "error", hint.failure)
				} else {
					s.hints[calls[0]] = hint
					for _, target := range hint.packages {
						snapshotDependency(s, pkg.PkgPath, target, calls[0].Lparen, "manual call target", "")
					}
				}
			}
		}
	}
}
