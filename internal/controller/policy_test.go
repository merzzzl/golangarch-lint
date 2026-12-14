package controller_test

import (
	"reflect"
	"testing"

	"github.com/merzzzl/golangarch-lint/internal/controller"
)

func TestPolicyProjection(t *testing.T) {
	t.Parallel()

	const source = `version: draft-01
rules:
  - for: [absent]
  - for: [closed]
    layout: []
  - for: [open]
    layout:
      - for: [nested]
        layout: []
      - for: ['*']
        types: []
        vars: null
        funcs: [Run]
ast: [{name: app, for: [open], depends: []}]
`

	cfg, err := loadConfig(t, []byte(source))
	if err != nil {
		t.Fatal(err)
	}

	got := controller.PolicyForTest(cfg)
	if got.Version != string(cfg.Version) || len(got.Rules) != 3 || len(got.AST) != 1 {
		t.Fatalf("lost policy data: %+v", got)
	}

	if got.Rules[0].Layout != nil || got.Rules[1].Layout == nil || len(*got.Rules[1].Layout) != 0 {
		t.Fatal("absent and explicitly closed layout collapsed")
	}

	nodes := *got.Rules[2].Layout
	if nodes[0].Layout == nil || len(*nodes[0].Layout) != 0 || nodes[1].Layout != nil {
		t.Fatal("nested closed layout and leaf collapsed")
	}

	if nodes[1].Types == nil || len(*nodes[1].Types) != 0 ||
		nodes[1].Vars != nil || nodes[1].Consts != nil || (*nodes[1].Funcs)[0] != "Run" {
		t.Fatal("declaration-list presence changed")
	}

	if got.AST[0].For[0] != "open" || got.AST[0].Depends == nil || len(got.AST[0].Depends) != 0 {
		t.Fatal("layer data or explicit empty dependency list changed")
	}
}

func TestPolicyInputsAreDetached(t *testing.T) {
	t.Parallel()

	const source = `version: draft-01
layouts:
  shared: &shared
    - for: [nested]
      exclude: [skip]
      layout:
        - for: ['*']
          types: [Type]
          vars: [Value]
          consts: [Number]
          funcs: [Run]
rules:
  - for: [a]
    exclude: [skip]
    imports: [fmt]
    layout: *shared
  - for: [b]
    layout: *shared
ast:
  - {name: app, for: [a], depends: [base]}
  - {name: base, for: [b]}
`

	cfg, err := loadConfig(t, []byte(source))
	if err != nil {
		t.Fatal(err)
	}

	want, err := loadConfig(t, []byte(source))
	if err != nil {
		t.Fatal(err)
	}

	got := controller.PolicyForTest(cfg)
	got.Rules[0].For[0] = "changed"
	got.Rules[0].Exclude[0] = "changed"
	got.Rules[0].Imports[0] = "changed"
	branch := &(*got.Rules[0].Layout)[0]
	branch.For[0] = "changed"
	branch.Exclude[0] = "changed"
	leaf := &(*branch.Layout)[0]
	leaf.For[0] = "changed"
	(*leaf.Types)[0] = "Changed"
	(*leaf.Vars)[0] = "Changed"
	(*leaf.Consts)[0] = "Changed"
	(*leaf.Funcs)[0] = "Changed"
	got.AST[0].For[0] = "changed"
	got.AST[0].Depends[0] = "changed"

	if !reflect.DeepEqual(cfg, want) || (*got.Rules[1].Layout)[0].For[0] != "nested" {
		t.Fatal("service input mutation changed config or a sibling policy")
	}
}
