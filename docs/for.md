# For: path selection

[Documentation index](README.md)

Root `rules.for: [...]` and `ast.for` select project-relative package directories,
never files. File paths and file globs such as `internal/mail/*.go` are errors.
An exact `internal/mail` selects only that package; use `internal/mail/**` for
its packages recursively. A container directory without its own Go files is not
a package. Unselected files are not checked by source policies.
Hidden entries, symlinks and `*_test.go` are skipped. No matching file is required.

Nested `layout.for` still selects files or directories relative to its parent
base. Layout cannot add packages not selected by the root rule. Each selected
package has its own `exclude` base; file excludes remain supported:

```yaml
rules:
  - for: ["internal/services/*", "internal/jobs/*"]
    exclude: ["generated.go"]
    imports: []
```

This excludes generated.go separately inside every matched service/job package.
Parent exclusions remain active below their branch; an independent rule may
still check the same file. Excluded files are not parsed unless another rule
selects them. The optional typed AST stage has independent selection and loading.

All ordinary matching policies run independently. Multiple matching rules produce
`rule-overlap` warnings on real files, not a configuration failure. Allowed names
or imports are not unioned. Matching two patterns in one `for` runs that rule once.

In rules/layout, only exact `*` is fallback among siblings at its own level. Any non-excluded
ordinary match suppresses that fallback. `*.go` and `**` are ordinary patterns.
Two matching fallbacks both run and warn. Child matches do not suppress a
parent branch; there is no last-wins cascade.

AST selectors have no fallback: matching two different layers is an error.
