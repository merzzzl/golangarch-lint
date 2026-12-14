package controller_test

import (
	"bytes"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/merzzzl/golangarch-lint/internal/config"
	"github.com/merzzzl/golangarch-lint/internal/controller"
	"github.com/merzzzl/golangarch-lint/internal/models"
)

func formatConfig(t *testing.T, invocation models.Invocation) (string, error) {
	t.Helper()

	var document config.LoadMetadata

	cfg, err := config.Load(invocation.Root, invocation.ConfigPath, config.LoadOptions{Raw: true, Metadata: &document})
	if err != nil {
		return "", fmt.Errorf("loading format fixture: %w", err)
	}

	if validationErr := cfg.Validate(); validationErr != nil {
		return "", fmt.Errorf("validating format fixture: %w", validationErr)
	}

	path, err := New().Format(cfg, document)
	if err != nil {
		return "", fmt.Errorf("formatting fixture: %w", err)
	}

	return path, nil
}

func TestFormatFile(t *testing.T) {
	t.Parallel()
	root := t.TempDir()
	path := filepath.Join(root, ".golangarch.yml")

	input := []byte("version: draft-01\nrules: []\n")
	if err := os.WriteFile(path, input, 0o640); err != nil {
		t.Fatal(err)
	}
	// Discovery selects .yml first; formatting needs no module or sources.
	if err := os.WriteFile(filepath.Join(root, ".golangarch.yaml"), []byte("broken"), 0o600); err != nil {
		t.Fatal(err)
	}

	invocation := models.Invocation{Root: root, ConfigPath: ""}
	gotPath, err := formatConfig(t, invocation)

	if err != nil || gotPath != path {
		t.Fatalf("%s %v", gotPath, err)
	}

	info, err := os.Stat(path)
	if err != nil || info.Mode().Perm() != 0o640 {
		t.Fatalf("permissions: %v %v", info, err)
	}

	formatted, _ := os.ReadFile(path)

	if _, err := formatConfig(t, invocation); err != nil {
		t.Fatal(err)
	}

	again, _ := os.ReadFile(path)
	if !bytes.Equal(formatted, again) {
		t.Fatal("format file not idempotent")
	}

	// An explicit path is cwd-relative, not relative to the positional root.
	if _, err := formatConfig(t, models.Invocation{Root: filepath.Join(root, "absent-root"), ConfigPath: path}); err != nil {
		t.Fatal(err)
	}

	if _, err := os.Stat(filepath.Join(root, "GOLANGARCH.md")); !os.IsNotExist(err) {
		t.Fatal("format must not generate docs")
	}

	entries, _ := os.ReadDir(root)
	if len(entries) != 2 {
		t.Fatal("temporary file was not cleaned up")
	}
}

func TestFormatFailurePreservesFile(t *testing.T) {
	t.Parallel()
	root := t.TempDir()
	path := filepath.Join(root, ".golangarch.yml")
	invocation := models.Invocation{Root: root, ConfigPath: ""}

	for _, input := range []string{
		"broken yaml [", "version: draft-01\nrules: [{for: []}]",
		"version: draft-01\nrules: [{for: ['.'], imports: {allow: []}}]",
		"version: draft-01\n---\nversion: draft-01",
	} {
		if err := os.WriteFile(path, []byte(input), 0o600); err != nil {
			t.Fatal(err)
		}

		if _, err := formatConfig(t, invocation); err == nil {
			t.Fatal("invalid configuration was formatted")
		}

		got, _ := os.ReadFile(path)
		if string(got) != input {
			t.Fatal("invalid input was changed")
		}
	}

	valid := []byte("version: draft-01\nrules: []")
	if err := os.WriteFile(path, valid, 0o600); err != nil {
		t.Fatal(err)
	}

	link := filepath.Join(root, "link.yml")
	if err := os.Symlink(path, link); err != nil {
		t.Fatal(err)
	}

	if _, err := formatConfig(t, models.Invocation{Root: root, ConfigPath: link}); err == nil {
		t.Fatal("symlink must be refused")
	}

	got, _ := os.ReadFile(path)
	if !bytes.Equal(got, valid) {
		t.Fatal("symlink target changed")
	}

	formatted, err := new(config.Config).Format(valid)
	if err != nil {
		t.Fatal(err)
	}

	if err := controller.FormatFileForTest(filepath.Join(root, "absent", "file.yml"), valid, formatted); err == nil {
		t.Fatal("expected filesystem error")
	}

	changed := []byte("version: draft-01\nrules: [{for: [changed]}]")
	if err := os.WriteFile(path, changed, 0o600); err != nil {
		t.Fatal(err)
	}

	if err := controller.FormatFileForTest(path, valid, formatted); err == nil {
		t.Fatal("concurrent edit must not be overwritten")
	}

	got, _ = os.ReadFile(path)
	if !bytes.Equal(got, changed) {
		t.Fatal("concurrent edit lost")
	}

	temps, _ := filepath.Glob(filepath.Join(root, ".golangarch-format-*"))
	if len(temps) != 0 {
		t.Fatal("failed write left temporary files")
	}
}

func TestFormatUsesLoadedDocument(t *testing.T) {
	t.Parallel()
	root := t.TempDir()
	path := filepath.Join(root, ".golangarch.yml")
	writeSource(t, root, ".golangarch.yml", "version: draft-01\nrules: []\n")

	var document config.LoadMetadata

	cfg, err := config.Load(root, "", config.LoadOptions{Raw: true, Metadata: &document})
	if err != nil {
		t.Fatal(err)
	}

	if validationErr := cfg.Validate(); validationErr != nil {
		t.Fatal(validationErr)
	}

	const changed = "broken concurrent edit ["

	if writeErr := os.WriteFile(path, []byte(changed), 0o600); writeErr != nil {
		t.Fatal(writeErr)
	}

	if _, formatErr := New().Format(cfg, document); formatErr == nil || !strings.Contains(formatErr.Error(), "config changed while formatting") {
		t.Fatalf("must use loaded bytes and detect a concurrent edit, not reload: %v", formatErr)
	}

	actual, err := os.ReadFile(path)
	if err != nil || string(actual) != changed {
		t.Fatalf("concurrent edit lost: %v\n%s", err, actual)
	}
}
