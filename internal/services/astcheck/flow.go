package astcheck

import (
	"slices"

	"golang.org/x/tools/go/callgraph"
	"golang.org/x/tools/go/ssa"
	"golang.org/x/tools/go/types/typeutil"
)

func flowPrepare(graph *callgraph.Graph, funcs map[*ssa.Function]bool) *flow {
	f := &flow{
		graph: graph, stores: map[ssa.Value][]ssa.Value{}, fields: typeutil.Map{},
		results: map[*ssa.Function][][]ssa.Value{}, targets: map[ssa.CallInstruction][]*ssa.Function{},
		nodes: map[flowValue]*flowNode{},
	}

	for fn := range funcs {
		flowIndexFunction(f, fn, funcs)
	}

	for _, node := range graph.Nodes {
		if _, indexed := funcs[node.Func]; !indexed && node.Func != nil {
			// VTA may create wrapper targets after AllFunctions. Their returns
			// were followed by the original algorithm, but not their stores.
			flowIndexFunction(f, node.Func, funcs)
		}

		for _, edge := range node.Out {
			if edge.Site != nil {
				f.targets[edge.Site] = append(f.targets[edge.Site], edge.Callee.Func)
			}
		}
	}

	return f
}

func flowIndexFunction(f *flow, fn *ssa.Function, funcs map[*ssa.Function]bool) {
	if len(fn.Blocks) == 0 {
		return
	}

	results := make([][]ssa.Value, fn.Signature.Results().Len())
	f.results[fn] = results
	_, memory := funcs[fn]

	for _, block := range fn.Blocks {
		for _, instruction := range block.Instrs {
			switch instruction := instruction.(type) {
			case *ssa.Store:
				if memory {
					flowIndexStore(f, instruction)
				}
			case *ssa.Return:
				for i, value := range instruction.Results {
					results[i] = append(results[i], value)
				}
			default:
				// Other instructions do not define memory or result inputs.
			}
		}
	}
}

func flowIndexStore(f *flow, store *ssa.Store) {
	f.stores[store.Addr] = append(f.stores[store.Addr], store.Val)
	if field, ok := store.Addr.(*ssa.FieldAddr); ok {
		fields, found := f.fields.At(field.X.Type()).(map[int][]ssa.Value)
		if !found {
			fields = map[int][]ssa.Value{}
			f.fields.Set(field.X.Type(), fields)
		}

		fields[field.Field] = append(fields[field.Field], store.Val)
	}
}

func flowStores(f *flow, address ssa.Value) []ssa.Value {
	if field, ok := address.(*ssa.FieldAddr); ok {
		fields, found := f.fields.At(field.X.Type()).(map[int][]ssa.Value)
		if !found {
			return nil
		}

		return fields[field.Field]
	}

	return f.stores[address]
}

// Unknown is an OR over immutable SSA dependencies. Expand each reachable value
// once, then propagate open inputs backwards to a fixed point, including cycles.
func flowUnknown(f *flow, value ssa.Value) bool {
	if value == nil {
		return false
	}

	root := flowValue{value: value, result: 0}
	if node := f.nodes[root]; node != nil {
		return node.unknown
	}

	f.nodes[root] = &flowNode{users: nil, expanded: false, unknown: false}
	pending := []flowValue{root}

	var unknown []*flowNode

	for len(pending) > 0 {
		key := pending[len(pending)-1]
		pending = pending[:len(pending)-1]
		node := f.nodes[key]

		if node.expanded {
			continue
		}

		node.expanded = true
		inputs, open := flowInputs(f, key)

		if open {
			node.unknown = true
			unknown = append(unknown, node)

			continue
		}

		for _, input := range inputs {
			if input.value == nil {
				continue
			}

			child := f.nodes[input]
			if child == nil {
				child = &flowNode{users: nil, expanded: false, unknown: false}
				f.nodes[input] = child
			}

			child.users = append(child.users, node)
			if child.unknown && !node.unknown {
				node.unknown = true
				unknown = append(unknown, node)
			}

			if !child.expanded {
				pending = append(pending, input)
			}
		}
	}

	for i := 0; i < len(unknown); i++ {
		for _, user := range unknown[i].users {
			if !user.unknown {
				user.unknown = true
				unknown = append(unknown, user)
			}
		}
	}

	return f.nodes[root].unknown
}

func flowInputs(f *flow, key flowValue) ([]flowValue, bool) {
	var values []ssa.Value

	switch v := key.value.(type) {
	case *ssa.Function, *ssa.MakeClosure, *ssa.MakeInterface, *ssa.Const:
		return nil, false
	case *ssa.Parameter:
		return flowParameterInputs(f, v)
	case *ssa.Phi:
		values = v.Edges
	case *ssa.ChangeInterface:
		values = []ssa.Value{v.X}
	case *ssa.ChangeType:
		values = []ssa.Value{v.X}
	case *ssa.Convert:
		values = []ssa.Value{v.X}
	case *ssa.TypeAssert:
		values = []ssa.Value{v.X}
	case *ssa.Extract:
		if call, ok := v.Tuple.(*ssa.Call); ok {
			return []flowValue{{value: call, result: v.Index}}, false
		}

		values = []ssa.Value{v.Tuple}
	case *ssa.Call:
		return flowResultInputs(f, v, key.result)
	case *ssa.UnOp:
		values = flowStores(f, v.X)
		if len(values) == 0 {
			return nil, true
		}
	default:
		return nil, true
	}

	inputs := make([]flowValue, 0, len(values))
	for _, value := range values {
		inputs = append(inputs, flowValue{value: value, result: 0})
	}

	return inputs, false
}

func flowParameterInputs(f *flow, value *ssa.Parameter) ([]flowValue, bool) {
	node := f.graph.Nodes[value.Parent()]
	if node == nil || len(node.In) == 0 {
		return nil, true
	}

	index := slices.Index(value.Parent().Params, value)
	if index < 0 {
		return nil, true
	}

	inputs := make([]flowValue, 0, len(node.In))
	for _, edge := range node.In {
		// Malformed sites must still fail through callsCheck's recovery.
		call := edge.Site.Common()
		if call.IsInvoke() {
			if index == 0 {
				inputs = append(inputs, flowValue{value: call.Value, result: 0})

				continue
			}
		}

		argument := index
		if call.IsInvoke() {
			argument--
		}

		if argument >= len(call.Args) {
			return nil, true
		}

		inputs = append(inputs, flowValue{value: call.Args[argument], result: 0})
	}

	return inputs, false
}

func flowResultInputs(f *flow, call *ssa.Call, index int) ([]flowValue, bool) {
	targets := f.targets[call]
	if len(targets) == 0 {
		return nil, true
	}

	var inputs []flowValue

	for _, target := range targets {
		results, ok := f.results[target]
		if !ok {
			return nil, true
		}

		if index < len(results) {
			for _, value := range results[index] {
				inputs = append(inputs, flowValue{value: value, result: 0})
			}
		}
	}

	return inputs, false
}
