package config_test

import (
	"strings"
	"testing"
)

func TestImportsList(t *testing.T) {
	t.Parallel()

	for _, field := range []string{"", "imports:", "imports: null", "imports: []"} {
		cfg, err := loadConfig(t, []byte("version: draft-01\nrules:\n  - for: ['.']\n    "+field))
		if err != nil || len(cfg.Rules[0].Imports) != 0 {
			t.Fatalf("%q: %v %+v", field, err, cfg)
		}
	}

	for _, value := range []string{"{}", "{allow: []}", "{deny: [os]}", "{allow: [], deny: []}", "fmt", "123", "true", "[123]", "[null]", "['']", "['[']"} {
		_, err := loadConfig(t, []byte("version: draft-01\nrules: [{for: ['.'], imports: "+value+"}]"))
		if err == nil {
			t.Errorf("accepted imports: %s", value)
		} else if !strings.Contains(err.Error(), "rules[0].imports") {
			t.Errorf("missing rule address for %s: %v", value, err)
		}
	}

	_, err := loadConfig(t, []byte("version: draft-01\nrules: [{for: ['.'], imports: ['']}]"))
	if err == nil || !strings.Contains(err.Error(), "rules[0].imports") {
		t.Fatal(err)
	}
}
