package helpers

import "strings"

// GlobSplitPath splits a policy path into slash-separated segments.
func GlobSplitPath(p string) []string {
	p = strings.TrimPrefix(p, "/")
	if p == "" || p == "." {
		return nil
	}

	return strings.Split(p, "/")
}
