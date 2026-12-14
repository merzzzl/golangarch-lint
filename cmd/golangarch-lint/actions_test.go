package main

import (
	"bytes"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

func TestHelpDoesNotLoadConfiguration(t *testing.T) {
	t.Parallel()

	for _, args := range [][]string{nil, {"--help"}, {"--docs", "--help"}, {"--lint=false"}, {"lint"}} {
		var out, errs bytes.Buffer
		if code := run(args, &out, &errs); code != 0 || !strings.Contains(out.String(), "Usage:") || errs.Len() != 0 {
			t.Fatalf("%v: %d %s %s", args, code, &out, &errs)
		}
	}

	for _, args := range [][]string{{"--json"}, {"--help", "--wrong"}, {"--report", "json"}, {"--format=json"}} {
		var out, errs bytes.Buffer
		if code := run(args, &out, &errs); code != 2 || !strings.Contains(errs.String(), "Usage:") {
			t.Fatalf("%v: %d %s %s", args, code, &out, &errs)
		}
	}
}

func TestActionCombinations(t *testing.T) {
	t.Parallel()

	for mask := 1; mask < 8; mask++ {
		root := cliProject(t, "version: draft-01\nrules: [{for: ['.']}]\n", "package example")
		args := []string{}
		// Reverse order, with repeats, to test canonical ordering and deduplication.
		if mask&4 != 0 {
			args = append(args, "--lint", "--lint")
		}

		if mask&2 != 0 {
			args = append(args, "--docs", "--docs")
		}

		if mask&1 != 0 {
			args = append(args, "--format", "--format")
		}

		args = append(args, root)

		var out, errs bytes.Buffer
		if code := run(args, &out, &errs); code != 0 {
			t.Fatalf("%v: %d %s %s", args, code, &out, &errs)
		}

		text := out.String()
		if strings.Count(text, "Configuration formatted at") != mask&1 ||
			strings.Count(text, "GOLANGARCH.md generated at") != (mask>>1)&1 ||
			strings.Count(text, "0 error(s), 0 warning(s)") != (mask>>2)&1 {
			t.Fatalf("selected actions: mask=%d: %s", mask, text)
		}

		if mask == 7 && (strings.Index(text, "Configuration formatted") >= strings.Index(text, "GOLANGARCH.md generated") ||
			strings.Index(text, "GOLANGARCH.md generated") >= strings.Index(text, "0 error(s)")) {
			t.Fatal("actions were not ordered")
		}

		source, _ := os.ReadFile(filepath.Join(root, ".golangarch.yml"))
		if bytes.Contains(source, []byte("agent guidance")) {
			t.Fatal("format must not add managed guidance")
		}

		if bytes.Contains(source, []byte("version: 'draft-01'")) != (mask&1 != 0) {
			t.Fatal("format selection was not respected")
		}

		_, err := os.Stat(filepath.Join(root, "GOLANGARCH.md"))
		if (err == nil) != (mask&2 != 0) {
			t.Fatal("unselected docs ran")
		}
	}
}

func TestActionFailures(t *testing.T) {
	t.Parallel()
	root := cliProject(t, "broken yaml [", "package example")

	var out, errs bytes.Buffer
	if code := run([]string{"--lint", "--docs", "--format", root}, &out, &errs); code != 2 || out.Len() != 0 {
		t.Fatalf("format failure: %d %s %s", code, &out, &errs)
	}

	if _, err := os.Stat(filepath.Join(root, "GOLANGARCH.md")); !os.IsNotExist(err) {
		t.Fatal("docs ran after failed format")
	}

	root = cliProject(t, "version: draft-01\nrules: [{for: ['.']}]", "invalid Go source")
	if err := os.Mkdir(filepath.Join(root, "GOLANGARCH.md"), 0o700); err != nil {
		t.Fatal(err)
	}

	out.Reset()
	errs.Reset()

	if code := run([]string{"--lint", "--format", "--docs", root}, &out, &errs); code != 2 ||
		!strings.Contains(out.String(), "Configuration formatted") || strings.Contains(errs.String(), "parsing x.go") {
		t.Fatalf("docs failure must retain formatted file and skip lint: %d %s %s", code, &out, &errs)
	}

	source, _ := os.ReadFile(filepath.Join(root, ".golangarch.yml"))
	if !bytes.Contains(source, []byte("version: 'draft-01'")) || bytes.Contains(source, []byte("agent guidance")) {
		t.Fatal("successful format was rolled back")
	}
}

func TestInvalidLoadedPolicyStopsActions(t *testing.T) {
	t.Parallel()

	for _, tt := range []struct{ name, policy, check string }{
		{"selector", "version: draft-01\nrules: [{for: []}]\n", "rules[0].for"},
		{"layer", "version: draft-01\nrules: []\nast: [{name: app, for: ['.'], depends: [missing]}]\n", "ast[0].depends"},
		{"version", "version: unsupported\nrules: []\n", "unsupported config version"},
	} {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			root := cliProject(t, tt.policy, "package example")

			for _, actions := range [][]string{{"--lint"}, {"--docs"}, {"--format"}, {"--lint", "--docs", "--format"}} {
				args := append(append([]string{}, actions...), root)

				var output, failures bytes.Buffer
				if code := run(args, &output, &failures); code != 2 || output.Len() != 0 ||
					!strings.Contains(failures.String(), tt.check) {
					t.Fatalf("%v: validation must precede actions: %d %s %s", args, code, &output, &failures)
				}

				original, err := os.ReadFile(filepath.Join(root, ".golangarch.yml"))
				if err != nil || string(original) != tt.policy {
					t.Fatalf("invalid policy was changed: %v\n%s", err, original)
				}

				if _, err := os.Stat(filepath.Join(root, "GOLANGARCH.md")); !os.IsNotExist(err) {
					t.Fatal("docs ran before model validation")
				}
			}
		})
	}
}

