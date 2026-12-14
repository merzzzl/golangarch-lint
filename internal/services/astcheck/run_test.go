package astcheck_test

import (
	"encoding/json"
	"fmt"
	"maps"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/merzzzl/golangarch-lint/internal/models"
	"github.com/merzzzl/golangarch-lint/internal/services/astcheck"
	"golang.org/x/tools/go/packages"
)

var New = astcheck.New

func TestGoListJSONKeys(t *testing.T) {
	t.Parallel()

	for _, input := range []string{
		`{"Dir":"/fixture","ImportPath":"example.com/fixture","GoFiles":["a.go"],"CgoFiles":["c.go"],"Module":{"Path":"example.com/fixture"}}`,
		`{"dir":"/fixture","importPath":"example.com/fixture","goFiles":["a.go"],"cgoFiles":["c.go"],"module":{"path":"example.com/fixture"}}`,
	} {
		var got astcheck.ListedPackageForTest
		if err := json.Unmarshal([]byte(input), &got); err != nil {
			t.Fatal(err)
		}

		if got.Dir != "/fixture" || got.ImportPath != "example.com/fixture" ||
			len(got.GoFiles) != 1 || got.GoFiles[0] != "a.go" ||
			len(got.CgoFiles) != 1 || got.CgoFiles[0] != "c.go" ||
			got.Module == nil || got.Module.Path != "example.com/fixture" {
			t.Fatalf("lost external go list fields: %+v", got)
		}
	}
}

func TestNoLoader(t *testing.T) {
	t.Parallel()

	for _, rules := range [][]models.ASTRule{nil, {}, {{Name: "A", For: models.Patterns{"absent"}, Depends: nil}}} {
		service := New(rules)

		astcheck.SetLoaderForTest(service, func(*packages.Config, ...string) ([]*packages.Package, error) {
			t.Fatal("unexpected typed load")

			return nil, nil
		})

		if err := service.Run(t.TempDir(), new(models.Report)); err != nil {
			t.Fatal(err)
		}
	}
}

func astFixture(t *testing.T, files map[string]string, policy string) (*models.Report, error) {
	t.Helper()
	root := t.TempDir()

	files = copyFiles(files)
	if files["go.mod"] == "" {
		files["go.mod"] = "module example.com/fixture\n\ngo 1.25.0\n"
	}

	for name, content := range files {
		filename := filepath.Join(root, name)
		if err := os.MkdirAll(filepath.Dir(filename), 0o700); err != nil {
			t.Fatal(err)
		}

		if err := os.WriteFile(filename, []byte(content), 0o600); err != nil {
			t.Fatal(err)
		}
	}

	cfg, err := loadConfig(t, []byte("version: draft-01\nrules: []\nast:\n"+policy))
	if err != nil {
		t.Fatal(err)
	}

	rep := new(models.Report)
	rules := make([]models.ASTRule, len(cfg.AST))

	for i, rule := range cfg.AST {
		rules[i] = models.ASTRule{Name: rule.Name, For: models.Patterns(rule.For), Depends: models.Patterns(rule.Depends)}
	}

	service := New(rules)
	load := packages.Load
	loads := 0

	astcheck.SetLoaderForTest(service, func(cfg *packages.Config, patterns ...string) ([]*packages.Package, error) {
		loads++

		return load(cfg, patterns...)
	})
	err = service.Run(root, rep)

	if loads > 1 {
		t.Fatalf("repeated typed load: %d", loads)
	}

	if err != nil {
		return rep, fmt.Errorf("checking fixture: %w", err)
	}

	return rep, nil
}

func copyFiles(files map[string]string) map[string]string {
	return maps.Clone(files)
}

func hasDiagnostic(rep *models.Report, check, part string) bool {
	for _, v := range rep.Violations {
		if v.Check == check && strings.Contains(v.Message, part) {
			return true
		}
	}

	return false
}

