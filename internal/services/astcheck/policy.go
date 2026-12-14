package astcheck

import (
	"fmt"
	"slices"

	"github.com/merzzzl/golangarch-lint/internal/helpers"
)

func policyAssign(p *policy, directory, pkg string) error {
	for i, rule := range p.rules {
		if !slices.ContainsFunc(rule.For, func(pattern string) bool { return helpers.GlobMatch(pattern, directory) }) {
			continue
		}

		if previous, ok := p.members[pkg]; ok && previous != i {
			return fmt.Errorf("ast[%d].for: %w: package %s belongs to both %q and %q", i, errMembership, directory, p.rules[previous].Name, rule.Name)
		}

		p.members[pkg] = i
	}

	return nil
}

func policyAllowed(p *policy, caller, target string) bool {
	source, sourceOK := p.members[caller]
	destination, destinationOK := p.members[target]

	return caller == target || !sourceOK || !destinationOK ||
		slices.Contains(p.rules[source].Depends, p.rules[destination].Name)
}
