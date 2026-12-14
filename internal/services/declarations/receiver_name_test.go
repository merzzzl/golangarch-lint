package declarations_test

import (
	"go/parser"
	"testing"

	"github.com/merzzzl/golangarch-lint/internal/services/declarations"
)

func TestReceiverName(t *testing.T) {
	t.Parallel()

	for _, tt := range []struct{ expression, want string }{
		{"Service", "Service"},
		{"*Service", "Service"},
		{"Service[T]", "Service"},
		{"*Service[K, V]", "Service"},
		{"(Service)", "Service"},
		{"[]Service", ""},
	} {
		tree, err := parser.ParseExpr(tt.expression)
		if err != nil {
			t.Fatal(err)
		}

		if got := declarations.ReceiverForTest(tree); got != tt.want {
			t.Errorf("%s: %s; want %s", tt.expression, got, tt.want)
		}
	}
}
