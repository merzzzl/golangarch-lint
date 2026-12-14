package selection_test

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/merzzzl/golangarch-lint/internal/models"
)

func TestFileSelector(t *testing.T) {
	t.Parallel()

	root := t.TempDir()
	if err := os.WriteFile(filepath.Join(root, "README.md"), nil, 0o600); err != nil {
		t.Fatal(err)
	}

	cfg, err := loadConfig(t, []byte("version: draft-01\nrules: [{for: [README.md]}]"))
	if err != nil {
		t.Fatal(err)
	}

	_, err = New(t, cfg.Rules).Run(root, new(models.Report))
	if err == nil || !strings.Contains(err.Error(), "rules[0].for") {
		t.Fatalf("expected file selector error: %v", err)
	}
}
