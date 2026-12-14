package controller_test

import (
	"go/ast"
	"go/parser"
	"go/token"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/merzzzl/golangarch-lint/internal/controller"
	"github.com/merzzzl/golangarch-lint/internal/models"
)

var New = controller.New

func TestPolicies(t *testing.T) {
	t.Parallel()

	for _, tt := range []struct {
		name, source, options string
		checks                []string
	}{
		{"D01/missing", "var a int", "", []string{"var-decl-denied"}},
		{"D01/null", "var a int", "vars: null", []string{"var-decl-denied"}},
		{"D01/empty", "var a int", "vars: []", []string{"var-decl-denied"}},
		{"D01/all", "var a int", "vars: ['*']", nil},
		{"D02/types", "type S struct{}; type I interface{ Run() }; type ID int; type A = ID; type G[T any] []T", "types: ['*']", nil},
		{"D02/grouped", "var a,b int; const (A=1; B=2)", "", []string{"var-decl-denied", "var-decl-denied", "const-decl-denied", "const-decl-denied"}},
		{"D03", "type S struct{ Field int }; type I interface{ Run() }; func Run(){ var local int; _=local }", "types: ['*']\nfuncs: [Run]", nil},
		{"D04/value", "func (Service) Run() {}", "funcs: ['Service.*']", nil},
		{"D04/pointer", "func (*Service) Run() {}", "funcs: ['Service.*']", nil},
		{"D04/generic", "func (*Service[T]) Run() {}", "funcs: ['Service.*']", nil},
		{"D04/generic-list", "func (*Service[A,B]) Run() {}", "funcs: ['Service.*']", nil},
		{"D04/other", "func (*Repository) Run() {}", "funcs: ['Service.*']", []string{"func-decl-denied"}},
		{"D05/public", "func (*Service) run() {}", "funcs: ['Service.[A-Z]*']", []string{"func-decl-denied"}},
		{"D05/whole", "func (*Service) run() {}", "funcs: ['[A-Z]*']", nil},
		{"D06", "func Policy() {}; func policyHelper() {}", "funcs: ['${public_prefix}', '${private_prefix}*']", nil},
		{"I06", "func Run(r interface{ Read() }) { r.Read(); missing(); _=len([]int{}) }", "funcs: ['*']", nil},
	} {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			root := t.TempDir()
			writeSource(t, root, "policy.go", "package example\n"+tt.source)

			body := "version: draft-01\nrules:\n  - for: ['.']\n    layout:\n      - for: ['*.go']\n"

			var bodySb44 strings.Builder

			for line := range strings.SplitSeq(tt.options, "\n") {
				if line != "" {
					bodySb44.WriteString("        " + line + "\n")
				}
			}

			body += bodySb44.String()

			cfg, err := loadConfig(t, []byte(body))
			if err != nil {
				t.Fatal(err)
			}

			rep := new(models.Report)
			if err := New().Lint(root, cfg, rep); err != nil {
				t.Fatal(err)
			}

			checks := make([]string, 0, len(rep.Violations))
			for _, v := range rep.Violations {
				checks = append(checks, v.Check)
			}

			slices.Sort(checks)
			want := slices.Clone(tt.checks)
			slices.Sort(want)

			if !slices.Equal(checks, want) {
				t.Fatalf("%v; want %v; %+v", checks, want, rep.Violations)
			}
		})
	}
}

