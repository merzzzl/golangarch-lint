# Imports

[Documentation index](README.md)

Imports checks source import paths only, including alias, dot and blank imports.
It never resolves calls, interface implementations or transitive dependencies.
Dependencies need not be installed for this check. Root selectors select whole
packages; file selectors are invalid.

The independent optional [AST stage](ast.md) checks named-layer dependencies
including concrete call targets and typed symbol uses. Neither policy overrides
the other. `imports` itself never gains type-loading requirements.

```yaml
imports:
  - "${root}/internal/models/**"
```

`${root}` is the module path from the root go.mod, not a filesystem path.
`models/**` matches models itself and all subpackages. `models/*` matches just
one level below models, not models itself.

Only list syntax is supported; mappings such as allow/deny or {} are errors.
Missing imports, blank `imports:`, null and [] all permit standard-library
imports only. Other imports require a matching listed glob. Standard-library
imports are always permitted and cannot be denied.
Standard library uses the existing heuristic: the first path segment has no dot.
Domainless module paths can therefore be misclassified; this is a known limitation.

Each matching root rule checks imports independently. Permission in one rule
does not override a prohibition in another. Nested layouts do not add import
permissions; use a separate root rule for a different dependency policy.

All selected non-test source files are checked, including files excluded from
the current build by tags or GOOS/GOARCH. See [path selection](for.md).
