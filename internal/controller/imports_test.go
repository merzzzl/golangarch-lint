package controller_test

import (
	"testing"

	"github.com/merzzzl/golangarch-lint/internal/models"
)

func TestImportsEmptyForms(t *testing.T) {
	t.Parallel()

	for _, field := range []string{"", "imports:", "imports: null", "imports: []"} {
		root := t.TempDir()
		writeSource(t, root, "x.go", "package example\nimport (_ \"fmt\"; _ \"os\"; _ \"example.com/driver\")")

		cfg, err := loadConfig(t, []byte("version: draft-01\nrules:\n  - for: ['.']\n    "+field))
		if err != nil {
			t.Fatal(err)
		}

		rep := new(models.Report)
		if err := New().Lint(root, cfg, rep); err != nil || len(rep.Violations) != 1 || rep.Violations[0].Check != "import-denied" {
			t.Fatalf("%s: %v %+v", field, err, rep.Violations)
		}
	}
}
