package astcheck

import (
	"fmt"
	"go/token"
	"go/types"
	"path/filepath"

	"github.com/merzzzl/golangarch-lint/internal/models"
)

func snapshotPosition(s *snapshot, pos token.Pos) (path, position string) {
	location := s.fset.Position(pos)

	rel, err := filepath.Rel(s.root, location.Filename)
	if err != nil {
		rel = location.Filename
	}

	rel = filepath.ToSlash(rel)

	return rel, fmt.Sprintf("%s:%d:%d", rel, location.Line, location.Column)
}

func snapshotEmit(s *snapshot, caller string, pos token.Pos, check, severity, message string) {
	path, position := snapshotPosition(s, pos)

	index, ok := s.policy.members[caller]
	if !ok {
		return
	}

	key := position + "|" + check + "|" + message
	if s.seen[key] {
		return
	}

	s.seen[key] = true
	s.report.Violations = append(s.report.Violations, models.Violation{
		Severity: severity, Check: check, Rule: fmt.Sprintf("ast[%d]", index),
		Path: path, Pos: position, Message: message,
	})
}

func snapshotDependency(s *snapshot, caller, target string, pos token.Pos, kind, detail string) {
	if policyAllowed(s.policy, caller, target) {
		return
	}

	source, destination := s.policy.members[caller], s.policy.members[target]
	snapshotEmit(s, caller, pos, "ast-dependency-denied", "error", fmt.Sprintf(
		"%s: package %s (layer %s) depends on forbidden package %s (layer %s)%s",
		kind, caller, s.policy.rules[source].Name, target, s.policy.rules[destination].Name, detail,
	))
}

func snapshotCheckType(s *snapshot, caller string, pos token.Pos, typ types.Type, seen map[types.Type]bool) {
	if typ == nil || seen[typ] {
		return
	}

	seen[typ] = true
	visit := func(child types.Type) { snapshotCheckType(s, caller, pos, child, seen) }
	owner := func(object *types.TypeName) {
		if object.Pkg() != nil {
			snapshotDependency(s, caller, object.Pkg().Path(), pos, "type", "")
		}
	}

	switch t := typ.(type) {
	case *types.Named:
		owner(t.Obj())

		for t0 := range t.TypeArgs().Types() {
			visit(t0)
		}
	case *types.Alias:
		owner(t.Obj())
		visit(t.Rhs())
	case *types.Pointer:
		visit(t.Elem())
	case *types.Array:
		visit(t.Elem())
	case *types.Slice:
		visit(t.Elem())
	case *types.Map:
		visit(t.Key())
		visit(t.Elem())
	case *types.Chan:
		visit(t.Elem())
	case *types.Tuple:
		for v := range t.Variables() {
			visit(v.Type())
		}
	case *types.Signature:
		visit(t.Params())
		visit(t.Results())
	case *types.TypeParam:
		visit(t.Constraint())
	case *types.Union:
		for term := range t.Terms() {
			visit(term.Type())
		}
	case *types.Interface:
		for method := range t.ExplicitMethods() {
			visit(method.Type())
		}

		for etyp := range t.EmbeddedTypes() {
			visit(etyp)
		}
	case *types.Struct:
		for field := range t.Fields() {
			visit(field.Type())
		}
	default:
		// Basic and unsupported types have no additional named-package edges.
	}
}
