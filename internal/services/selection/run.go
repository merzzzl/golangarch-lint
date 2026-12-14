package selection

import (
	"fmt"
	"io/fs"
	"os"
	"path"
	"path/filepath"
	"slices"
	"strings"

	"github.com/merzzzl/golangarch-lint/internal/helpers"
	"github.com/merzzzl/golangarch-lint/internal/models"
)

func (s *Service) runChecks(root string, rep *models.Report) (*models.SourceSet[models.Layout, models.Patterns], error) {
	root, err := filepath.Abs(root)
	if err != nil {
		return nil, fmt.Errorf("resolving root: %w", err)
	}

	result := &models.SourceSet[models.Layout, models.Patterns]{Root: root, Files: map[string]*models.Selection[models.Layout, models.Patterns]{}}
	for i, rule := range s.rules {
		if validationErr := runValidatePackagePaths(root, rule.For, fmt.Sprintf("rules[%d]", i)); validationErr != nil {
			return nil, fmt.Errorf("validating package paths: %w", validationErr)
		}
	}

	seen := map[string]bool{}

	err = filepath.WalkDir(root, func(filename string, entry fs.DirEntry, walkErr error) error {
		if walkErr != nil {
			return walkErr
		}

		if filename != root && strings.HasPrefix(entry.Name(), ".") {
			if entry.IsDir() {
				return filepath.SkipDir
			}

			return nil
		}

		if entry.IsDir() || entry.Type()&fs.ModeSymlink != 0 ||
			!strings.HasSuffix(entry.Name(), ".go") || strings.HasSuffix(entry.Name(), "_test.go") {
			return nil
		}

		rel, relativeErr := filepath.Rel(root, filename)
		if relativeErr != nil {
			return fmt.Errorf("relativizing selected path: %w", relativeErr)
		}

		rel = filepath.ToSlash(rel)
		selected := new(models.Selection[models.Layout, models.Patterns])

		type match struct {
			base  string
			index int
			star  bool
		}

		var matches []match

		for i, rule := range s.rules {
			for _, anchor := range []string{path.Dir(rel)} {
				ok, star := s.runMatches(rule.For, anchor)
				if !ok {
					continue
				}

				base := anchor
				if !s.runExcluded(rule.Exclude, s.runRelative(base, rel)) {
					matches = append(matches, match{base: base, index: i, star: star})
				}
			}
		}

		ordinary := slices.ContainsFunc(matches, func(m match) bool { return !m.star })

		var addresses []string

		for i, rule := range s.rules {
			address := fmt.Sprintf("rules[%d]", i)

			var bases []string
			for _, m := range matches {
				if m.index == i && (!ordinary || !m.star) && !slices.Contains(bases, m.base) {
					bases = append(bases, m.base)
				}
			}

			if len(bases) == 0 {
				continue
			}

			active := rule.Layout == nil
			if rule.Layout != nil {
				for _, base := range bases {
					if s.runSelectLayouts(*rule.Layout, base, rel, address+".layout", selected, rep, seen) {
						active = true
					}
				}
			}

			if active {
				addresses = append(addresses, address)
				selected.Imports = append(selected.Imports, models.Rule[models.Patterns]{Path: address, Options: rule.Imports})
			}
		}

		s.runOverlap(rel, "rules", addresses, rep, seen)

		if len(selected.Imports) > 0 {
			result.Files[rel] = selected
		}

		return nil
	})
	if err != nil {
		return nil, fmt.Errorf("selecting project sources: %w", err)
	}

	return result, nil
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

func (s *Service) runSelectLayouts(nodes []models.Layout, base, file, parent string, selected *models.Selection[models.Layout, models.Patterns], rep *models.Report, seen map[string]bool) bool {
	type match struct {
		base  string
		index int
		star  bool
	}

	var matches []match

	excluded := false

	for i, node := range nodes {
		for _, anchor := range s.runAnchors(file, base, node.Layout) {
			rel := s.runRelative(base, anchor)

			ok, star := s.runMatches(node.For, rel)
			if !ok {
				continue
			}

			next := anchor
			if node.Layout == nil {
				next = path.Dir(file)
			}

			if s.runExcluded(node.Exclude, s.runRelative(next, file)) {
				excluded = true

				continue
			}

			matches = append(matches, match{base: next, index: i, star: star})
		}
	}

	ordinary := slices.ContainsFunc(matches, func(m match) bool { return !m.star })
	if len(matches) == 0 {
		if !excluded && !slices.Contains(selected.Unmatched, parent) {
			selected.Unmatched = append(selected.Unmatched, parent)
		}

		return !excluded
	}

	var addresses []string

	active := false

	for i, node := range nodes {
		address := fmt.Sprintf("%s[%d]", parent, i)

		var bases []string
		for _, m := range matches {
			if m.index == i && (!ordinary || !m.star) && !slices.Contains(bases, m.base) {
				bases = append(bases, m.base)
			}
		}

		if len(bases) == 0 {
			continue
		}

		if node.Layout != nil {
			branchActive := false

			for _, next := range bases {
				if s.runSelectLayouts(*node.Layout, next, file, address+".layout", selected, rep, seen) {
					branchActive = true
				}
			}

			if !branchActive {
				continue
			}
		} else if !slices.ContainsFunc(selected.Layouts, func(r models.Rule[models.Layout]) bool { return r.Path == address }) {
			selected.Layouts = append(selected.Layouts, models.Rule[models.Layout]{Path: address, Options: node})
		}

		active = true

		addresses = append(addresses, address)
	}

	s.runOverlap(file, parent, addresses, rep, seen)

	return active
}

func (*Service) runMatches(patterns []string, name string) (matched, fallback bool) {
	for _, pattern := range patterns {
		if helpers.GlobMatch(pattern, name) {
			if pattern != "*" {
				return true, false
			}

			matched, fallback = true, true
		}
	}

	return matched, fallback
}

func (*Service) runRelative(base, target string) string {
	if base == "." {
		return target
	}

	if base == target {
		return "."
	}

	return strings.TrimPrefix(target, base+"/")
}

func (*Service) runAnchors(file, base string, children *[]models.Layout) []string {
	if children == nil {
		return []string{file}
	}

	var result []string
	for current := path.Dir(file); ; current = path.Dir(current) {
		result = append(result, current)
		if current == base || current == "." {
			break
		}
	}

	return result
}

func (*Service) runExcluded(patterns []string, rel string) bool {
	for {
		for _, pattern := range patterns {
			if helpers.GlobMatch(pattern, rel) {
				return true
			}
		}

		if rel == "." {
			return false
		}

		rel = path.Dir(rel)
	}
}

func (*Service) runOverlap(file, group string, addresses []string, rep *models.Report, seen map[string]bool) {
	if len(addresses) < 2 || seen[file+"|"+group] {
		return
	}

	seen[file+"|"+group] = true
	rep.Violations = append(rep.Violations, models.Violation{
		Severity: "warning", Check: "rule-overlap", Rule: group, Path: file, Pos: file,
		Message: "multiple matching rules: " + strings.Join(addresses, ", "),
	})
}
