package helpers_test

import "testing"

func TestGlob(t *testing.T) {
	t.Parallel()

	for _, tt := range []struct {
		pattern, name string
		want          bool
	}{
		{".", ".", true},
		{"*", ".", false},
		{"**", ".", true},
		{"a/*", "a/b", true},
		{"a/*", "a/b/c", false},
		{"a/?", "a/b", true},
		{"a/?", "a/bb", false},
		{"[a-z]*", "foo", true},
		{"[^a-z]*", "Foo", true},
		{"[^a-z]*", "foo", false},
		{`a/\*`, "a/*", true},
		{"a/**", "a", true},
		{"a/**", "a/b/c", true},
		{"a/**/b", "a/b", true},
		{"a/**/b", "a/x/y/b", true},
		{"a/*", "a", false},
		{"Service.*", "Service.run", true},
		{"{a,b}", "a", false},
		{"[!a]", "b", false},
	} {
		t.Run(tt.pattern+"/"+tt.name, func(t *testing.T) {
			t.Parallel()

			if err := ValidateGlob(tt.pattern); err != nil {
				t.Fatal(err)
			}

			if got := GlobMatch(tt.pattern, tt.name); got != tt.want {
				t.Fatalf("G01/G02 %q %q: %v", tt.pattern, tt.name, got)
			}
		})
	}

	for _, bad := range []string{"", "[", "a/["} {
		if ValidateGlob(bad) == nil {
			t.Fatalf("accepted %q", bad)
		}
	}
}
