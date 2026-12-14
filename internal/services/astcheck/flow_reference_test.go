package astcheck_test

import (
	"go/types"
	"slices"

	"golang.org/x/tools/go/callgraph"
	"golang.org/x/tools/go/ssa"
)

// flowReference preserves the pre-optimization algorithm as a
// differential oracle for small fixtures, never for production analysis.
func flowReference(graph *callgraph.Graph, funcs map[*ssa.Function]bool, value ssa.Value) bool {
	return flowReferenceUnknown(graph, funcs, value, map[ssa.Value]bool{})
}

func flowReferenceUnknown(graph *callgraph.Graph, funcs map[*ssa.Function]bool, value ssa.Value, visiting map[ssa.Value]bool) bool {
	if value == nil || visiting[value] {
		return false
	}

	visiting[value] = true
	defer delete(visiting, value)

	recur := func(v ssa.Value) bool { return flowReferenceUnknown(graph, funcs, v, visiting) }
	switch v := value.(type) {
	case *ssa.Function, *ssa.MakeClosure, *ssa.MakeInterface, *ssa.Const:
		return false
	case *ssa.Parameter:
		node := graph.Nodes[v.Parent()]
		if node == nil || len(node.In) == 0 {
			return true
		}

		index := slices.Index(v.Parent().Params, v)

		for _, edge := range node.In {
			args := edge.Site.Common().Args
			if edge.Site.Common().IsInvoke() {
				args = append([]ssa.Value{edge.Site.Common().Value}, args...)
			}

			if index < 0 || index >= len(args) || recur(args[index]) {
				return true
			}
		}

		return false
	case *ssa.Phi:
		return slices.ContainsFunc(v.Edges, recur)
	case *ssa.ChangeInterface:
		return recur(v.X)
	case *ssa.ChangeType:
		return recur(v.X)
	case *ssa.Convert:
		return recur(v.X)
	case *ssa.TypeAssert:
		return recur(v.X)
	case *ssa.Extract:
		if call, ok := v.Tuple.(*ssa.Call); ok {
			return flowReferenceResult(graph, funcs, call, v.Index, visiting)
		}

		return recur(v.Tuple)
	case *ssa.Call:
		return flowReferenceResult(graph, funcs, v, 0, visiting)
	case *ssa.UnOp:
		found := false

		for fn := range funcs {
			for _, block := range fn.Blocks {
				for _, instruction := range block.Instrs {
					store, ok := instruction.(*ssa.Store)
					if !ok {
						continue
					}

					same := store.Addr == v.X
					read, readField := v.X.(*ssa.FieldAddr)

					write, writeField := store.Addr.(*ssa.FieldAddr)
					if readField && writeField {
						same = read.Field == write.Field && types.Identical(read.X.Type(), write.X.Type())
					}

					if same {
						found = true

						if recur(store.Val) {
							return true
						}
					}
				}
			}
		}

		return !found
	}

	return true
}

func flowReferenceResult(graph *callgraph.Graph, funcs map[*ssa.Function]bool, call *ssa.Call, index int, visiting map[ssa.Value]bool) bool {
	parent := graph.Nodes[call.Parent()]
	if parent == nil {
		return true
	}

	found := false

	for _, edge := range parent.Out {
		if edge.Site != call {
			continue
		}

		found = true

		if len(edge.Callee.Func.Blocks) == 0 {
			return true
		}

		for _, block := range edge.Callee.Func.Blocks {
			for _, instruction := range block.Instrs {
				ret, ok := instruction.(*ssa.Return)
				if ok && index < len(ret.Results) && flowReferenceUnknown(graph, funcs, ret.Results[index], visiting) {
					return true
				}
			}
		}
	}

	return !found
}
