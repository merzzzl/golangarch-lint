package astcheck

import (
	"fmt"
	"go/ast"
	"go/token"

	"golang.org/x/tools/go/callgraph/vta"
	"golang.org/x/tools/go/packages"
	"golang.org/x/tools/go/ssa"
	"golang.org/x/tools/go/ssa/ssautil"
)

func (*Service) callsCheck(s *snapshot, loaded []*packages.Package) (failure error) {
	// Malformed SSA should be an operational error, never a successful report.
	defer func() {
		if recovered := recover(); recovered != nil {
			failure = fmt.Errorf("%w: %v", errCallAnalysis, recovered)
		}
	}()

	var wellTyped []*packages.Package

	for _, pkg := range loaded {
		if !pkg.IllTyped && pkg.Types != nil {
			wellTyped = append(wellTyped, pkg)
		}
	}

	program, _ := ssautil.AllPackages(wellTyped, ssa.InstantiateGenerics)
	program.Build()
	funcs := ssautil.AllFunctions(program)
	graph := vta.CallGraph(funcs, nil)
	flow := &flow{graph: graph, funcs: funcs}
	calls := map[token.Pos]*ast.CallExpr{}

	for _, pkg := range s.packages {
		for _, file := range pkg.Syntax {
			ast.Inspect(file, func(node ast.Node) bool {
				if call, ok := node.(*ast.CallExpr); ok {
					calls[call.Lparen] = call
				}

				return true
			})
		}
	}

	for fn := range funcs {
		if fn.Pkg == nil {
			continue
		}

		caller := fn.Pkg.Pkg.Path()
		if _, ok := s.policy.members[caller]; !ok {
			continue
		}

		node := graph.Nodes[fn]
		for _, block := range fn.Blocks {
			for _, instruction := range block.Instrs {
				site, ok := instruction.(ssa.CallInstruction)
				if !ok {
					continue
				}

				common := site.Common()
				call := calls[common.Pos()]
				// Skip synthetic init edges and compiler-generated wrapper calls.
				if call == nil {
					continue
				}

				if _, builtin := common.Value.(*ssa.Builtin); builtin {
					continue
				}

				targets := map[*ssa.Function]bool{}
				if direct := common.StaticCallee(); direct != nil {
					targets[direct] = true
				}

				if node != nil {
					for _, edge := range node.Out {
						if edge.Site == site {
							targets[edge.Callee.Func] = true
						}
					}
				}

				for target := range targets {
					pkg := target.Package()
					if object := target.Object(); object != nil && object.Pkg() != nil {
						snapshotDependency(s, caller, object.Pkg().Path(), common.Pos(), "call",
							" (possible target "+target.String()+")")
					} else if pkg != nil {
						snapshotDependency(s, caller, pkg.Pkg.Path(), common.Pos(), "call",
							" (possible target "+target.String()+")")
					}
				}

				if common.StaticCallee() == nil &&
					(len(targets) == 0 || flowUnknown(flow, common.Value, map[ssa.Value]bool{})) && s.hints[call] == nil {
					snapshotEmit(s, caller, common.Pos(), "ast-call-unresolved", "warning",
						fmt.Sprintf("package %s (layer %s): dynamic call target is unresolved",
							caller, s.policy.rules[s.policy.members[caller]].Name))
				}
			}
		}
	}

	return nil
}
