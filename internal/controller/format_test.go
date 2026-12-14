package controller_test

import (
	"reflect"
	"testing"

	"github.com/merzzzl/golangarch-lint/internal/config"
	"github.com/merzzzl/golangarch-lint/internal/models"
)

func TestFormattedPolicyAndProvenance(t *testing.T) {
	t.Parallel()
	root := t.TempDir()
	writeSource(t, root, "go.mod", "module example.com/fixture\n")
	writeSource(t, root, "x.go", "package fixture\nimport (_ \"fmt\"; _ \"example.com/driver\")\nvar Allowed int\n")
	writeSource(t, root, ".golangarch.yml", `version: draft-01
layouts:
  base:
    - &file
      for: ['*.go']
      vars: [Allowed]
rules:
  - for: ['.']
    imports: []
    layout:
      - <<: *file
        vars: []
`)

	before, err := config.Load(root, "")
	if err != nil {
		t.Fatal(err)
	}

	old := new(models.Report)
	if lintErr := New().Lint(root, before, old); lintErr != nil {
		t.Fatal(lintErr)
	}

	if len(old.Violations) != 2 {
		t.Fatalf("expected forbidden import and explicit empty merge override: %+v", old)
	}

	for _, finding := range old.Violations {
		want := map[string]string{
			"import-denied":   "rules[0]",
			"var-decl-denied": "rules[0].layout[0]",
		}[finding.Check]
		if want == "" || finding.Rule != want || finding.Path != "x.go" {
			t.Fatalf("lost source provenance: %+v", finding)
		}
	}

	if _, formatErr := formatConfig(t, models.Invocation{Root: root, ConfigPath: ""}); formatErr != nil {
		t.Fatal(formatErr)
	}

	after, err := config.Load(root, "")
	if err != nil {
		t.Fatal(err)
	}

	formatted := new(models.Report)
	if err := New().Lint(root, after, formatted); err != nil {
		t.Fatal(err)
	}

	invocation := models.Invocation{Root: root, ConfigPath: ""}
	oldDocs, oldErr := New().Docs(before, invocation)
	newDocs, newErr := New().Docs(after, invocation)

	if !reflect.DeepEqual(old, formatted) || oldErr != nil || newErr != nil || oldDocs != newDocs {
		t.Fatalf("format changed findings/provenance or generated instructions:\n%+v\n%+v", old, formatted)
	}
}
