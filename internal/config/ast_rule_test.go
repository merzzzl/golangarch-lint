package config_test

import (
	"strings"
	"testing"
)

func TestASTConfig(t *testing.T) {
	t.Parallel()

	for _, tt := range []struct {
		body string
		ok   bool
	}{
		{"", true},
		{"ast: []", true},
		{"ast: [{name: A, for: [a], depends: [A, B]}, {name: B, for: [b]}]", true},
		{"ast: [{name: A, for: ['**']}]", true},
		{"ast: [{name: A, for: [a], depends: []}]", true},
		{"ast: {}", false},
		{"ast: [{for: [a]}]", false},
		{"ast: [{name: A, for: []}]", false},
		{"ast: [{name: A, for: [a.go]}]", false},
		{"ast: [{name: A, for: ['a/*.go']}]", false},
		{"ast: [{name: A, for: a}]", false},
		{"ast: [{name: A, for: [a], depends: B}]", false},
		{"ast: [{name: A, for: [a], depends: [B]}]", false},
		{"ast: [{name: A, for: [a], depends: ['*']}]", false},
		{"ast: [{name: A, for: [a], dependes: []}]", false},
		{"ast: [{name: A, for: [a]}, {name: A, for: [b]}]", false},
		{"ast: [{name: '*', for: [a]}]", false},
	} {
		t.Run(tt.body, func(t *testing.T) {
			t.Parallel()

			_, err := loadConfig(t, []byte("version: draft-01\nrules: []\n"+tt.body))
			if (err == nil) != tt.ok {
				t.Fatalf("ok=%v: %v", tt.ok, err)
			}
		})
	}

	_, err := loadConfig(t, []byte("version: draft-01\nast: [{name: A, for: [a.go]}]"))
	if err == nil || !strings.Contains(err.Error(), "ast[0].for") {
		t.Fatal(err)
	}
}