func TestConcreteCalls(t *testing.T) {
	t.Parallel()

	files := map[string]string{
		"contract/contract.go": "package contract; type Store interface{ Save() }",
		"repo/repo.go":         "package repo; type Store struct{}; func (Store) Save(){}",
		"other/other.go":       "package other; type Store struct{}; func (Store) Save(){}",
		"usecase/usecase.go": `package usecase
import "example.com/fixture/contract"
type Service struct{ store contract.Store }
func New(s contract.Store)*Service { return &Service{store:s} }
func (s *Service) Run(){ s.store.Save() }
`,
		"wire/wire.go": `package wire
import ("example.com/fixture/usecase"; "example.com/fixture/repo"; "example.com/fixture/other")
func Wire(){ usecase.New(repo.Store{}).Run() }
func Unrelated() other.Store { return other.Store{} }
`,
	}

	for _, tt := range []struct {
		name, depends string
		denied        bool
	}{
		{"forbidden interface implementation", "[contract]", true},
		{"distinct flow excludes unused implementer", "[contract, repo]", false},
	} {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			rep, err := astFixture(t, files, fmt.Sprintf(
				"- {name: usecase, for: [usecase], depends: %s}\n- {name: contract, for: [contract]}\n- {name: repo, for: [repo]}\n- {name: other, for: [other]}", tt.depends,
			))
			if err != nil {
				t.Fatal(err)
			}

			if got := hasDiagnostic(rep, "ast-dependency-denied", "(layer repo)"); got != tt.denied {
				t.Fatalf("repo denied=%v; want %v: %+v", got, tt.denied, rep.Violations)
			}

			if hasDiagnostic(rep, "ast-dependency-denied", "(layer other)") {
				t.Fatalf("unrelated implementer is not a call target: %+v", rep.Violations)
			}

			if hasDiagnostic(rep, "ast-call-unresolved", "") {
				t.Fatalf("known constructor flow should resolve: %+v", rep.Violations)
			}

			if !tt.denied && len(rep.Violations) != 0 {
				t.Fatal(rep.Violations)
			}
		})
	}
}

func TestOpenAndPartialTargets(t *testing.T) {
	t.Parallel()

	for _, source := range []string{
		"func Run(s contract.Store) { s.Save() }",
		"func Run(s contract.Store, b bool) { if b { s = repo.Store{} }; s.Save() }",
		"func Run(f func()) { f() }",
	} {
		t.Run(source, func(t *testing.T) {
			t.Parallel()

			imports := ""
			if strings.Contains(source, "contract.") {
				imports += `import "example.com/fixture/contract";`
			}

			if strings.Contains(source, "repo.") {
				imports += `import "example.com/fixture/repo";`
			}

			rep, err := astFixture(t, map[string]string{
				"a/a.go":               "package a;" + imports + source,
				"contract/contract.go": "package contract; type Store interface{ Save() }",
				"repo/repo.go":         "package repo; type Store struct{}; func(Store)Save(){}",
			}, "- {name: a, for: [a], depends: [contract]}\n- {name: contract, for: [contract]}\n- {name: repo, for: [repo]}")
			if err != nil {
				t.Fatal(err)
			}

			if !hasDiagnostic(rep, "ast-call-unresolved", "") {
				t.Fatalf("expected unknown warning: %+v", rep.Violations)
			}

			if strings.Contains(source, "repo.") && !hasDiagnostic(rep, "ast-dependency-denied", "possible target") {
				t.Fatalf("partial unknown must not erase known forbidden target: %+v", rep.Violations)
			}
		})
	}
}

func TestImmediateEdges(t *testing.T) {
	t.Parallel()

	rep, err := astFixture(t, map[string]string{
		"a/a.go": `package a; import "example.com/fixture/c"; func Run(){ c.Run() }`,
		"c/c.go": `package c; import "example.com/fixture/b"; func Run(){ b.Run() }`,
		"b/b.go": `package b; func Run(){}`,
	}, "- {name: a, for: [a], depends: [c]}\n- {name: c, for: [c], depends: [b]}\n- {name: b, for: [b]}")
	if err != nil || len(rep.Violations) != 0 {
		t.Fatalf("ordinary intermediary edges: %v %+v", err, rep.Violations)
	}
}

