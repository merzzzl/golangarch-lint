package astcheck_test

import (
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"go/types"
	"slices"
	"strconv"
	"strings"
	"testing"

	"github.com/merzzzl/golangarch-lint/internal/services/astcheck"
	"golang.org/x/tools/go/callgraph"
	"golang.org/x/tools/go/callgraph/vta"
	"golang.org/x/tools/go/ssa"
	"golang.org/x/tools/go/ssa/ssautil"
)

func flowFixture(tb testing.TB, source string) (graph *callgraph.Graph, funcs map[*ssa.Function]bool, values map[string]ssa.Value) {
	tb.Helper()

	fset := token.NewFileSet()

	file, err := parser.ParseFile(fset, "flow.go", source, 0)
	if err != nil {
		tb.Fatal(err)
	}

	pkg, _, err := ssautil.BuildPackage(&types.Config{
		Context: nil, GoVersion: "", IgnoreFuncBodies: false, FakeImportC: false,
		Error: nil, Importer: nil, Sizes: nil, DisableUnusedImportCheck: false,
	}, fset, types.NewPackage("example.com/flow", "flow"),
		[]*ast.File{file}, ssa.InstantiateGenerics)
	if err != nil {
		tb.Fatal(err)
	}

	funcs = ssautil.AllFunctions(pkg.Prog)
	graph = vta.CallGraph(funcs, nil)
	values = map[string]ssa.Value{}

	for fn := range funcs {
		for _, block := range fn.Blocks {
			for _, instruction := range block.Instrs {
				if call, ok := instruction.(ssa.CallInstruction); ok && call.Common().IsInvoke() {
					values[fn.Name()] = call.Common().Value
				}
			}
		}
	}

	return graph, funcs, values
}

func flowResolveInvoke(t *testing.T, graph *callgraph.Graph, funcs map[*ssa.Function]bool, receiver ssa.Value) {
	t.Helper()

	if receiver == nil || receiver.Parent() == nil {
		t.Fatal("missing invoke implementation")
	}

	target := receiver.Parent()
	edges := 0

	for fn := range funcs {
		if fn.Name() != "Read" {
			continue
		}

		for _, block := range fn.Blocks {
			for _, instruction := range block.Instrs {
				call, ok := instruction.(ssa.CallInstruction)
				if ok && call.Common().IsInvoke() && call.Common().Method.Name() == "Forward" {
					callgraph.AddEdge(graph.CreateNode(fn), call, graph.CreateNode(target))

					edges++
				}
			}
		}
	}

	if edges != 1 {
		t.Fatalf("invoke edge control: got %d, want 1", edges)
	}
}

func TestFlowMemory(t *testing.T) {
	t.Parallel()

	graph, funcs, values := flowFixture(t, `package flow
type Action interface{ Run() }
type Store struct{}
func(Store) Run(){}
type Box struct{ Value Action }
type Alias = Box
type Other struct{ Value Action }
type Generic[T any] struct{ Value Action; Marker T }
func ExactKnown(){ p:=new(Action); *p=Store{}; (*p).Run() }
func ExactOpen(p *Action){ (*p).Run() }
func WriteKnown(p *Alias){ p.Value=Store{} }
func FieldKnown(p *Box){ p.Value.Run() }
func WriteOther(p *Other,a Action){ p.Value=a }
func FieldOpen(p *Other){ p.Value.Run() }
func WriteInt(p *Generic[int]){ p.Value=Store{} }
func GenericKnown(p *Generic[int]){ p.Value.Run() }
func WriteString(p *Generic[string],a Action){ p.Value=a }
func GenericOpen(p *Generic[string]){ p.Value.Run() }
func Pair(a Action)(Action,Action){ return Store{},a }
func First(a Action){ first,_:=Pair(a); first.Run() }
func Second(a Action){ _,second:=Pair(a); second.Run() }
`)

	for name, unknown := range map[string]bool{
		"ExactKnown": false, "ExactOpen": true, "FieldKnown": false,
		"FieldOpen": true, "GenericKnown": false, "GenericOpen": true,
		"First": false, "Second": true,
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			value, ok := values[name]
			if !ok {
				t.Fatal("missing interface call")
			}

			f := astcheck.NewFlowForTest(graph, funcs)
			if got := astcheck.FlowUnknownForTest(f, value); got != unknown {
				t.Fatalf("unknown = %v, want %v", got, unknown)
			}

			if reference := flowReference(graph, funcs, value); reference != unknown {
				t.Fatalf("original implementation unknown=%v, want %v", reference, unknown)
			}
		})
	}
}

