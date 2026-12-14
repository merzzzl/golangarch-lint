package templater_test

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/merzzzl/golangarch-lint/internal/config"
	"github.com/merzzzl/golangarch-lint/internal/models"
	"github.com/merzzzl/golangarch-lint/internal/services/templater"
)

func New(t *testing.T, cfg *config.Config) *templater.Service {
	t.Helper()

	input := &models.Policy{
		Version: string(cfg.Version), Rules: make([]models.PackageRule, len(cfg.Rules)),
		AST: make([]models.ASTRule, len(cfg.AST)),
	}

	for i, rule := range cfg.Rules {
		input.Rules[i] = models.PackageRule{
			For: models.Patterns(rule.For), Exclude: models.Patterns(rule.Exclude),
			Imports: models.Patterns(rule.Imports), Layout: templaterLayouts(rule.Layout),
		}
	}

	for i, rule := range cfg.AST {
		input.AST[i] = models.ASTRule{Name: rule.Name, For: models.Patterns(rule.For), Depends: models.Patterns(rule.Depends)}
	}

	return templater.New(input)
}

func templaterLayouts(source *[]config.Layout) *[]models.Layout {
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
			Layout: templaterLayouts(node.Layout),
			Types:  (*models.Patterns)(node.Types), Vars: (*models.Patterns)(node.Vars),
			Consts: (*models.Patterns)(node.Consts), Funcs: (*models.Patterns)(node.Funcs),
		}
	}

	return &layouts
}

func TestSelfInstructionsGolden(t *testing.T) {
	t.Parallel()

	root := filepath.Join("..", "..", "..")

	cfg, err := config.Load(root, "")
	if err != nil {
		t.Fatal(err)
	}

	golden, err := os.ReadFile(filepath.Join(root, "GOLANGARCH.md"))
	if err != nil {
		t.Fatal(err)
	}

	if got := New(t, cfg).Run(); got != string(golden) {
		t.Fatal("T03: regenerate GOLANGARCH.md with the current configuration")
	}
}

func TestASTInstructions(t *testing.T) {
	t.Parallel()

	cfg, err := loadConfig(t, []byte("version: draft-01\nrules: []\nast: [{name: A, for: ['a/**'], depends: [A]}]"))
	if err != nil {
		t.Fatal(err)
	}

	got := New(t, cfg).Run()
	for _, text := range []string{"Layer `A`", "`A`", "self-dependency", "without a layer", "golangarch:ast depends", "never remove", "active GOOS", "operational errors", "Exact paths select only"} {
		if !strings.Contains(got, text) {
			t.Errorf("missing %q", text)
		}
	}

	if strings.Contains(got, "no type loading") {
		t.Fatal("enabled AST must not promise source-only analysis")
	}
}

func TestEquivalentInstructions(t *testing.T) {
	t.Parallel()

	forms := []string{
		"rules: [{for: ['.'], imports: [], layout: [{for: ['*.go'], funcs: ['${public_prefix}.*']}]}]",
		"layouts: {x: &x [{for: ['*.go'], funcs: ['${public_prefix}.*']}]}\nrules: [{for: ['.'], layout: *x}]",
		"rules: [{for: ['.'], imports: null, layout: [{for: ['*.go'], funcs: ['${public_prefix}.*']}]}]",
		"rules:\n  - for: ['.']\n    imports:\n    layout: [{for: ['*.go'], funcs: ['${public_prefix}.*']}]",
	}
	first := ""

	for _, form := range forms {
		cfg, err := loadConfig(t, []byte("version: draft-01\n"+form))
		if err != nil {
			t.Fatal(err)
		}

		got := New(t, cfg).Run()
		if first != "" && got != first {
			t.Fatal("T01 alias/shortcut mismatch")
		}

		first = got
		for _, text := range []string{"draft-01", "relative to", "Unlisted declaration", "Receiver.Method", "${public_prefix}", "fallback", "overlaps", "standard-library"} {
			if !strings.Contains(got, text) {
				t.Fatalf("T03 missing %q", text)
			}
		}

		for _, text := range []string{"must have receiver", "Each pattern must match at least one"} {
			if strings.Contains(got, text) {
				t.Fatalf("obsolete promise %q", text)
			}
		}
	}
}
