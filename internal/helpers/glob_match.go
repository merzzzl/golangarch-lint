// Package helpers implements shared glob, path and declaration-name operations.
package helpers

// GlobMatch matches slash-separated paths with segment-aware double stars.
func GlobMatch(pattern, name string) bool {
	return GlobMatchSegments(GlobSplitPath(pattern), GlobSplitPath(name))
}
