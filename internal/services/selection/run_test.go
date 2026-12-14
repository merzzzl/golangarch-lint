package selection_test

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/merzzzl/golangarch-lint/internal/config"
	"github.com/merzzzl/golangarch-lint/internal/models"
	"github.com/merzzzl/golangarch-lint/internal/services/selection"
)

func New(t *testing.T, rules []config.Rule) *selection.Service {
	t.Helper()

	input := make([]models.PackageRule, len(rules))
	for i, rule := range rules {
		input[i] = models.PackageRule{
			For: models.Patterns(rule.For), Exclude: models.Patterns(rule.Exclude),
			Imports: models.Patterns(rule.Imports), Layout: selectionLayouts(rule.Layout),
		}
	}

	return selection.New(input)
}

func selectionLayouts(source *[]config.Layout) *[]models.Layout {
	if source == nil {
		return nil
	}

	var layouts []models.Layout
	if *source != nil {
		layouts = make([]models.Layout, len(*source))
	}

	for i, node := range *source {
		layouts[i] = models.Layout{
			For: models.Patterns(node.For), Exclude: models.Patterns(node.Exclude),
			Layout: selectionLayouts(node.Layout),
			Types:  (*models.Patterns)(node.Types), Vars: (*models.Patterns)(node.Vars),
			Consts: (*models.Patterns)(node.Consts), Funcs: (*models.Patterns)(node.Funcs),
		}
	}

	return &layouts
}

func TestSelection(t *testing.T) {
	t.Parallel()

	for _, tt := range []struct {
		name, rules                           string
		files                                 []string
		selected, leaves, unmatched, warnings int
	}{
		{"V06", "rules: [{for: [absent]}]", []string{"a.go"}, 0, 0, 0, 0},
		{"S01/package", "rules: [{for: ['.']}]", []string{"a.go", "b.go"}, 2, 0, 0, 0},
		{"S02", "rules: [{for: [a, b], exclude: ['generated/**']}]", []string{"a/x.go", "a/generated/x.go", "b/x.go", "b/generated/x.go"}, 2, 0, 0, 0},
		{"S03/file", "rules: [{for: [a], exclude: [x.go]}]", []string{"a/x.go"}, 0, 0, 0, 0},
		{"S03/leaf", "rules: [{for: [a], layout: [{for: ['*.go'], exclude: [x.go], funcs: ['*']}]}]", []string{"a/x.go", "a/y.go"}, 1, 1, 0, 0},
		{"S04/nested", "rules: [{for: ['.'], layout: [{for: [mail], exclude: ['generated/**'], layout: [{for: ['**/*.go']}]}]}]", []string{"mail/generated/x.go"}, 0, 0, 0, 0},
		{"S04", "rules: [{for: [a], exclude: [nested]}, {for: [a/nested]}]", []string{"a/nested/x.go"}, 1, 0, 0, 0},
		{"S05", "rules: [{for: ['*'], layout: []}, {for: ['.']}]", []string{"a.go"}, 1, 0, 0, 0},
		{"S06", "rules: [{for: ['**']}, {for: ['.']}]", []string{"a.go"}, 1, 0, 0, 1},
		{"S08", "rules: [{for: ['**', '.']}]", []string{"a.go"}, 1, 0, 0, 0},
		{"S09/fallbacks", "rules: [{for: ['*']}, {for: ['*']}]", []string{"a/x.go"}, 1, 0, 0, 1},
		{"S09/mixed", "rules: [{for: ['*', '.']}, {for: ['*'], layout: []}]", []string{"a.go"}, 1, 0, 0, 0},
		{"S10", "rules: [{for: [a], exclude: [x.go]}, {for: ['*']}]", []string{"a/x.go"}, 1, 0, 0, 0},
		{"S11", "rules: [{for: [mail], layout: [{for: ['*'], funcs: ['*']}]}]", []string{"mail/run.go"}, 1, 1, 0, 0},
		{"S12", "rules: [{for: ['a*']}, {for: ['*b']}]", []string{"x.go"}, 0, 0, 0, 0},
		{"L01", "rules: [{for: ['.'], layout: [{for: [run.go]}]}]", []string{"other.go", "nested/run.go"}, 1, 0, 1, 0},
		{"package/exact", "rules: [{for: [a]}]", []string{"a/x.go", "a/nested/y.go"}, 1, 0, 0, 0},
		{"package/recursive", "rules: [{for: ['a/**'], layout: [{for: ['*.go']}]}]", []string{"a/x.go", "a/nested/y.go"}, 2, 2, 0, 0},
		{"package/container", "rules: [{for: [a]}]", []string{"a/nested/y.go"}, 0, 0, 0, 0},
		{"package/layout-no-expansion", "rules: [{for: [a], layout: [{for: [nested], layout: [{for: ['*.go']}]}]}]", []string{"a/x.go", "a/nested/y.go"}, 1, 0, 1, 0},
		{"L02", "rules: [{for: ['.'], layout: [{for: [absent.go]}]}]", nil, 0, 0, 0, 0},
		{"L04", "layouts: {x: &x [{for: [run.go], funcs: ['*']}]}\nrules: [{for: [a, b], layout: *x}]", []string{"a/run.go", "b/run.go"}, 2, 2, 0, 0},
		{"G03", "rules: [{for: ['.'], layout: [{for: ['*']}, {for: ['**/*.go']}, {for: ['*.go']}]}]", []string{"a.go"}, 1, 2, 0, 1},
	} {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			root := t.TempDir()
			for _, name := range tt.files {
				filename := filepath.Join(root, name)
				if err := os.MkdirAll(filepath.Dir(filename), 0o700); err != nil {
					t.Fatal(err)
				}

				if err := os.WriteFile(filename, []byte("package example"), 0o600); err != nil {
					t.Fatal(err)
				}
			}

			cfg, err := loadConfig(t, []byte("version: draft-01\n"+tt.rules))
			if err != nil {
				t.Fatal(err)
			}

			rep := new(models.Report)

			got, err := New(t, cfg.Rules).Run(root, rep)
			if err != nil {
				t.Fatal(err)
			}

			leaves, unmatched := 0, 0
			for _, selected := range got.Files {
				leaves += len(selected.Layouts)
				unmatched += len(selected.Unmatched)
			}

			if len(got.Files) != tt.selected || leaves != tt.leaves || unmatched != tt.unmatched || len(rep.Violations) != tt.warnings {
				t.Fatalf("files=%d leaves=%d unmatched=%d warnings=%d; want %+v", len(got.Files), leaves, unmatched, len(rep.Violations), tt)
			}
		})
	}
}

func TestScanBoundaries(t *testing.T) {
	t.Parallel()

	root := t.TempDir()
	for _, name := range []string{"a.go", "a_test.go", ".hidden.go", ".hidden/a.go", "empty/README.md"} {
		filename := filepath.Join(root, name)
		if err := os.MkdirAll(filepath.Dir(filename), 0o700); err != nil {
			t.Fatal(err)
		}

		if err := os.WriteFile(filename, nil, 0o600); err != nil {
			t.Fatal(err)
		}
	}

	if err := os.Symlink(root, filepath.Join(root, "loop")); err != nil {
		t.Fatal(err)
	}

	cfg, err := loadConfig(t, []byte("version: draft-01\nrules: [{for: ['**']}]"))
	if err != nil {
		t.Fatal(err)
	}

	got, err := New(t, cfg.Rules).Run(root, new(models.Report))
	if err != nil || len(got.Files) != 1 {
		t.Fatalf("%v %v", got, err)
	}
}