func TestPipeline(t *testing.T) {
	t.Parallel()

	for _, tt := range []struct {
		name, rules string
		files       map[string]string
		checks      []string
		failure     bool
	}{
		{"P01", "rules: [{for: ['.']}]", map[string]string{"x.go": "package example\nfunc Run(){ missing() }"}, nil, false},
		{"P02", "rules: [{for: ['.']}]", map[string]string{"x.go": "this is not Go"}, nil, true},
		{"P03", "rules: [{for: ['.'], exclude: [x.go]}]", map[string]string{"x.go": "broken"}, nil, false},
		{"P03/unselected", "rules: [{for: [absent]}]", map[string]string{"x.go": "broken"}, nil, false},
		{"P03/nested", "rules: [{for: ['.'], layout: [{for: [mail], exclude: ['generated/**'], layout: [{for: ['**/*.go']}]}]}]", map[string]string{"mail/generated/x.go": "broken"}, nil, false},
		{"P04", "rules: [{for: ['.'], imports: []}]", map[string]string{"x_linux.go": "//go:build linux\n\npackage example\nimport \"example.com/driver\"", "x_windows.go": "//go:build windows\n\npackage example\nimport \"example.com/driver\""}, []string{"import-denied", "import-denied"}, false},
		{"S07", "rules: [{for: ['.'], layout: [{for: ['*.go'], funcs: ['*']}]}, {for: ['.'], layout: [{for: [x.go], funcs: [Other]}]}]", map[string]string{"x.go": "package example\nfunc Run(){}"}, []string{"rule-overlap", "func-decl-denied"}, false},
		{"L01", "rules: [{for: ['.'], layout: []}]", map[string]string{"x.go": "package example"}, []string{"layout-unmatched"}, false},
		{"L02", "rules: [{for: ['.'], layout: [{for: [absent.go]}]}]", nil, nil, false},
		{"L05", "rules: [{for: ['**']}]", map[string]string{"data/x.go": "package wrong"}, []string{"package-dir-binding"}, false},
		{"L05/main", "rules: [{for: ['**']}]", map[string]string{"data/x.go": "package main"}, nil, false},
		{"D07", "rules: [{for: ['.'], layout: [{for: ['*.go'], funcs: ['${public_prefix}']}]}]", map[string]string{"123.go": "package example\nfunc Run(){}"}, []string{"layout-prefix"}, false},
		{"I01/empty", "rules: [{for: ['.'], imports: []}]", map[string]string{"x.go": "package example\nimport \"example.com/driver\""}, []string{"import-denied"}, false},
		{"I01/allow", "rules: [{for: ['.'], imports: [example.com/driver]}]", map[string]string{"x.go": "package example\nimport alias \"example.com/driver\""}, nil, false},
		{"I01/missing", "rules: [{for: ['.']}]", map[string]string{"x.go": "package example\nimport \"example.com/driver\""}, []string{"import-denied"}, false},
		{"I01/null", "rules: [{for: ['.'], imports: null}]", map[string]string{"x.go": "package example\nimport \"example.com/driver\""}, []string{"import-denied"}, false},
		{"L01/independent", "rules: [{for: ['.'], layout: []}, {for: ['.']}]", map[string]string{"x.go": "package example"}, []string{"layout-unmatched", "rule-overlap"}, false},
		{"I02/stdlib", "rules: [{for: ['.'], imports: []}]", map[string]string{"x.go": "package example\nimport \"fmt\""}, nil, false},
		{"I02/nonempty-stdlib", "rules: [{for: ['.'], imports: [example.com/driver]}]", map[string]string{"x.go": "package example\nimport \"fmt\""}, nil, false},
		{"I02/domainless", "rules: [{for: ['.'], imports: []}]", map[string]string{"x.go": "package example\nimport \"company/store\""}, nil, false},
		{"I04", "rules: [{for: ['.'], imports: []}]", map[string]string{"x.go": "package example", "other.go": "package example\nimport \"example.com/driver\""}, []string{"import-denied"}, false},
		{"I04/blank-dot", "rules: [{for: ['.'], imports: []}]", map[string]string{"x.go": "package example\nimport (_ \"example.com/blank\"; . \"example.com/dot\")"}, []string{"import-denied", "import-denied"}, false},
		{"I05", "rules: [{for: ['.'], imports: [example.com/driver]}, {for: ['.'], imports: []}]", map[string]string{"x.go": "package example\nimport \"example.com/driver\""}, []string{"rule-overlap", "import-denied"}, false},
		{"V06", "rules: []", nil, nil, false},
	} {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			root := t.TempDir()
			for name, source := range tt.files {
				writeSource(t, root, name, source)
			}

			cfg, err := loadConfig(t, []byte("version: draft-01\n"+tt.rules))
			if err != nil {
				t.Fatal(err)
			}

			rep := new(models.Report)

			err = New().Lint(root, cfg, rep)
			if (err != nil) != tt.failure {
				t.Fatalf("error %v; want failure %v", err, tt.failure)
			}

			if tt.failure {
				return
			}

			var checks []string
			for _, v := range rep.Violations {
				checks = append(checks, v.Check)
			}

			slices.Sort(checks)
			want := slices.Clone(tt.checks)
			slices.Sort(want)

			if !slices.Equal(checks, want) {
				t.Fatalf("%v; want %v; %+v", checks, want, rep.Violations)
			}
		})
	}
}