func TestSymbols(t *testing.T) {
	t.Parallel()

	rep, err := astFixture(t, map[string]string{
		"b/b.go": `package b
type Item struct{}
type Generic[T any] struct{ Value T }
var Value Item
const Number = 1
func Run(){}
func(Item) Save(){}
`,
		"bridge/bridge.go": `package bridge
import "example.com/fixture/b"
type Alias = b.Item
func New() b.Item { return b.Item{} }
type Public struct{ private b.Item }
func PublicValue() Public { return Public{} }
`,
		"a/a.go": `package a
import ("example.com/fixture/b"; "example.com/fixture/bridge")
var _ = b.Value
const _ = b.Number
var _ = b.Run
var _ = b.Item.Save
var _ b.Generic[bridge.Alias]
var _ bridge.Alias
func Run(){ _ = bridge.New(); _ = bridge.PublicValue() }
`,
	}, "- {name: a, for: [a], depends: [bridge]}\n- {name: b, for: [b]}\n- {name: bridge, for: [bridge], depends: [b]}")
	if err != nil {
		t.Fatal(err)
	}

	for _, kind := range []string{"import:", "symbol:", "type:"} {
		if !hasDiagnostic(rep, "ast-dependency-denied", kind) {
			t.Fatalf("missing %s: %+v", kind, rep.Violations)
		}
	}

	for _, v := range rep.Violations {
		if v.Rule != "ast[0]" || v.Path != "a/a.go" || !strings.HasPrefix(v.Pos, "a/a.go:") {
			t.Fatalf("provenance: %+v", v)
		}
	}
}

func TestBuildAndLoading(t *testing.T) {
	t.Setenv("GOOS", "linux")
	t.Setenv("GOARCH", "amd64")
	t.Setenv("GOFLAGS", "-tags=custom")

	rep, err := astFixture(t, map[string]string{
		"a/a.go":         "package a; func Run(){}",
		"a/a_test.go":    "package a; invalid test source",
		"a/x_windows.go": "package a; invalid windows source",
		"a/x.go":         "//go:build !custom\n\npackage a; invalid inactive tag",
		"a/tag.go":       "//go:build custom\n\npackage a; func Tagged(){}",
	}, "- {name: a, for: [a]}")
	if err != nil || len(rep.Violations) != 0 {
		t.Fatalf("build boundaries: %v %+v", err, rep.Violations)
	}

	_, err = astFixture(t, map[string]string{"a/a.go": "package a; func Run(){ missing() }"}, "- {name: a, for: [a]}")
	if err == nil || !strings.Contains(err.Error(), "loading AST packages") {
		t.Fatalf("missing operational type error: %v", err)
	}

	_, err = astFixture(t, map[string]string{"a/a.go": `package a; import _ "missing.example/not-installed"`}, "- {name: a, for: [a]}")
	if err == nil {
		t.Fatal("missing dependency should fail")
	}
}

func TestFunctionValuesAndGenerics(t *testing.T) {
	t.Parallel()

	for _, injected := range []string{"repo.Run", "repo.Store{}.Save", "repo.Generic[int]"} {
		t.Run(injected, func(t *testing.T) {
			t.Parallel()

			rep, err := astFixture(t, map[string]string{
				"a/a.go": "package a; func Run(f func()){ f() }",
				"repo/repo.go": `package repo; type Store struct{}
func(Store)Save(){}; func Run(){}; func Generic[T any](){}`,
				"wire/wire.go": `package wire
import ("example.com/fixture/a"; "example.com/fixture/repo")
func Wire(){ a.Run(` + injected + `) }`,
			}, "- {name: a, for: [a]}\n- {name: repo, for: [repo]}")
			if err != nil {
				t.Fatal(err)
			}

			if !hasDiagnostic(rep, "ast-dependency-denied", "possible target") {
				t.Fatalf("function target not detected: %+v", rep.Violations)
			}
		})
	}
}

