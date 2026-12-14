package main

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

var cliBinary string

func TestMain(m *testing.M) {
	directory, err := os.MkdirTemp("", "golangarch-cli-tests-")
	if err != nil {
		_, _ = fmt.Fprintln(os.Stderr, err)

		os.Exit(2)
	}

	cliBinary = filepath.Join(directory, "golangarch-lint")

	ctx, cancel := context.WithTimeout(context.Background(), time.Minute)

	command := exec.CommandContext(ctx, "go", coverBuildArgs(cliBinary)...)
	output, buildErr := command.CombinedOutput()

	cancel()

	if buildErr != nil {
		_, _ = fmt.Fprintf(os.Stderr, "build: %s %v\n", output, buildErr)

		_ = os.RemoveAll(directory)

		os.Exit(2)
	}

	m.Run()

	if err := os.RemoveAll(directory); err != nil {
		_, _ = fmt.Fprintln(os.Stderr, err)

		os.Exit(2)
	}
}

func run(args []string, stdout, stderr io.Writer) int {
	ctx, cancel := context.WithTimeout(context.Background(), time.Minute)
	defer cancel()

	command := exec.CommandContext(ctx, cliBinary, args...)
	if err := coverCommand(command); err != nil {
		_, _ = fmt.Fprintln(stderr, err)

		return 2
	}

	command.Stdout, command.Stderr = stdout, stderr

	err := command.Run()
	if err == nil {
		return 0
	}

	var exit *exec.ExitError
	if errors.As(err, &exit) {
		return exit.ExitCode()
	}

	return 2
}

func coverCommand(command *exec.Cmd) error {
	parent := os.Getenv("GOLANGARCH_COVERAGE_DIR")
	if parent == "" {
		return nil
	}

	directory, err := os.MkdirTemp(parent, "cli-")
	if err != nil {
		return fmt.Errorf("creating CLI counter directory: %w", err)
	}

	if command.Env == nil {
		command.Env = os.Environ()
	}

	command.Env = append(command.Env, "GOCOVERDIR="+directory)

	return nil
}

func coverBuildArgs(binary string) []string {
	args := []string{"build", "-o", binary}
	if os.Getenv("GOLANGARCH_COVERAGE_DIR") != "" {
		args = append(args, "-cover", "-covermode=atomic", "-coverpkg=github.com/merzzzl/golangarch-lint/...")
	}

	return append(args, ".")
}

func TestReports(t *testing.T) {
	t.Parallel()

	for _, tt := range []struct {
		name, rules, source, expected string
		code, errors, warnings        int
	}{
		{"clean", "rules: [{for: ['.']}]", "package example", "0 error(s), 0 warning(s)\n", 0, 0, 0},
		{
			"warning", "rules: [{for: ['.']}, {for: ['.']}]", "package example",
			"x.go: warning [rule-overlap] multiple matching rules: rules[0], rules[1]\n0 error(s), 1 warning(s)\n", 0, 0, 1,
		},
		{"error", "rules: [{for: ['.'], layout: [{for: ['*.go']}]}]", "package example\nvar a int", "", 1, 1, 0},
		{"mixed", "rules: [{for: ['.']}, {for: ['.'], layout: [{for: [x.go]}]}]", "package example\nvar a int", "", 1, 1, 1},
		{"syntax", "rules: [{for: ['.']}]", "broken", "", 2, 0, 0},
		{"ast-warning", "rules: []\nast: [{name: root, for: ['.']}]", "package example\nfunc Run(f func()){ f() }", "", 0, 0, 1},
		{"ast-types", "rules: []\nast: [{name: root, for: ['.']}]", "package example\nfunc Run(){ missing() }", "", 2, 0, 0},
		{"ast-empty", "rules: [{for: ['.']}]\nast: []", "package example\nfunc Run(){ missing() }", "", 0, 0, 0},
	} {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			root := cliProject(t, "version: draft-01\n"+tt.rules, tt.source)

			var out, errOut bytes.Buffer

			args := []string{"--lint", root}
			if got := run(args, &out, &errOut); got != tt.code {
				t.Fatalf("C02 code %d: %s %s", got, &out, &errOut)
			}

			if tt.code == 2 {
				if out.Len() != 0 || errOut.Len() == 0 {
					t.Fatal("operational output")
				}

				return
			}

			if strings.Count(out.String(), ": error [") != tt.errors || strings.Count(out.String(), ": warning [") != tt.warnings {
				t.Fatal(out.String())
			}

			var again bytes.Buffer
			run(args, &again, &errOut)

			if out.String() != again.String() {
				t.Fatal("C01 nondeterministic text report")
			}

			if tt.expected != "" && out.String() != tt.expected {
				t.Fatalf("report:\n%s\nwant:\n%s", &out, tt.expected)
			}

			out.Reset()
			run([]string{"--lint", root}, &out, &errOut)

			if !strings.HasSuffix(out.String(), fmt.Sprintf("%d error(s), %d warning(s)\n", tt.errors, tt.warnings)) {
				t.Fatal(out.String())
			}
		})
	}
}

func TestArgumentsAndVersion(t *testing.T) {
	t.Parallel()

	root := cliProject(t, "version: draft-01\nrules: []", "package example")
	for _, args := range [][]string{{"migrate", root}, {"--lint", "--output", "unused", root}, {"--docs", "--json", root}, {"--lint", "-format", "json", root}, {"--lint", root, root}, {"--config"}, {"-lint"}, {"--lint=wrong"}, {"--lint", root, "--docs"}} {
		var out, errs bytes.Buffer
		if run(args, &out, &errs) != 2 || !strings.Contains(errs.String(), "Usage:") {
			t.Fatalf("C03 %v: %s", args, &errs)
		}
	}

	for _, version := range []string{"1", "2", `"1"`, `"2"`, "null", "true", `"draft-02"`} {
		bad := cliProject(t, "version: "+version+"\nrules: []", "package example")

		for _, command := range []string{"--lint", "--docs", "--format"} {
			var out, errs bytes.Buffer
			if run([]string{command, bad}, &out, &errs) != 2 || out.Len() != 0 {
				t.Fatalf("V01 %s %s", command, version)
			}
		}
	}
}