func TestDeclarationDefaults(t *testing.T) {
	t.Parallel()

	for _, kind := range []struct{ field, source, check string }{
		{"types", "type Value int", "type-decl-denied"},
		{"vars", "var Value int", "var-decl-denied"},
		{"consts", "const Value = 1", "const-decl-denied"},
		{"funcs", "func Value(){}", "func-decl-denied"},
	} {
		for _, form := range []string{"missing", "null", "[]", "['*']"} {
			t.Run(kind.field+"/"+form, func(t *testing.T) {
				t.Parallel()
				root := t.TempDir()
				writeSource(t, root, "x.go", "package example\n"+kind.source)

				body := "version: draft-01\nrules:\n  - for: ['.']\n    layout:\n      - for: ['*.go']\n"
				if form != "missing" {
					body += "        " + kind.field + ": " + form + "\n"
				}

				cfg, err := loadConfig(t, []byte(body))
				if err != nil {
					t.Fatal(err)
				}

				report := new(models.Report)
				if err := New().Lint(root, cfg, report); err != nil {
					t.Fatal(err)
				}

				if form == "['*']" {
					if len(report.Violations) != 0 {
						t.Fatal(report.Violations)
					}
				} else if len(report.Violations) != 1 || report.Violations[0].Check != kind.check {
					t.Fatalf("D01 %s %s: %+v", kind.field, form, report.Violations)
				}
			})
		}
	}
}

func TestParseOnce(t *testing.T) {
	t.Parallel()
	root := t.TempDir()
	writeSource(t, root, "x.go", "package example")

	cfg, err := loadConfig(t, []byte("version: draft-01\nrules: [{for: ['.']}, {for: ['.']}]"))
	if err != nil {
		t.Fatal(err)
	}

	ctrl := New()
	calls := 0

	controller.SetParserForTest(ctrl, func(fset *token.FileSet, filename string, src any, mode parser.Mode) (*ast.File, error) {
		calls++

		return parser.ParseFile(fset, filename, src, mode)
	})

	if err := ctrl.Lint(root, cfg, new(models.Report)); err != nil || calls != 1 {
		t.Fatalf("P06: calls=%d error=%v", calls, err)
	}
}

func writeSource(t *testing.T, root, name, contents string) {
	t.Helper()

	directory, err := os.OpenRoot(root)
	if err != nil {
		t.Fatal(err)
	}

	t.Cleanup(func() {
		if err := directory.Close(); err != nil {
			t.Error(err)
		}
	})

	if err := directory.MkdirAll(filepath.Dir(name), 0o700); err != nil {
		t.Fatal(err)
	}

	if err := directory.WriteFile(name, []byte(contents), 0o600); err != nil {
		t.Fatal(err)
	}
}

func TestIndependentASTPipeline(t *testing.T) {
	t.Parallel()

	for _, rules := range []string{"[]", "[{for: [a], exclude: ['*']}]"} {
		root := t.TempDir()
		writeSource(t, root, "go.mod", "module example.com/fixture\n\ngo 1.25.0\n")
		writeSource(t, root, "a/a.go", "package a; func Run(f func()){ f() }")

		cfg, err := loadConfig(t, []byte("version: draft-01\nrules: "+rules+"\nast: [{name: a, for: [a]}]"))
		if err != nil {
			t.Fatal(err)
		}

		rep := new(models.Report)
		if err := New().Lint(root, cfg, rep); err != nil || len(rep.Violations) != 1 || rep.Violations[0].Check != "ast-call-unresolved" {
			t.Fatalf("independent typed selection: %v %+v", err, rep.Violations)
		}

		writeSource(t, root, "a/a.go", "package a; func Run(){ missing() }")

		if err := New().Lint(root, cfg, new(models.Report)); err == nil {
			t.Fatal("source exclusion must not hide AST type errors")
		}
	}
}

func TestIndependentDependencyPolicies(t *testing.T) {
	t.Parallel()

	for _, tt := range []struct {
		imports, depends, want string
	}{
		{"['example.com/fixture/b']", "[]", "ast-dependency-denied"},
		{"[]", "[b]", "import-denied"},
	} {
		root := t.TempDir()
		writeSource(t, root, "go.mod", "module example.com/fixture\n\ngo 1.25.0\n")
		writeSource(t, root, "a/a.go", "package a; import _ \"example.com/fixture/b\"")
		writeSource(t, root, "b/b.go", "package b")

		cfg, err := loadConfig(t, []byte("version: draft-01\nrules: [{for: [a], imports: "+tt.imports+
			"}]\nast: [{name: a, for: [a], depends: "+tt.depends+"}, {name: b, for: [b]}]"))
		if err != nil {
			t.Fatal(err)
		}

		rep := new(models.Report)
		if err := New().Lint(root, cfg, rep); err != nil || len(rep.Violations) != 1 || rep.Violations[0].Check != tt.want {
			t.Fatalf("dependency policies: %v %+v", err, rep.Violations)
		}
	}
}
