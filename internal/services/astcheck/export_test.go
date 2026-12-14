package astcheck

import (
	"github.com/merzzzl/golangarch-lint/internal/models"
	"golang.org/x/tools/go/callgraph"
	"golang.org/x/tools/go/packages"
	"golang.org/x/tools/go/ssa"
)

// ListedPackageForTest exposes only the go list decoding model to regression tests.
type ListedPackageForTest = listedPackage

type FlowForTest = flow

func NewFlowForTest(graph *callgraph.Graph, funcs map[*ssa.Function]bool) *FlowForTest {
	return flowPrepare(graph, funcs)
}

func FlowUnknownForTest(f *FlowForTest, value ssa.Value) bool {
	return flowUnknown(f, value)
}

func FlowNodeCountForTest(f *FlowForTest) int { return len(f.nodes) }

func SetLoaderForTest(service *Service, load func(*packages.Config, ...string) ([]*packages.Package, error)) {
	service.load = load
}

func PolicyForTest(rules []models.ASTRule) (assign func(string, string) error, allowed func(string, string) bool) {
	p := &policy{rules: rules, members: map[string]int{}}

	return func(directory, pkg string) error { return policyAssign(p, directory, pkg) },
		func(caller, target string) bool { return policyAllowed(p, caller, target) }
}
