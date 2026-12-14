package declarations

import (
	"fmt"
	"io/fs"
	"path"
	"strings"
	"unicode"
)

// expandPrefix substitutes filename-derived public and private prefix patterns.
func expandPrefix(pattern, filename string) (string, error) {
	if !strings.Contains(pattern, "${public_prefix}") && !strings.Contains(pattern, "${private_prefix}") {
		return pattern, nil
	}

	var letters []rune

	for _, r := range strings.TrimSuffix(path.Base(filename), ".go") {
		if unicode.IsLetter(r) || unicode.IsDigit(r) {
			letters = append(letters, r)
		}
	}

	if len(letters) == 0 || !unicode.IsLetter(letters[0]) {
		return "", fmt.Errorf("%w: filename must start with a letter after prefix normalization", fs.ErrInvalid)
	}

	var suffix strings.Builder

	for _, r := range letters[1:] {
		lo, hi := unicode.ToLower(r), unicode.ToUpper(r)
		if lo == hi {
			_, _ = suffix.WriteRune(r)
		} else {
			_, _ = suffix.WriteRune('[')
			_, _ = suffix.WriteRune(lo)
			_, _ = suffix.WriteRune(hi)
			_, _ = suffix.WriteRune(']')
		}
	}

	public := string(unicode.ToUpper(letters[0])) + suffix.String()
	private := string(unicode.ToLower(letters[0])) + suffix.String()
	pattern = strings.ReplaceAll(pattern, "${public_prefix}", public)

	return strings.ReplaceAll(pattern, "${private_prefix}", private), nil
}
