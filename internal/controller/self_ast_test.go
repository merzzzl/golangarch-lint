package controller_test

import (
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"github.com/merzzzl/golangarch-lint/internal/config"
	"github.com/merzzzl/golangarch-lint/internal/models"
)

func TestSelfASTLayers(t *testing.T) {
	t.Parallel()

	cfg, err := config.Load(filepath.Join("..", ".."), "")
	if err != nil {
		t.Fatal(err)
	}

	expected := []config.ASTRule{
		{Name: "cli", For: config.Patterns{"cmd/golangarch-lint"}, Depends: config.Patterns{"controller"}},
		{Name: "controller", For: config.Patterns{"internal/controller"}, Depends: config.Patterns{"services"}},
		{Name: "services", For: config.Patterns{"internal/services/*"}, Depends: config.Patterns{}},
	}
	if !reflect.DeepEqual(cfg.AST, expected) {
		t.Fatalf("self AST must cover exactly the agreed three layers: %+v", cfg.AST)
	}
}

func TestSelfASTMutations(t *testing.T) {
	t.Parallel()

	const (
		module  = "github.com/merzzzl/golangarch-lint"
		cli     = "cmd/golangarch-lint/main.go"
		control = "internal/controller/controller.go"
		service = "internal/services/worker/worker.go"
	)

	for _, tt := range []struct {
		name, main, controller, worker, denied string
	}{
		{
			"permitted chain and same-package call",
			`import "` + module + `/internal/controller"; func main(){ controller.Run() }`,
			`import "` + module + `/internal/services/worker"; func Run(){ worker.Run() }`,
			`func Run(){ local() }; func local(){}`,
			"",
		},
		{
			"CLI directly calls service",
			`import "` + module + `/internal/services/worker"; func main(){ worker.Run() }`,
			`func Run(){}`,
			`func Run(){}`,
			"(layer services)",
		},
		{
			"service calls controller",
			`import "` + module + `/internal/controller"; func main(){ controller.Run() }`,
			`func Run(){}`,
			`import "` + module + `/internal/controller"; func Run(){ controller.Run() }`,
			"(layer controller)",
		},
		{
			"inter-service call",
			`import "` + module + `/internal/controller"; func main(){ controller.Run() }`,
			`import "` + module + `/internal/services/worker"; func Run(){ worker.Run() }`,
			`import "` + module + `/internal/services/other"; func Run(){ other.Run() }`,
			"(layer services)",
		},
		{
			"CLI invokes resolved service through unassigned model",
			`import "` + module + `/internal/controller"; func main(){ controller.New().Run() }`,
			`import ("` + module + `/internal/models"; "` + module + `/internal/services/worker")
func New() models.Action { return worker.Service{} }`,
			`type Service struct{}; func(Service) Run(){}`,
			"(layer services)",
		},
	} {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			cfg, err := config.Load(filepath.Join("..", ".."), "")
			if err != nil {
				t.Fatal(err)
			}
			// Isolate the typed gate: forbidden source imports and intentionally
			// different declaration names must not stand in for AST diagnostics.
			cfg.Rules = nil
			root := t.TempDir()
			writeSource(t, root, "go.mod", "module "+module+"\n\ngo 1.25.0\n")
			writeSource(t, root, cli, "package main; "+tt.main)
			writeSource(t, root, control, "package controller; "+tt.controller)
			writeSource(t, root, service, "package worker; "+tt.worker)
			writeSource(t, root, "internal/services/other/other.go", "package other; func Run(){}")
			writeSource(t, root, "internal/models/action.go", "package models; type Action interface{Run()}")

			rep := new(models.Report)
			if err := New().Lint(root, cfg, rep); err != nil {
				t.Fatalf("fixture must type-check: %v", err)
			}

			found := false

			for _, violation := range rep.Violations {
				if violation.Check == "ast-dependency-denied" && strings.Contains(violation.Message, tt.denied) {
					found = true
				} else if violation.Severity != "warning" {
					t.Fatalf("unexpected non-AST failure: %+v", violation)
				}
			}

			if tt.denied == "" {
				if len(rep.Violations) != 0 {
					t.Fatalf("permitted chain must be clean: %+v", rep.Violations)
				}
			} else if !found {
				t.Fatalf("typed gate missed forbidden edge: %+v", rep.Violations)
			}
		})
	}
}
