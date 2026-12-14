package controller

import (
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"maps"
	"path/filepath"
	"slices"

	"github.com/merzzzl/golangarch-lint/internal/config"
	"github.com/merzzzl/golangarch-lint/internal/models"
	"github.com/merzzzl/golangarch-lint/internal/services/astcheck"
	"github.com/merzzzl/golangarch-lint/internal/services/declarations"
	"github.com/merzzzl/golangarch-lint/internal/services/imports"
	"github.com/merzzzl/golangarch-lint/internal/services/layout"
	"github.com/merzzzl/golangarch-lint/internal/services/selection"
)

// Lint checks the selected sources and appends diagnostics to rep.
func (s *Controller) Lint(root string, cfg *config.Config, rep *models.Report) error {
	policy := lintPolicy(cfg)

	selected, err := selection.New(policy.Rules).Run(root, rep)
	if err != nil {
		return fmt.Errorf("selecting sources: %w", err)
	}

	input := &models.ASTInput{Root: selected.Root, Fset: token.NewFileSet(), Files: map[string]*ast.File{}}
	for _, file := range slices.Sorted(maps.Keys(selected.Files)) {
		tree, err := s.parseFile(input.Fset, filepath.Join(selected.Root, filepath.FromSlash(file)), nil, parser.ParseComments)
		if err != nil {
			return fmt.Errorf("parsing %s: %w", file, err)
		}

		input.Files[file] = tree
	}

	layout.New().Run(input, selected, rep)
	declarations.New().Run(input, selected, rep)
	imports.New().Run(input, selected, rep)

	if err := astcheck.New(policy.AST).Run(selected.Root, rep); err != nil {
		return fmt.Errorf("checking typed dependencies: %w", err)
	}

	return nil
}

// lintPolicy separates YAML decoding models from service inputs.
func lintPolicy(cfg *config.Config) *models.Policy {
	policy := &models.Policy{Version: string(cfg.Version), Rules: nil, AST: nil}
	if cfg.Rules != nil {
		policy.Rules = make([]models.PackageRule, len(cfg.Rules))
	}

	for i, rule := range cfg.Rules {
		policy.Rules[i] = models.PackageRule{
			For: models.Patterns(slices.Clone(rule.For)), Exclude: models.Patterns(slices.Clone(rule.Exclude)),
			Imports: models.Patterns(slices.Clone(rule.Imports)), Layout: lintLayouts(rule.Layout),
		}
	}

	if cfg.AST != nil {
		policy.AST = make([]models.ASTRule, len(cfg.AST))
	}

	for i, rule := range cfg.AST {
		policy.AST[i] = models.ASTRule{
			Name: rule.Name, For: models.Patterns(slices.Clone(rule.For)),
			Depends: models.Patterns(slices.Clone(rule.Depends)),
		}
	}

	return policy
}

func lintLayouts(source *[]config.Layout) *[]models.Layout {
	if source == nil {
		return nil
	}

	var layouts []models.Layout
	if *source != nil {
		layouts = make([]models.Layout, len(*source))
	}

	for i, node := range *source {
		layouts[i] = models.Layout{
			For: models.Patterns(slices.Clone(node.For)), Exclude: models.Patterns(slices.Clone(node.Exclude)),
			Layout: lintLayouts(node.Layout),
			Types:  lintPatterns(node.Types), Vars: lintPatterns(node.Vars),
			Consts: lintPatterns(node.Consts), Funcs: lintPatterns(node.Funcs),
		}
	}

	return &layouts
}

func lintPatterns(source *config.Patterns) *models.Patterns {
	if source == nil {
		return nil
	}

	patterns := models.Patterns(slices.Clone(*source))

	return &patterns
}
