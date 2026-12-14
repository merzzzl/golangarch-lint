package astcheck

import (
	"fmt"
	"strings"

	"golang.org/x/mod/module"
)

func hintParse(h *hint, rootModule string) {
	marker := -1
	explained := false

	for i, comment := range h.group.List {
		if !strings.HasPrefix(comment.Text, "//") {
			h.failure = "use a contiguous // comment block"

			return
		}

		text := strings.TrimSpace(strings.TrimPrefix(comment.Text, "//"))
		if strings.HasPrefix(text, "golangarch:ast") {
			if text != "golangarch:ast depends" || marker >= 0 {
				h.failure = "expected exactly one golangarch:ast depends marker"

				return
			}

			marker = i

			continue
		}

		if marker < 0 {
			explained = explained || text != ""

			continue
		}

		target := strings.ReplaceAll(text, "${root}", rootModule)
		if strings.Contains(target, "${") || strings.ContainsAny(target, "*?[]\\") ||
			strings.HasSuffix(target, ".go") || strings.HasPrefix(target, "/") ||
			module.CheckImportPath(target) != nil {
			h.failure = fmt.Sprintf("expected exact package import path, got %q", text)

			return
		}

		h.packages = append(h.packages, target)
	}

	if marker < 0 || !explained || len(h.packages) == 0 {
		h.failure = "expected user explanation, golangarch:ast depends and nonempty package list"
	}
}