func TestFlowCyclesAndOrder(t *testing.T) {
	t.Parallel()

	graph, funcs, values := flowFixture(t, `package flow
type Action interface{ Run() }
type Store struct{}
func(Store) Run(){}
func Known(b bool){ var a Action=Store{}; for b { a=knownA(a,b) }; a.Run() }
func knownA(a Action,b bool)Action{ if b { return knownB(a,b) }; return a }
func knownB(a Action,b bool)Action{ return knownA(a,b) }
func Open(seed Action,b bool){ a:=seed; for b { a=openA(a,b) }; a.Run() }
func openA(a Action,b bool)Action{ if b { return openB(a,b) }; return a }
func openB(a Action,b bool)Action{ return openA(a,b) }
func Partial(seed Action,b bool){ var a Action=Store{}; if b { a=seed }; a.Run() }
`)

	for _, order := range [][]string{{"Known", "Open", "Partial"}, {"Partial", "Open", "Known"}} {
		t.Run(strings.Join(order, "/"), func(t *testing.T) {
			t.Parallel()

			f := astcheck.NewFlowForTest(graph, funcs)

			for range 3 {
				for _, name := range order {
					value, ok := values[name]
					if !ok {
						t.Fatalf("missing call in %s", name)
					}

					want := name != "Known"
					if got := astcheck.FlowUnknownForTest(f, value); got != want {
						t.Fatalf("%s unknown=%v, want %v", name, got, want)
					}

					if reference := flowReference(graph, funcs, value); reference != want {
						t.Fatalf("original %s unknown=%v, want %v", name, reference, want)
					}
				}
			}
		})
	}
}

func TestFlowPreparedMemorySnapshot(t *testing.T) {
	t.Parallel()

	graph, funcs, values := flowFixture(t, `package flow
type Action interface{ Run() }
type Store struct{}
func(Store) Run(){}
type Box struct{ Value Action }
func Write(p *Box){ p.Value=Store{} }
func Read(p *Box){ p.Value.Run() }
func Exact(){ p:=new(Action); *p=Store{}; (*p).Run() }
func Factory()Action{ return Store{} }
func Result(){ Factory().Run() }
`)
	f := astcheck.NewFlowForTest(graph, funcs)
	instructions := 0

	// After preparation no query may rescan program instructions. Drain the
	// source blocks and count what was removed before making the first query.
	for fn := range funcs {
		for _, block := range fn.Blocks {
			instructions += len(block.Instrs)
			block.Instrs = nil
		}
	}

	if instructions == 0 {
		t.Fatal("empty instruction-scan control")
	}

	for range 100 {
		for _, name := range []string{"Read", "Exact", "Result"} {
			value, ok := values[name]
			if !ok || astcheck.FlowUnknownForTest(f, value) {
				t.Fatalf("prepared %s query rescanned drained instructions", name)
			}
		}
	}
}

func TestFlowMemoized(t *testing.T) {
	t.Parallel()

	graph, funcs, values := flowFixture(t, `package flow
type Action interface{ Run() }
func A(seed Action,b bool)Action{ if b { return B(seed,b) }; return seed }
func B(seed Action,b bool)Action{ return A(seed,b) }
func Read(seed Action,b bool){ A(seed,b).Run() }
`)
	f := astcheck.NewFlowForTest(graph, funcs)

	value, ok := values["Read"]
	if !ok || !astcheck.FlowUnknownForTest(f, value) {
		t.Fatal("cycle lost its open input")
	}

	count := astcheck.FlowNodeCountForTest(f)
	if count == 0 {
		t.Fatal("no graph nodes expanded")
	}

	for range 100 {
		if !astcheck.FlowUnknownForTest(f, value) || astcheck.FlowNodeCountForTest(f) != count {
			t.Fatal("repeated query lost unknown or expanded the completed graph again")
		}
	}
}

func TestFlowGraphOnlyResultTarget(t *testing.T) {
	t.Parallel()

	graph, funcs, values := flowFixture(t, `package flow
type Action interface{ Run() }
type Store struct{}
func(Store) Run(){}
func Factory()Action{ return Store{} }
func Read(){ Factory().Run() }
`)

	for fn := range funcs {
		if fn.Name() == "Factory" {
			delete(funcs, fn)
		}
	}

	value, ok := values["Read"]
	if !ok {
		t.Fatal("missing factory result")
	}

	reference := flowReference(graph, funcs, value)
	f := astcheck.NewFlowForTest(graph, funcs)

	if reference || astcheck.FlowUnknownForTest(f, value) {
		t.Fatal("graph target result must remain available outside the initial function set")
	}
}

