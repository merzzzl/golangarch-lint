package declarations_test

import (
	"strings"
	"testing"

	"github.com/merzzzl/golangarch-lint/internal/helpers"
	"github.com/merzzzl/golangarch-lint/internal/services/declarations"
)

func TestPrefix(t *testing.T) {
	t.Parallel()

	for _, name := range []string{"foo_bar.go", "foo-bar.go"} {
		got, err := declarations.ExpandPrefixForTest("${public_prefix}|${private_prefix}*", name)
		if err != nil || got != "F[oO][oO][bB][aA][rR]|f[oO][oO][bB][aA][rR]*" {
			t.Fatalf("D06 %s: %s %v", name, got, err)
		}
	}

	for _, name := range []string{"1foo.go", "---.go"} {
		if _, err := declarations.ExpandPrefixForTest("${public_prefix}", name); err == nil {
			t.Fatalf("D07 accepted %s", name)
		}
	}

	for _, tt := range []struct{ file, identifier string }{
		{"foo2.go", "Foo2"}, {"ёж.go", "Ёж"}, {"foo_linux.go", "FooLinux"},
	} {
		pattern, err := declarations.ExpandPrefixForTest("${public_prefix}", tt.file)
		if err != nil || !helpers.GlobMatch(pattern, tt.identifier) || strings.HasSuffix(pattern, "*") {
			t.Fatalf("%+v %s %v", tt, pattern, err)
		}
	}
}