func TestMultipleImplementations(t *testing.T) {
	t.Parallel()

	rep, err := astFixture(t, map[string]string{
		"a/a.go":               "package a; import \"example.com/fixture/contract\"; func Run(s contract.Store){ s.Save() }",
		"contract/contract.go": "package contract; type Store interface{ Save() }",
		"repo/repo.go":         "package repo; type Store struct{}; func(Store)Save(){}",
		"other/other.go":       "package other; type Store struct{}; func(Store)Save(){}",
		"wire/wire.go": `package wire
import ("example.com/fixture/a"; "example.com/fixture/repo"; "example.com/fixture/other"; "example.com/fixture/contract")
func Select(b bool) contract.Store { if b { return repo.Store{} }; return other.Store{} }
func Wire(b bool){ a.Run(Select(b)) }`,
	}, "- {name: a, for: [a], depends: [repo]}\n- {name: repo, for: [repo]}\n- {name: other, for: [other]}")
	if err != nil || !hasDiagnostic(rep, "ast-dependency-denied", "(layer other)") {
		t.Fatalf("several targets: %v %+v", err, rep.Violations)
	}
}

func TestTypesDoNotInspectHiddenImplementation(t *testing.T) {
	t.Parallel()

	rep, err := astFixture(t, map[string]string{
		"b/b.go": "package b; type Item struct{}",
		"bridge/bridge.go": `package bridge; import "example.com/fixture/b"
type Public struct{ private b.Item }; func New() Public { return Public{} }`,
		"a/a.go": `package a; import "example.com/fixture/bridge"
func Run(){ _ = bridge.New() }`,
	}, "- {name: a, for: [a], depends: [bridge]}\n- {name: b, for: [b]}\n- {name: bridge, for: [bridge], depends: [b]}")
	if err != nil || len(rep.Violations) != 0 {
		t.Fatalf("hidden implementation must not become transitive type use: %v %+v", err, rep.Violations)
	}
}

func TestASTImportForms(t *testing.T) {
	t.Parallel()

	for _, spec := range []struct{ imp, body string }{
		{`_ "example.com/fixture/b"`, ""},
		{`. "example.com/fixture/b"`, "var _ = Number"},
		{`alias "example.com/fixture/b"`, "var _ = alias.Number"},
	} {
		rep, err := astFixture(t, map[string]string{
			"a/a.go": "package a; import " + spec.imp + "; " + spec.body,
			"b/b.go": "package b; const Number = 1",
		}, "- {name: a, for: [a]}\n- {name: b, for: [b]}")
		if err != nil || !hasDiagnostic(rep, "ast-dependency-denied", "import:") {
			t.Fatalf("AST import %s: %v %+v", spec.imp, err, rep.Violations)
		}
	}
}

func TestStandardLibraryContext(t *testing.T) {
	t.Parallel()

	rep, err := astFixture(t, map[string]string{
		"a/a.go": `package a; import "fmt"; func Run(){ fmt.Println("hello") }`,
	}, "- {name: a, for: [a]}")
	if err != nil || len(rep.Violations) != 0 {
		t.Fatalf("stdlib typed context: %v %+v", err, rep.Violations)
	}
}

func TestClosureTargetsAreImmediate(t *testing.T) {
	t.Parallel()

	rep, err := astFixture(t, map[string]string{
		"a/a.go": "package a; func Run(f func()){ f() }",
		"b/b.go": "package b; func Run(){}",
		"wire/wire.go": `package wire
import ("example.com/fixture/a"; "example.com/fixture/b")
func Wire(){ a.Run(func(){ b.Run() }) }`,
	}, "- {name: a, for: [a], depends: [wire]}\n- {name: wire, for: [wire], depends: [a, b]}\n- {name: b, for: [b]}")
	if err != nil || len(rep.Violations) != 0 {
		t.Fatalf("closure target should be wire, not transitive b: %v %+v", err, rep.Violations)
	}
}
