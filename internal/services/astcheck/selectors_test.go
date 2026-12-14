package astcheck_test

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/merzzzl/golangarch-lint/internal/models"
)

func TestLiteralFileSelector(t *testing.T) {
	t.Parallel()

	root := t.TempDir()
	if err := os.WriteFile(filepath.Join(root, "README.md"), nil, 0o600); err != nil {
		t.Fatal(err)
	}

	service := New([]models.ASTRule{{Name: "app", For: models.Patterns{"README.md"}, Depends: nil}})
	if err := service.Run(root, new(models.Report)); err == nil || !strings.Contains(err.Error(), "ast[0].for") {
		t.Fatalf("literal file selector must fail before loading: %v", err)
	}
}
