package imports

import "strings"

// isStdlibPackage applies the documented import-path heuristic for standard packages.
func isStdlibPackage(p string) bool {
	firstSlash := strings.Index(p, "/")

	first := p
	if firstSlash > 0 {
		first = p[:firstSlash]
	}

	return !strings.Contains(first, ".")
}
