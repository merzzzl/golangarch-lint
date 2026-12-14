package astcheck

import (
	"go/types"
	"strconv"
)

func (*Service) symbolsCheck(s *snapshot) {
	for _, pkg := range s.packages {
		caller := pkg.PkgPath
		if _, ok := s.policy.members[caller]; !ok {
			continue
		}

		for _, file := range pkg.Syntax {
			for _, spec := range file.Imports {
				target, _ := strconv.Unquote(spec.Path.Value)
				snapshotDependency(s, caller, target, spec.Pos(), "import", "")
			}
		}

		for identifier, object := range pkg.TypesInfo.Uses {
			if _, ok := object.(*types.PkgName); ok {
				continue
			}

			if owner := object.Pkg(); owner != nil {
				snapshotDependency(s, caller, owner.Path(), identifier.Pos(), "symbol", "")
			}

			snapshotCheckType(s, caller, identifier.Pos(), object.Type(), map[types.Type]bool{})
		}

		for expression, tv := range pkg.TypesInfo.Types {
			snapshotCheckType(s, caller, expression.Pos(), tv.Type, map[types.Type]bool{})
		}
	}
}
