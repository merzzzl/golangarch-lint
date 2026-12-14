package config_test

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/merzzzl/golangarch-lint/internal/config"
)

type (
	Config       = config.Config
	LoadOptions  = config.LoadOptions
	LoadMetadata = config.LoadMetadata
)

var (
	Load           = config.Load
	ErrLoadOptions = config.ErrLoadOptions
	formatBytes    = config.FormatBytesForTest
)

func TestConfig(t *testing.T) {
	t.Parallel()

	for _, version := range []string{`"draft-01"`, `draft-01`, `1`, `2`, `"1"`, `"2"`, `true`, `null`, `""`} {
		t.Run("V01/"+version, func(t *testing.T) {
			t.Parallel()

			_, err := loadConfig(t, []byte("version: "+version+"\nrules: []\n"))

			want := version == `"draft-01"` || version == "draft-01"
			if (err == nil) != want {
				t.Fatalf("version %s: %v", version, err)
			}
		})
	}

	for name, input := range map[string]string{
		"missing":       "rules: []",
		"V02/unknown":   "version: draft-01\nrules: [{for: ['.'], scope: {path: '.'}}]",
		"V02/nested":    "version: draft-01\nrules: [{for: ['.'], layout: [{for: ['*.go'], surprise: []}]}]",
		"V02/imports":   "version: draft-01\nrules: [{for: ['.'], imports: {surprise: []}}]",
		"V02/duplicate": "version: draft-01\nversion: draft-01",
		"V02/documents": "version: draft-01\n---\n",
		"V03/scalar":    "version: draft-01\nrules: [{for: '.'}]",
		"V03/number":    "version: draft-01\nrules: [{for: [123]}]",
		"V03/empty":     "version: draft-01\nrules: [{for: []}]",
		"V03/glob":      "version: draft-01\nrules: [{for: ['[']}]",
		"V03/parent":    "version: draft-01\nrules: [{for: ['../x']}]",
		"V03/absolute":  "version: draft-01\nrules: [{for: ['/x']}]",
		"package/file":  "version: draft-01\nrules: [{for: [internal/service/run.go]}]",
		"package/glob":  "version: draft-01\nrules: [{for: ['internal/service/*.go']}]",
		"V03/mixed":     "version: draft-01\nrules: [{for: ['.'], layout: [{for: ['*'], layout: [], vars: []}]}]",
		"I03/old":       "version: draft-01\nrules: [{for: ['.'], imports: ['$module/x']}]",
		"I03/misplaced": "version: draft-01\nrules: [{for: ['${root}/x']}]",
		"V05/cycle":     "version: draft-01\nlayouts:\n  x: &x\n    - for: ['*']\n      layout: *x\n",
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			_, err := loadConfig(t, []byte(input))
			if err == nil {
				t.Fatal("expected error")
			}

			if name == "V05/cycle" && !strings.Contains(err.Error(), "contains itself") {
				t.Fatalf("expected native yaml error: %v", err)
			}
		})
	}

	t.Run("V04/aliases", func(t *testing.T) {
		t.Parallel()

		input := "version: draft-01\nlayouts:\n  leaf: &leaf\n    - for: ['*.go']\n      types: ['*']\n  branch: &branch\n    - for: ['*']\n      layout: *leaf\nrules:\n  - for: [a, b]\n    layout: *branch\n  - for: [c]\n    layout: *branch\n"
		if _, err := loadConfig(t, []byte(input)); err != nil {
			t.Fatal(err)
		}
	})
	t.Run("L03/layout-presence", func(t *testing.T) {
		t.Parallel()

		cfg, err := loadConfig(t, []byte("version: draft-01\nrules: [{for: [a]}, {for: [b], layout: []}]"))
		if err != nil || cfg.Rules[0].Layout != nil || cfg.Rules[1].Layout == nil {
			t.Fatalf("layout presence: %v %v", cfg, err)
		}
	})
}

func TestPackageSelectorAddress(t *testing.T) {
	t.Parallel()

	_, err := loadConfig(t, []byte("version: draft-01\nrules: [{for: [run.go]}]"))
	if err == nil || !strings.Contains(err.Error(), "rules[0].for") {
		t.Fatalf("expected addressed package selector error: %v", err)
	}

	_, err = loadConfig(t, []byte("version: draft-01\nrules: [{for: ['**'], layout: [{for: ['*.go']}]}]"))
	if err != nil {
		t.Fatal(err)
	}
}

func TestLoad(t *testing.T) {
	t.Parallel()
	root := t.TempDir()
	write := func(name, data string) {
		t.Helper()

		if err := os.WriteFile(filepath.Join(root, name), []byte(data), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	write(".golangarch.yml", "version: draft-01\nrules: [{for: ['.'], imports: ['${root}/models/**']}]")

	if _, err := Load(root, ""); err == nil {
		t.Fatal("missing go.mod")
	}

	write("go.mod", "go 1.25.0\n")

	if _, err := Load(root, ""); err == nil {
		t.Fatal("missing module")
	}

	write("go.mod", "module example.com/app\n")

	cfg, err := Load(root, "")
	if err != nil {
		t.Fatal(err)
	}

	if got := cfg.Rules[0].Imports[0]; got != "example.com/app/models/**" {
		t.Fatal(got)
	}
}

func TestValidationAndLoadOptions(t *testing.T) {
	t.Parallel()

	cfg, err := loadConfig(t, []byte("version: draft-01\nrules: []"))
	if err != nil {
		t.Fatal(err)
	}

	if err := cfg.Validate(); err != nil {
		t.Fatal(err)
	}

	if _, err := Load("", "", LoadOptions{Raw: false, Metadata: nil}, LoadOptions{Raw: false, Metadata: nil}); !errors.Is(err, ErrLoadOptions) {
		t.Fatal(err)
	}
}