func TestFormatWithoutModuleAndCustomPath(t *testing.T) {
	t.Parallel()
	root := t.TempDir()

	path := filepath.Join(root, "-it's custom.yml")
	if err := os.WriteFile(path, []byte("version: draft-01\nrules: []"), 0o600); err != nil {
		t.Fatal(err)
	}

	cmd := exec.CommandContext(t.Context(), cliBinary, "--format", "--config", "-it's custom.yml")

	cmd.Dir = root
	if err := coverCommand(cmd); err != nil {
		t.Fatal(err)
	}

	output, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("%s %v", output, err)
	}

	body, _ := os.ReadFile(path)
	if string(body) != "version: 'draft-01'\nrules: []\n" {
		t.Fatal(string(body))
	}

	if _, err := os.Stat(filepath.Join(root, "GOLANGARCH.md")); !os.IsNotExist(err) {
		t.Fatal("format generated docs")
	}
}

func TestCustomDocsInvocation(t *testing.T) {
	t.Parallel()
	root := cliProject(t, "version: draft-01\nrules: []", "not Go syntax")
	custom := filepath.Join(root, "it's $custom` rules.yml")

	original := []byte("version: draft-01\nrules: []\nast: [{name: app, for: ['.']}]")
	if err := os.WriteFile(custom, original, 0o640); err != nil {
		t.Fatal(err)
	}
	// Existing output mode must also be normalized to 0600.
	target := filepath.Join(root, "GOLANGARCH.md")
	if err := os.WriteFile(target, []byte("obsolete"), 0o644); err != nil {
		t.Fatal(err)
	}

	var out, errs bytes.Buffer
	if code := run([]string{"--docs", "--config=" + custom, root}, &out, &errs); code != 0 {
		t.Fatalf("%d: %s %s", code, &out, &errs)
	}

	got, err := os.ReadFile(target)
	if err != nil {
		t.Fatal(err)
	}

	command := "golangarch-lint --docs --config 'it'\"'\"'s $custom` rules.yml' ."
	if !bytes.Contains(got, []byte(command)) || !bytes.HasPrefix(got, []byte("<!-- DO NOT EDIT:")) {
		t.Fatal(string(got))
	}

	info, err := os.Stat(target)
	if err != nil || info.Mode().Perm() != 0o600 {
		t.Fatalf("docs permissions: %v %v", info, err)
	}
	// Execute the generated shell command verbatim from root.
	cmd := exec.CommandContext(t.Context(), "sh", "-c", command)
	cmd.Dir = root

	cmd.Env = append(os.Environ(), "PATH="+filepath.Dir(cliBinary)+string(os.PathListSeparator)+os.Getenv("PATH"))
	if err := coverCommand(cmd); err != nil {
		t.Fatal(err)
	}

	if output, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("generated invocation failed: %s %v", output, err)
	}

	again, _ := os.ReadFile(target)
	if !bytes.Equal(got, again) {
		t.Fatal("custom generated docs were not deterministic")
	}

	source, _ := os.ReadFile(custom)
	if !bytes.Equal(source, original) {
		t.Fatal("docs changed YAML")
	}
}

func TestFlagPermutations(t *testing.T) {
	t.Parallel()
	root := cliProject(t, "version: draft-01\nrules: [{for: ['.']}]", "package fixture")

	var first string

	for _, flags := range [][]string{
		{"--format", "--docs", "--lint"},
		{"--format", "--lint", "--docs"},
		{"--docs", "--format", "--lint"},
		{"--docs", "--lint", "--format"},
		{"--lint", "--format", "--docs"},
		{"--lint", "--docs", "--format"},
	} {
		var out, errs bytes.Buffer
		if code := run(append(flags, root), &out, &errs); code != 0 {
			t.Fatalf("%v: %d %s %s", flags, code, &out, &errs)
		}

		if first != "" && first != out.String() {
			t.Fatalf("flag order changed action order/output: %s vs %s", first, &out)
		}

		first = out.String()
	}
}

func TestOutputFailures(t *testing.T) {
	t.Parallel()

	full, err := os.OpenFile("/dev/full", os.O_WRONLY, 0)
	if err != nil {
		t.Skip("requires /dev/full")
	}

	t.Cleanup(func() {
		if err := full.Close(); err != nil {
			t.Error(err)
		}
	})

	root := cliProject(t, "version: draft-01\nrules: [{for: ['.']}]", "package fixture")
	for _, args := range [][]string{{"--help"}, {"--lint", root}, {"--docs", root}, {"--format", root}} {
		var errs bytes.Buffer
		if code := run(args, full, &errs); code != 2 || errs.Len() == 0 {
			t.Fatalf("%v: output error must be operational: %d %s", args, code, &errs)
		}
	}
}
