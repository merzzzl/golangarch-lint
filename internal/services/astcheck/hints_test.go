package astcheck_test

import (
	"go/format"
	"strings"
	"testing"
)

func TestHints(t *testing.T) {
	t.Parallel()

	prefix := "// Injected by the application.\n// golangarch:ast depends\n"
	for _, tt := range []struct {
		name, block, statement, depends string
		invalid, denied                 bool
		warnings                        int
	}{
		{"allowed", prefix + "// ${root}/repo\n", "s.Save()", "[repo]", false, false, 0},
		{"forbidden", prefix + "// ${root}/repo\n", "s.Save()", "[]", false, true, 0},
		{"same package", prefix + "// ${root}/a\n", "s.Save()", "[]", false, false, 0},
		{"following call", prefix + "// ${root}/repo\n", "s.Save(); s.Save()", "[repo]", false, false, 1},
		{"return", prefix + "// ${root}/repo\n", "return s.Save()", "[repo]", false, false, 0},
		{"assignment", prefix + "// ${root}/repo\n", "v := s.Save(); _ = v", "[repo]", false, false, 0},
		{"go", prefix + "// ${root}/repo\n", "go s.Save()", "[repo]", false, false, 0},
		{"defer", prefix + "// ${root}/repo\n", "defer s.Save()", "[repo]", false, false, 0},
		{"conversion", prefix + "// ${root}/repo\n", "v := int(s.Save()); _ = v", "[repo]", false, false, 0},
		{"no explanation", "// golangarch:ast depends\n// ${root}/repo\n", "s.Save()", "[repo]", true, false, 1},
		{"empty list", prefix, "s.Save()", "[repo]", true, false, 1},
		{"unknown package", prefix + "// ${root}/missing\n", "s.Save()", "[repo]", true, false, 1},
		{"glob", prefix + "// ${root}/repo/*\n", "s.Save()", "[repo]", true, false, 1},
		{"file", prefix + "// ${root}/repo/r.go\n", "s.Save()", "[repo]", true, false, 1},
		{"absolute", prefix + "// /repo\n", "s.Save()", "[repo]", true, false, 1},
		{"traversal", prefix + "// ${root}/../repo\n", "s.Save()", "[repo]", true, false, 1},
		{"placeholder", prefix + "// ${other}/repo\n", "s.Save()", "[repo]", true, false, 1},
		{"separated", prefix + "// ${root}/repo\n\n", "s.Save()", "[repo]", true, false, 1},
		{"intervening", prefix + "// ${root}/repo\n", "x := 1; _ = x; s.Save()", "[repo]", true, false, 1},
		{"multiple", prefix + "// ${root}/repo\n", "_, _ = s.Save(), s.Save()", "[repo]", true, false, 2},
		{"nested", prefix + "// ${root}/repo\n", "println(s.Save())", "[repo]", true, false, 1},
		{"declaration", prefix + "// ${root}/repo\n", "var v = s.Save(); _ = v", "[repo]", true, false, 1},
		{"conditional", prefix + "// ${root}/repo\n", "if true { s.Save() }", "[repo]", true, false, 1},
		{"unknown form", "// Reason\n// golangarch:ast allow\n// ${root}/repo\n", "s.Save()", "[repo]", true, false, 1},
	} {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			source := "package a\nimport \"example.com/fixture/contract\"\nfunc Run(s contract.Store) int {\n" + tt.block + tt.statement + "\nreturn 0\n}\n"

			formatted, err := format.Source([]byte(source))
			if err != nil {
				t.Fatal(err)
			}

			rep, err := astFixture(t, map[string]string{
				"a/a.go":               string(formatted),
				"contract/contract.go": "package contract; type Store interface{ Save() int }",
				"repo/repo.go":         "package repo; type Store struct{}; func(Store)Save()int{return 0}",
			}, "- {name: a, for: [a], depends: "+tt.depends+"}\n- {name: repo, for: [repo]}")
			if err != nil {
				t.Fatal(err)
			}

			if hasDiagnostic(rep, "ast-hint-invalid", "") != tt.invalid ||
				hasDiagnostic(rep, "ast-dependency-denied", "") != tt.denied {
				t.Fatalf("invalid=%v denied=%v: %+v", tt.invalid, tt.denied, rep.Violations)
			}

			warnings := 0

			for _, v := range rep.Violations {
				if v.Check == "ast-call-unresolved" {
					warnings++
				}
			}

			if warnings != tt.warnings {
				t.Fatalf("warnings=%d want %d: %+v", warnings, tt.warnings, rep.Violations)
			}
		})
	}
}

func TestHintCannotHideTarget(t *testing.T) {
	t.Parallel()

	rep, err := astFixture(t, map[string]string{
		"a/a.go": `package a
import ("example.com/fixture/contract"; "example.com/fixture/repo")
func Run(s contract.Store, b bool) {
 if b { s = repo.Store{} }
 // The application also injects the other backend.
 // golangarch:ast depends
 // ${root}/other
 s.Save()
}`,
		"contract/contract.go": "package contract; type Store interface{ Save() }",
		"repo/repo.go":         "package repo; type Store struct{}; func(Store)Save(){}",
		"other/other.go":       "package other",
	}, "- {name: a, for: [a], depends: [other]}\n- {name: repo, for: [repo]}\n- {name: other, for: [other]}")
	if err != nil {
		t.Fatal(err)
	}

	if !hasDiagnostic(rep, "ast-dependency-denied", "possible target") || hasDiagnostic(rep, "ast-call-unresolved", "") {
		t.Fatal(rep.Violations)
	}
}

func TestHintSameLayerRequiresSelf(t *testing.T) {
	t.Parallel()

	for _, depends := range []string{"[]", "[a]"} {
		rep, err := astFixture(t, map[string]string{
			"a/a.go": `package a
func Run(f func()) {
 // Injected sibling callback.
 // golangarch:ast depends
 // ${root}/a/child
 f()
}`,
			"a/child/c.go": "package child",
		}, "- {name: a, for: ['a/**'], depends: "+depends+"}")
		if err != nil {
			t.Fatal(err)
		}

		if hasDiagnostic(rep, "ast-dependency-denied", "") != (depends == "[]") {
			t.Fatal(rep.Violations)
		}

		for _, v := range rep.Violations {
			if !strings.Contains(v.Message, "manual call target") {
				t.Fatal(v)
			}
		}
	}
}

func TestExternalHintOnlyPackage(t *testing.T) {
	t.Parallel()

	rep, err := astFixture(t, map[string]string{
		"go.mod":             "module example.com/fixture\n\ngo 1.25.0\nrequire example.net/backend v0.0.0\nreplace example.net/backend => ./backend\n",
		"backend/go.mod":     "module example.net/backend\n\ngo 1.25.0\n",
		"backend/backend.go": "package backend",
		"a/a.go": `package a
func Run(f func()) {
 // Selected dynamically outside the import graph.
 // golangarch:ast depends
 // example.net/backend
 f()
}`,
	}, "- {name: a, for: [a]}")
	if err != nil || len(rep.Violations) != 0 {
		t.Fatalf("hint-only external package in single typed load: %v %+v", err, rep.Violations)
	}
}