func TestFlowMalformedInvokeDoesNotBecomeUnknown(t *testing.T) {
	t.Parallel()

	_, funcs, values := flowFixture(t, `package flow
type Action interface{ Run() }
func Read(a Action){ a.Run() }
`)

	value, ok := values["Read"]
	if !ok {
		t.Fatal("missing open parameter")
	}

	graph := callgraph.New(nil)
	callgraph.AddEdge(graph.Root, nil, graph.CreateNode(value.Parent()))
	f := astcheck.NewFlowForTest(graph, funcs)

	defer func() {
		if recover() == nil {
			t.Fatal("malformed callgraph must fail analysis, not become an unresolved warning")
		}
	}()

	astcheck.FlowUnknownForTest(f, value)
}

func TestFlowInvokesAndExternalResults(t *testing.T) {
	t.Parallel()

	for _, tt := range []struct {
		name, source, function string
		unknown                bool
	}{
		{"known invoke", `
type KnownRelay struct{}
func(KnownRelay) Forward(a Action)Action{ a.Run(); return a }
func Read(){ var r Relay=KnownRelay{}; r.Forward(Store{}) }`, "Forward", false},
		{"open invoke", `
type OpenRelay struct{}
func(OpenRelay) Forward(a Action)Action{ a.Run(); return a }
func Read(a Action){ var r Relay=OpenRelay{}; r.Forward(a) }`, "Forward", true},
		{"external result", `
func External()Action
func Read(){ External().Run() }`, "Read", true},
	} {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			graph, funcs, values := flowFixture(t, `package flow
type Action interface{ Run() }
type Store struct{}
func(Store) Run(){}
type Relay interface{ Forward(Action)Action }
`+tt.source)
			if tt.function == "Forward" {
				// This unit test supplies an explicitly resolved invoke edge;
				// full-program VTA resolution is covered by integration fixtures.
				graph = callgraph.New(nil)
				flowResolveInvoke(t, graph, funcs, values["Forward"])
			}

			f := astcheck.NewFlowForTest(graph, funcs)

			// Select the final Action.Run receiver, not the nested Relay invocation.
			var receiver ssa.Value

			for fn := range funcs {
				if fn.Name() != tt.function {
					continue
				}

				for _, block := range fn.Blocks {
					for _, instruction := range block.Instrs {
						call, ok := instruction.(ssa.CallInstruction)
						if ok && call.Common().IsInvoke() && call.Common().Method.Name() == "Run" {
							receiver = call.Common().Value
						}
					}
				}
			}

			if _, ok := values[tt.function]; !ok || receiver == nil {
				t.Fatal("missing call")
			}

			got := astcheck.FlowUnknownForTest(f, receiver)

			reference := flowReference(graph, funcs, receiver)
			if got != tt.unknown || got != reference {
				t.Fatalf("unknown=%v, want %v; reference=%v", got, tt.unknown, reference)
			}

			if astcheck.FlowUnknownForTest(f, nil) {
				t.Fatal("nil value changed unknown semantics")
			}
		})
	}
}

func BenchmarkFlowReads(b *testing.B) {
	for _, size := range []int{64, 512, 4096} {
		b.Run(strconv.Itoa(size), func(b *testing.B) {
			source := `package flow
type Action interface{ Run() }
type Store struct{}
func(Store) Run(){}
type Box struct{ Value Action }
type Noise struct{ Value Action }
func Write(p *Box){ p.Value=Store{} }
func Read(p *Box){ p.Value.Run() }
`

			var text strings.Builder

			text.WriteString(source)

			for i := range size {
				fmt.Fprintf(&text, "func Noise%d(p *Noise, a Action){ p.Value=a }\n", i)
			}

			graph, funcs, values := flowFixture(b, text.String())
			f := astcheck.NewFlowForTest(graph, funcs)

			value, ok := values["Read"]
			if !ok {
				b.Fatal("missing read")
			}

			b.ReportAllocs()
			b.ResetTimer()

			for b.Loop() {
				if astcheck.FlowUnknownForTest(f, value) {
					b.Fatal("known store became unknown")
				}
			}
		})
	}
}

func TestFlowSharedCycle(t *testing.T) {
	t.Parallel()

	graph, funcs, values := flowFixture(t, `package flow
type Action interface{ Run() }
type Store struct{}
func(Store) Run(){}
func A(seed Action,b bool)Action{ if b { return B(seed,b) }; return seed }
func B(seed Action,b bool)Action{ return A(seed,b) }
func ReadA(seed Action,b bool){ A(seed,b).Run() }
func ReadB(seed Action,b bool){ B(seed,b).Run() }
`)
	order := []string{"ReadA", "ReadB"}

	for range 2 {
		f := astcheck.NewFlowForTest(graph, funcs)

		for _, name := range order {
			value, ok := values[name]
			if !ok || !astcheck.FlowUnknownForTest(f, value) {
				t.Fatalf("shared cycle lost open input in %s", name)
			}
		}

		slices.Reverse(order)
	}
}