func TestDocs(t *testing.T) {
	t.Parallel()

	body := "version: draft-01\nrules: [{for: ['.'], layout: [{for: ['*.go'], funcs: ['${public_prefix}.*']}]}]\nast: [{name: root, for: ['.']}]"
	root := cliProject(t, body, "broken source")

	var out, errs bytes.Buffer
	if run([]string{"--docs", root}, &out, &errs) != 0 {
		t.Fatal(errs.String())
	}

	filename := filepath.Join(root, "GOLANGARCH.md")

	first, err := os.ReadFile(filename)
	if err != nil {
		t.Fatal(err)
	}

	info, err := os.Stat(filename)
	if err != nil || info.Mode().Perm() != 0o600 {
		t.Fatalf("mode %v %v", info, err)
	}

	run([]string{"--docs", root}, &out, &errs)

	second, err := os.ReadFile(filename)
	if err != nil || !bytes.Equal(first, second) {
		t.Fatal("T02 nondeterministic docs")
	}

	source, err := os.ReadFile(filepath.Join(root, ".golangarch.yml"))
	if err != nil || string(source) != body {
		t.Fatal("config modified")
	}
}

func TestASTCallReport(t *testing.T) {
	t.Parallel()

	root := cliProject(t, `version: draft-01
rules: []
ast:
  - {name: root, for: ['.'], depends: [contract]}
  - {name: contract, for: [contract]}
  - {name: repo, for: [repo]}
`, `package example
import ("example.com/fixture/contract"; "example.com/fixture/repo")
func Run(s contract.Store){ s.Save() }
func Wire(){ Run(repo.Store{}) }
`)
	for name, content := range map[string]string{
		"contract/contract.go": "package contract; type Store interface{ Save() }",
		"repo/repo.go":         "package repo; type Store struct{}; func(Store)Save(){}",
	} {
		filename := filepath.Join(root, name)
		if err := os.MkdirAll(filepath.Dir(filename), 0o700); err != nil {
			t.Fatal(err)
		}

		if err := os.WriteFile(filename, []byte(content), 0o600); err != nil {
			t.Fatal(err)
		}
	}

	var first string

	for range 2 {
		var out, errs bytes.Buffer
		if code := run([]string{"--lint", root}, &out, &errs); code != 1 {
			t.Fatalf("AST code %d: %s %s", code, &out, &errs)
		}

		if !strings.Contains(out.String(), "possible target") || !strings.Contains(out.String(), "layer repo") ||
			!strings.Contains(out.String(), "x.go:") || !strings.Contains(out.String(), "[ast-dependency-denied]") {
			t.Fatalf("missing concrete call target: %s", &out)
		}

		if first != "" && first != out.String() {
			t.Fatal("nondeterministic typed text report")
		}

		first = out.String()
	}

	var out, errs bytes.Buffer
	if code := run([]string{"--lint", root}, &out, &errs); code != 1 || !strings.Contains(out.String(), "ast-dependency-denied") {
		t.Fatalf("AST text report %d: %s %s", code, &out, &errs)
	}
}

func TestStandaloneBinary(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()
	binary := filepath.Join(dir, "golangarch-lint")

	command := exec.CommandContext(t.Context(), "go", coverBuildArgs(binary)...)
	if output, err := command.CombinedOutput(); err != nil {
		t.Fatalf("build: %s %v", output, err)
	}

	root := cliProject(t, "version: draft-01\nrules: [{for: ['.'], imports: ['example.com/not-installed']}]", "package example\nimport \"example.com/not-installed\"\nfunc Run(){ missing() }")
	for _, goos := range []string{"linux", "windows"} {
		cmd := exec.CommandContext(t.Context(), binary, "--lint", root)

		cmd.Env = []string{"PATH=", "GOPROXY=off", "GOOS=" + goos, "GOARCH=arm64"}
		if err := coverCommand(cmd); err != nil {
			t.Fatal(err)
		}

		output, err := cmd.CombinedOutput()
		if err != nil {
			t.Fatalf("P05: %s %v", output, err)
		}

		if !bytes.Contains(output, []byte("0 error(s), 0 warning(s)")) {
			t.Fatal(string(output))
		}
	}
}

func cliProject(t *testing.T, body, source string) string {
	t.Helper()

	root := t.TempDir()
	for name, contents := range map[string]string{"go.mod": "module example.com/fixture\n\ngo 1.25.0\n", ".golangarch.yml": body, "x.go": source} {
		if err := os.WriteFile(filepath.Join(root, name), []byte(contents), 0o600); err != nil {
			t.Fatal(err)
		}
	}

	return root
}

func TestRejectImportMappings(t *testing.T) {
	t.Parallel()

	for _, mapping := range []string{"{}", "{allow: []}", "{deny: [os]}"} {
		root := cliProject(t, "version: draft-01\nrules: [{for: ['.'], imports: "+mapping+"}]", "package example")

		for _, action := range []string{"--lint", "--docs", "--format"} {
			var out, errs bytes.Buffer
			if code := run([]string{action, root}, &out, &errs); code != 2 || !strings.Contains(errs.String(), "imports") {
				t.Fatalf("%s %s: code=%d %s %s", action, mapping, code, &out, &errs)
			}
		}
	}
}
