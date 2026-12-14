package astcheck_test

import (
	"testing"

	"github.com/merzzzl/golangarch-lint/internal/models"
	"github.com/merzzzl/golangarch-lint/internal/services/astcheck"
)

func TestPermissions(t *testing.T) {
	t.Parallel()

	const layerCapacity = 3

	rules := make([]models.ASTRule, 0, layerCapacity)
	rules = append(rules, []models.ASTRule{
		{Name: "A", For: models.Patterns{"a/**", "a"}, Depends: models.Patterns{"B"}},
		{Name: "B", For: models.Patterns{"b"}, Depends: nil},
	}...)

	assign, allowed := astcheck.PolicyForTest(rules)
	for _, directory := range []string{"a", "a/child", "b", "unassigned"} {
		if err := assign(directory, directory); err != nil {
			t.Fatal(err)
		}
	}

	for _, tt := range []struct {
		caller, target string
		ok             bool
	}{
		{"a", "a", true},
		{"a", "a/child", false},
		{"a", "b", true},
		{"b", "a", false},
		{"a", "unassigned", true},
		{"unassigned", "b", true},
		{"a", "fmt", true},
		{"a", "external.com/lib", true},
	} {
		if got := allowed(tt.caller, tt.target); got != tt.ok {
			t.Fatalf("%s -> %s: %v", tt.caller, tt.target, got)
		}
	}

	rules[0].Depends = append(rules[0].Depends, "A")

	if !allowed("a", "a/child") {
		t.Fatal("explicit self dependency must allow siblings")
	}

	rules = append(rules, models.ASTRule{Name: "C", For: models.Patterns{"a"}, Depends: nil})

	assign, _ = astcheck.PolicyForTest(rules)
	if err := assign("a", "a"); err == nil {
		t.Fatal("expected ambiguous membership error")
	}
}
