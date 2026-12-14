package templater_test

import (
	"strings"
	"testing"

	"github.com/merzzzl/golangarch-lint/internal/services/templater"
)

func TestNaturalPolicyHeadings(t *testing.T) {
	t.Parallel()

	cfg, err := loadConfig(t, []byte(`version: draft-01
rules:
  - for: [internal/exact]
    layout:
      - for: [nested]
        layout:
          - for: ['*.go']
            funcs: ['${private_prefix}*']
          - for: ['*']
      - for: ['*']
  - for: ['internal/glob/*']
  - for: [a, b]
  - for: ['*']
ast:
  - name: usecase
    for: [a]
`))
	if err != nil {
		t.Fatal(err)
	}

	got := New(t, cfg).Run()
	for _, heading := range []string{
		"### Package `internal/exact`",
		"### Packages matching `internal/glob/*`",
		"### Packages matching `a`, `b`",
		"### For other packages",
		"#### For directories matching `nested`",
		"##### For files matching `*.go`",
		"##### For other files",
		"### Layer `usecase`",
	} {
		if !strings.Contains(got, heading) {
			t.Errorf("missing heading %q", heading)
		}
	}

	for _, address := range []string{"rules[", "layout[", "ast["} {
		if strings.Contains(got, address) {
			t.Errorf("internal address in Markdown: %s", address)
		}
	}

	if !strings.HasPrefix(got, "<!-- DO NOT EDIT:") || strings.Count(got, "<!-- DO NOT EDIT:") != 1 {
		t.Fatal("missing or duplicate generated banner")
	}
}

func TestReferenceChecklist(t *testing.T) {
	t.Parallel()

	cfg, err := loadConfig(t, []byte("version: draft-01\nrules: []"))
	if err != nil {
		t.Fatal(err)
	}

	got := New(t, cfg).Run()
	// Design D7: executable checklist of every required reference topic.
	for _, topic := range []string{
		"--format --docs --lint", "explicit user request", "Do not weaken",
		"draft-01", "two-space", "single-quoted", "block sequences",
		"absent stays absent", "null stays null", "explicit empty sequence",
		"explicitly written fields override", "never concatenated",
		"package directories", "symlinks", "*_test.go", "no global",
		"path.Match", "[^a-z]", "zero or more path segments", "sibling-local",
		"not unioned", "overlaps", "layout: []", "package names",
		"top-level declarations", "aliases", "`_`", "Receiver.Method", "generic",
		"subsequent", "no implicit trailing wildcard", "private receiver",
		"only a list", "Standard-library imports are always allowed", "heuristic",
		"\\${root}", "\\${public_prefix}", "\\${private_prefix}",
		"active GOOS", "All functions", "without a layer", "Same-package",
		"self-dependency", "immediate concrete", "A -> C -> B",
		"conservative", "Reflection", "ast-call-unresolved", "ast-hint-invalid",
		"trusted author", "one actual call", "never remove",
		"exit 1", "return 2", "does not prove compliance",
	} {
		if !strings.Contains(strings.ToLower(strings.Join(strings.Fields(got), " ")), strings.ToLower(topic)) {
			t.Errorf("missing reference topic %q", topic)
		}
	}

	if strings.Index(got, "## Configuration and formatting") > strings.Index(got, "## Package policies") {
		t.Fatal("reference must precede project policies")
	}
	// Copyable YAML/Go samples keep unescaped placeholders.
	for _, literal := range []string{
		"- '${root}/internal/models/**'",
		"funcs: ['Service.${private_prefix}*']",
		"// ${root}/internal/repos/postgres",
		"`${public_prefix}`",
	} {
		if !strings.Contains(got, literal) {
			t.Errorf("example was escaped or removed: %q", literal)
		}
	}
}

func TestEscapeMarkdownDollars(t *testing.T) {
	t.Parallel()

	input := "Prose ${root}, ${public_prefix}, ${private_prefix} and $5.\n" +
		"Already \\${root}; slash \\\\$value.\n" +
		"Inline `${root}` and ``a`$b``.\n" +
		"```yaml\nimports: ['${root}/x']\n```\n" +
		"~~~go\n// ${root}/impl\n~~~\n" +
		"```sh\necho '$HOME'\n```\n"
	want := "Prose \\${root}, \\${public_prefix}, \\${private_prefix} and \\$5.\n" +
		"Already \\${root}; slash \\\\\\$value.\n" +
		"Inline `${root}` and ``a`$b``.\n" +
		"```yaml\nimports: ['${root}/x']\n```\n" +
		"~~~go\n// ${root}/impl\n~~~\n" +
		"```sh\necho '$HOME'\n```\n"

	got := templater.EscapeMarkdownForTest(input)
	if got != want {
		t.Fatalf("got:\n%s\nwant:\n%s", got, want)
	}

	if templater.EscapeMarkdownForTest(got) != got {
		t.Fatal("escaping is not idempotent")
	}

	command := "golangarch-lint --docs --config 'a`$b.yml' ."

	code := templater.FormatListForTest([]string{command})
	if !strings.HasPrefix(code, "``") || templater.EscapeMarkdownForTest(code) != code {
		t.Fatalf("custom command is not protected as code: %s", code)
	}
}
