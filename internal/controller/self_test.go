package controller_test

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/merzzzl/golangarch-lint/internal/config"
	"github.com/merzzzl/golangarch-lint/internal/models"
)

func TestSelfMutations(t *testing.T) {
	t.Parallel()

	body, err := os.ReadFile(filepath.Join("..", "..", ".golangarch.yml"))
	if err != nil {
		t.Fatal(err)
	}

	for _, tt := range []struct{ name, file, source, check string }{
		{"import", "internal/helpers/foo.go", "package helpers\nimport \"example.com/forbidden\"\nfunc Foo(){}", "import-denied"},
		{"receiver", "internal/services/declarations/run.go", "package declarations\nfunc (*Repository) Run(){}", "func-decl-denied"},
		{"path", "internal/services/declarations/extra.go", "package declarations\nfunc unrelated() {}", "func-decl-denied"},
		{"var", "internal/models/value.go", "package models\nvar Value int", "var-decl-denied"},
		{"type", "internal/models/value.go", "package models\ntype Other int", "type-decl-denied"},
		{"models import", "internal/models/value.go", "package models\nimport _ \"github.com/merzzzl/golangarch-lint/internal/config\"", "import-denied"},
		{"config import", "internal/config/extra.go", "package config\nimport _ \"github.com/merzzzl/golangarch-lint/internal/helpers\"", "import-denied"},
		{"service import", "internal/services/declarations/extra.go", "package declarations\nimport _ \"github.com/merzzzl/golangarch-lint/internal/config\"", "import-denied"},
	} {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			root := t.TempDir()
			writeSource(t, root, ".golangarch.yml", string(body))
			writeSource(t, root, "go.mod", "module github.com/merzzzl/golangarch-lint\n")
			writeSource(t, root, tt.file, tt.source)

			cfg, err := config.Load(root, "")
			if err != nil {
				t.Fatal(err)
			}

			// This deliberately ill-typed fixture exercises source policy only.
			// Typed self-policy has separate, loadable fixtures below.
			cfg.AST = nil
			rep := new(models.Report)

			if err := New().Lint(root, cfg, rep); err != nil {
				t.Fatal(err)
			}

			for _, violation := range rep.Violations {
				if violation.Check == tt.check {
					return
				}
			}

			t.Fatalf("R01 missing %s: %+v", tt.check, rep.Violations)
		})
	}
}

func TestSelfFallbackAndClosedLayout(t *testing.T) {
	t.Parallel()

	body, err := os.ReadFile(filepath.Join("..", "..", ".golangarch.yml"))
	if err != nil {
		t.Fatal(err)
	}

	root := t.TempDir()
	writeSource(t, root, "go.mod", "module github.com/merzzzl/golangarch-lint\n")
	writeSource(t, root, ".golangarch.yml", string(body))
	writeSource(t, root, "internal/services/declarations/extra.go", "package declarations\nfunc extra() {}")

	cfg, err := config.Load(root, "")
	if err != nil {
		t.Fatal(err)
	}

	// This test exercises source fallback independently of typed layer checks.
	cfg.AST = nil
	rep := new(models.Report)

	if lintErr := New().Lint(root, cfg, rep); lintErr != nil || len(rep.Violations) != 0 {
		t.Fatalf("filename-bound fallback must allow extra.go/extra: %v %+v", lintErr, rep)
	}

	closed, err := loadConfig(t, []byte("version: draft-01\nrules: [{for: ['internal/services/declarations'], layout: []}]"))
	if err != nil {
		t.Fatal(err)
	}

	rep = new(models.Report)
	if err := New().Lint(root, closed, rep); err != nil {
		t.Fatal(err)
	}

	if len(rep.Violations) != 1 || rep.Violations[0].Check != "layout-unmatched" {
		t.Fatalf("explicit closed layout must deny the path: %+v", rep)
	}
}

func TestDocumentedConfigurations(t *testing.T) {
	t.Parallel()

	for _, file := range []string{
		"README.md", "docs/configuration.md", "docs/ast.md", "docs/for.md", "docs/layout.md", "docs/imports.md",
		"GOLANGARCH.md", "internal/services/templater/reference.md",
	} {
		data, err := os.ReadFile(filepath.Join("..", "..", file))
		if err != nil {
			t.Fatal(err)
		}

		chunks := strings.Split(string(data), "```yaml\n")
		for _, chunk := range chunks[1:] {
			body, _, _ := strings.Cut(chunk, "```")
			if !strings.HasPrefix(body, "version:") {
				if strings.HasPrefix(body, "layout:") || strings.HasPrefix(body, "imports:") {
					body = "rules:\n  - for: ['.']\n    " + strings.ReplaceAll(strings.TrimSuffix(body, "\n"), "\n", "\n    ") + "\n"
				}

				body = "version: draft-01\n" + body
			}

			if _, err := loadConfig(t, []byte(body)); err != nil {
				t.Fatalf("%s: %v", file, err)
			}
		}
	}
}

func TestServiceSharedGoXImports(t *testing.T) {
	t.Parallel()

	body, err := os.ReadFile(filepath.Join("..", "..", ".golangarch.yml"))
	if err != nil {
		t.Fatal(err)
	}

	for _, service := range []string{"astcheck", "declarations", "imports", "layout", "selection", "templater"} {
		t.Run(service, func(t *testing.T) {
			t.Parallel()
			root := t.TempDir()
			writeSource(t, root, ".golangarch.yml", string(body))
			writeSource(t, root, "go.mod", "module github.com/merzzzl/golangarch-lint\n")
			writeSource(t, root, "internal/services/"+service+"/package.go",
				"package "+service+"\nimport _ \"golang.org/x/example\"")

			cfg, err := config.Load(root, "")
			if err != nil {
				t.Fatal(err)
			}

			// The synthetic external import need not exist to test source permissions.
			cfg.AST = nil
			rep := new(models.Report)

			if err := New().Lint(root, cfg, rep); err != nil || len(rep.Violations) != 0 {
				t.Fatalf("shared golang.org/x permission: %v %+v", err, rep.Violations)
			}
		})
	}
}
