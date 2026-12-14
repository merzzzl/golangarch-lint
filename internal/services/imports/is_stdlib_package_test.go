package imports_test

import (
	"testing"

	"github.com/merzzzl/golangarch-lint/internal/services/imports"
)

func TestStdlibClassification(t *testing.T) {
	t.Parallel()

	for _, tt := range []struct {
		name string
		want bool
	}{
		{"fmt", true},
		{"net/http", true},
		{"encoding/json", true},
		{"example.com/module/pkg", false},
		{"golang.org/x/tools", false},
		{"domainless/module", true},
	} {
		if got := imports.StdlibForTest(tt.name); got != tt.want {
			t.Errorf("%s: %v; want %v", tt.name, got, tt.want)
		}
	}
}
