package astcheck

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"go/token"
	"io"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"

	"github.com/merzzzl/golangarch-lint/internal/models"
	"golang.org/x/tools/go/packages"
)

func (s *Service) runChecks(root string, report *models.Report) error {
	if len(s.rules) == 0 {
		return nil
	}

	root, err := filepath.Abs(root)
	if err != nil {
		return fmt.Errorf("resolving AST root: %w", err)
	}

	policy := &policy{rules: s.rules, members: map[string]int{}}
	for i, rule := range s.rules {
		if validationErr := runValidatePackagePaths(root, rule.For, fmt.Sprintf("ast[%d]", i)); validationErr != nil {
			return fmt.Errorf("validating AST selectors: %w", validationErr)
		}
	}

	directories, err := s.runDirectories(root, policy)
	if err != nil || len(policy.members) == 0 {
		return err
	}
	// go list supplies active filenames using the Go command's complete build
	// environment, including GOFLAGS. It does not construct type information.
	args := append([]string{"list", "-e", "-json", "./..."}, directories...)
	command := exec.CommandContext(context.Background(), "go", args...)
	command.Dir = root

	var stderr bytes.Buffer

	command.Stderr = &stderr

	output, err := command.Output()
	if err != nil {
		return fmt.Errorf("AST package inventory: %w: %s", err, stderr.String())
	}

	decoder := json.NewDecoder(bytes.NewReader(output))

	var listed []listedPackage

	for {
		var pkg listedPackage
		if decodeErr := decoder.Decode(&pkg); decodeErr == io.EOF {
			break
		} else if decodeErr != nil {
			return fmt.Errorf("AST package inventory: %w", decodeErr)
		}

		listed = append(listed, pkg)
	}
	// Replace directory-only membership with canonical Go import paths.
	policy.members = map[string]int{}
	module := ""

	for _, pkg := range listed {
		if pkg.Module != nil && pkg.Module.Path != "" {
			module = pkg.Module.Path
		}

		rel, relativeErr := filepath.Rel(root, pkg.Dir)
		if relativeErr != nil || strings.HasPrefix(rel, "..") || len(pkg.GoFiles)+len(pkg.CgoFiles) == 0 {
			continue
		}

		if assignmentErr := policyAssign(policy, filepath.ToSlash(rel), pkg.ImportPath); assignmentErr != nil {
			return assignmentErr
		}
	}

	if len(policy.members) == 0 {
		return nil
	}

	snapshot := &snapshot{
		root: root, module: module, policy: policy, fset: token.NewFileSet(),
		report: report, seen: map[string]bool{}, packages: nil, hints: nil,
	}
	patterns := make([]string, 0, 1+len(directories))
	patterns = append(patterns, "./...")
	patterns = append(patterns, directories...)
	patterns = append(patterns, s.hintsPatterns(listed, snapshot)...)

	loaded, err := s.load(&packages.Config{
		Dir: root, Fset: snapshot.fset, Tests: false,
		Context: context.Background(), Logf: nil, Env: nil, BuildFlags: nil, ParseFile: nil, Overlay: nil,
		Mode: packages.NeedName | packages.NeedFiles | packages.NeedCompiledGoFiles |
			packages.NeedImports | packages.NeedDeps | packages.NeedTypes |
			packages.NeedSyntax | packages.NeedTypesInfo | packages.NeedModule,
	}, slices.Compact(slices.Sorted(slices.Values(patterns)))...)
	if err != nil {
		return fmt.Errorf("loading AST packages: %w", err)
	}

	var failure error
	// Errors in the project's context (including imports) are operational.
	// A missing hint-only package is instead an invalid declaration.
	for _, pkg := range loaded {
		if pkg.Module == nil || pkg.Module.Path != module {
			continue
		}

		packages.Visit([]*packages.Package{pkg}, func(p *packages.Package) bool {
			if len(p.Errors) != 0 && failure == nil {
				failure = fmt.Errorf("loading AST packages: %w", p.Errors[0])
			}

			return true
		}, nil)
		snapshot.packages = append(snapshot.packages, pkg)
	}

	if failure != nil {
		return failure
	}

	s.hintsBind(snapshot, loaded)
	s.symbolsCheck(snapshot)

	return s.callsCheck(snapshot, loaded)
}

func runValidatePackagePaths(root string, patterns []string, address string) error {
	for _, pattern := range patterns {
		if strings.ContainsAny(pattern, "*?[") {
			continue
		}

		info, err := os.Stat(filepath.Join(root, filepath.FromSlash(pattern)))
		if os.IsNotExist(err) {
			continue
		}

		if err != nil {
			return fmt.Errorf("%s.for: %w", address, err)
		}

		if !info.IsDir() {
			return fmt.Errorf("%s.for: %w: expected package directory, not file %q", address, fs.ErrInvalid, pattern)
		}
	}

	return nil
}

func (*Service) runDirectories(root string, policy *policy) ([]string, error) {
	seen := map[string]bool{}

	var directories []string

	err := filepath.WalkDir(root, func(filename string, entry fs.DirEntry, walkErr error) error {
		if walkErr != nil {
			return walkErr
		}

		if entry.IsDir() {
			if filename != root {
				if strings.HasPrefix(entry.Name(), ".") || entry.Name() == "vendor" {
					return filepath.SkipDir
				}

				if _, err := os.Stat(filepath.Join(filename, "go.mod")); err == nil {
					return filepath.SkipDir
				}
			}

			return nil
		}

		if entry.Type()&fs.ModeSymlink != 0 || strings.HasPrefix(entry.Name(), ".") ||
			!strings.HasSuffix(entry.Name(), ".go") || strings.HasSuffix(entry.Name(), "_test.go") {
			return nil
		}

		directory, err := filepath.Rel(root, filepath.Dir(filename))
		if err != nil {
			return fmt.Errorf("relativizing AST package path: %w", err)
		}

		directory = filepath.ToSlash(directory)
		if seen[directory] {
			return nil
		}

		seen[directory] = true
		if err := policyAssign(policy, directory, directory); err != nil {
			return err
		}

		if _, ok := policy.members[directory]; ok {
			directories = append(directories, "./"+directory)
		}

		return nil
	})
	if err != nil {
		return nil, fmt.Errorf("scanning AST directories: %w", err)
	}

	return directories, nil
}
