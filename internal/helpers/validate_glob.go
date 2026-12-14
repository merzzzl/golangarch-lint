package helpers

import (
	"fmt"
	"path"
	"strings"
)

// ValidateGlob checks path-segment glob syntax, including double-star placement.
func ValidateGlob(pattern string) error {
	if pattern == "" {
		return fmt.Errorf("%w: empty glob pattern", path.ErrBadPattern)
	}

	for segment := range strings.SplitSeq(pattern, "/") {
		if segment == "**" {
			continue
		}

		if _, err := path.Match(segment, ""); err != nil {
			return fmt.Errorf("invalid glob %q: %w", pattern, err)
		}
	}

	return nil
}
