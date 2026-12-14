package controller_test

import (
	"path/filepath"
	"strings"
	"testing"

	"github.com/merzzzl/golangarch-lint/internal/controller"
)

func TestDocsCommand(t *testing.T) {
	t.Parallel()
	root := t.TempDir()

	command, err := controller.DocsCommandForTest(root, "")
	if err != nil || command != "golangarch-lint --docs ." {
		t.Fatal(command, err)
	}

	command, err = controller.DocsCommandForTest(root, filepath.Join(root, "it's custom.yml"))
	if err != nil || command != "golangarch-lint --docs --config 'it'\"'\"'s custom.yml' ." {
		t.Fatal(command, err)
	}

	_, err = controller.DocsCommandForTest(root, "invalid\npath")
	if err == nil || !strings.Contains(err.Error(), "newline") {
		t.Fatal(err)
	}
}
