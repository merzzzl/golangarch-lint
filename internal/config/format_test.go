package config_test

import (
	"bytes"
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"

	"gopkg.in/yaml.v3"
)

func TestFormatRoundTrip(t *testing.T) {
	t.Parallel()

	cases := []string{
		"version: draft-01\nrules: [{for: ['.'], imports: [fmt, '${root}/x'], layout: [{for: ['*.go'], funcs: [Run]}]}]\n",
		"version: draft-01\nrules:\n  - for: ['.']\n  - for: [a]\n    imports:\n  - for: [b]\n    imports: null\n  - for: [c]\n    imports: []\n    layout: []\nast: []\n",
		`# Keep this explanation.
version: "draft-01"
layouts:
  base:
    - &base
      for: [package.go]
      vars: [ErrX]
  empty: &empty []
rules:
  - for: ['.']
    imports: &imports []
    layout:
      - <<: *base
        # This must override inherited permissions.
        vars: []
  - for: [a]
    imports: *imports
    layout: *empty
`,
		"version: draft-01\nrules: [{for: ['.'], layout: [{for: ['*.go'], funcs: [\"it's\", '\u4e16\u754c', '${private_prefix}*', '#name']}]}]\n",
		"version: draft-01\nrules: []\nast:\n  - name: |-\n      it's\n      \u4e16\u754c\n    for: [a]\n",
	}
	for i, input := range cases {
		t.Run(strconv.Itoa(i), func(t *testing.T) {
			t.Parallel()

			got, err := formatBytes([]byte(input))
			if err != nil {
				t.Fatal(err)
			}

			again, err := formatBytes(got)
			if err != nil || !bytes.Equal(got, again) {
				t.Fatalf("not idempotent: %v\nfirst:\n%s\nsecond:\n%s", err, got, again)
			}

			var before, after yaml.Node
			if err := yaml.Unmarshal([]byte(input), &before); err != nil {
				t.Fatal(err)
			}

			if err := yaml.Unmarshal(got, &after); err != nil {
				t.Fatal(err)
			}

			if formatShape(&before) != formatShape(&after) {
				t.Fatalf("fields/kinds/anchors changed:\n%s\n%s", formatShape(&before), formatShape(&after))
			}

			formatCheckValues(t, &after)

			if strings.Contains(string(got), "!!merge") {
				t.Fatal("merge should keep ordinary << spelling")
			}
		})
	}
}

func formatShape(n *yaml.Node) string {
	shape := fmt.Sprintf("(%d,%q,%q,%q", n.Kind, n.Tag, n.Value, n.Anchor)

	var children strings.Builder
	for _, child := range n.Content {
		_, _ = children.WriteString(formatShape(child))
	}

	shape += children.String()

	return shape + ")"
}

func formatCheckValues(t *testing.T, n *yaml.Node) {
	t.Helper()

	if n.Kind == yaml.ScalarNode && n.Tag == "!!str" && n.Style != yaml.SingleQuotedStyle {
		t.Fatalf("value not single-quoted: %q, style=%d", n.Value, n.Style)
	}

	for i, child := range n.Content {
		if n.Kind == yaml.MappingNode && i%2 == 0 {
			if child.Kind == yaml.ScalarNode && child.Style != 0 {
				t.Fatalf("mapping key retained a quoted style: %q", child.Value)
			}

			continue
		}

		formatCheckValues(t, child)
	}
}

func TestFormatStylesAndComments(t *testing.T) {
	t.Parallel()

	input := `# Human comment
version: draft-01
rules:
    - for:
        - "."
      imports: [fmt, "${root}/example"]
      layout:
        - for: ["*.go"]
          funcs:
            - "it's"
`

	got, err := formatBytes([]byte(input))
	if err != nil {
		t.Fatal(err)
	}

	for _, text := range []string{
		"# Human comment", "version: 'draft-01'", "  - for: ['.']",
		"    imports:\n      - 'fmt'\n      - '${root}/example'",
		"    layout:\n      - for: ['*.go']", "funcs: ['it''s']",
	} {
		if !bytes.Contains(got, []byte(text)) {
			t.Errorf("missing %q:\n%s", text, got)
		}
	}

	want := "# Human comment\nversion: 'draft-01'\nrules:\n" +
		"  - for: ['.']\n    imports:\n      - 'fmt'\n      - '${root}/example'\n" +
		"    layout:\n      - for: ['*.go']\n        funcs: ['it''s']\n"
	if string(got) != want {
		t.Fatalf("format golden:\n%s\nwant:\n%s", got, want)
	}

	windows := bytes.ReplaceAll(got, []byte("\n"), []byte("\r\n"))

	again, err := formatBytes(windows)
	if err != nil || !bytes.Equal(again, got) {
		t.Fatalf("CRLF/style not normalized idempotently: %v\n%s", err, again)
	}
}

func TestFormatPreservesItemComments(t *testing.T) {
	t.Parallel()

	input := `version: draft-01 # schema
rules:
  # package policy
  - for:
      # package selector
      - '.' # selector note
    imports:
      # permitted import
      - fmt # import note
    layout:
      - for: ['*.go']
        funcs:
          # entry point
          - Run # function note
`

	got, err := formatBytes([]byte(input))
	if err != nil {
		t.Fatal(err)
	}

	for _, comment := range []string{
		"# schema", "# package policy", "# package selector", "# selector note",
		"# permitted import", "# import note", "# entry point", "# function note",
	} {
		if !bytes.Contains(got, []byte(comment)) {
			t.Errorf("lost %s:\n%s", comment, got)
		}
	}

	again, err := formatBytes(got)
	if err != nil || !bytes.Equal(got, again) {
		t.Fatalf("comment-bearing flow lists are not idempotent: %v\n%s\n%s", err, got, again)
	}
}

func TestRawLoadAndPureFormat(t *testing.T) {
	t.Parallel()
	root := t.TempDir()
	path := filepath.Join(root, ".golangarch.yml")

	input := []byte("version: draft-01\nrules: []\n")
	if err := os.WriteFile(path, input, 0o640); err != nil {
		t.Fatal(err)
	}
	// Discovery selects .yml first; raw loading never formats or requires go.mod.
	if err := os.WriteFile(filepath.Join(root, ".golangarch.yaml"), []byte("broken"), 0o600); err != nil {
		t.Fatal(err)
	}

	var metadata LoadMetadata

	cfg, err := Load(root, "", LoadOptions{Raw: true, Metadata: &metadata})
	if err != nil || metadata.Path != path {
		t.Fatalf("%s %v", metadata.Path, err)
	}

	if validationErr := cfg.Validate(); validationErr != nil {
		t.Fatal(validationErr)
	}

	formatted, err := cfg.Format(metadata.Data)
	if err != nil {
		t.Fatal(err)
	}

	if !bytes.Equal(metadata.Data, input) || string(formatted) != "version: 'draft-01'\nrules: []\n" {
		t.Fatal("format did not return canonical bytes or mutated the raw document")
	}

	got, err := os.ReadFile(path)
	if err != nil || !bytes.Equal(got, input) {
		t.Fatalf("Load/Format must not write: %v\n%s", err, got)
	}
}
