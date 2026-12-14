package astcheck

import (
	"github.com/merzzzl/golangarch-lint/internal/models"
	"golang.org/x/tools/go/packages"
)

// ListedPackageForTest exposes only the go list decoding model to regression tests.
type ListedPackageForTest = listedPackage

func SetLoaderForTest(service *Service, load func(*packages.Config, ...string) ([]*packages.Package, error)) {
	service.load = load
}

func PolicyForTest(rules []models.ASTRule) (assign func(string, string) error, allowed func(string, string) bool) {
	p := &policy{rules: rules, members: map[string]int{}}

	return func(directory, pkg string) error { return policyAssign(p, directory, pkg) },
		func(caller, target string) bool { return policyAllowed(p, caller, target) }
}
