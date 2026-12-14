# Configuration

Optional top-level `ast` declares named package layers independently of `rules`.
See [AST layer dependencies](ast.md) for the `name`/`for`/`depends` schema,
self-dependencies and local call hints. The only schema version remains
the YAML string `"draft-01"`.

[Documentation index](README.md)

Only the YAML string `version: "draft-01"` is accepted. Numeric versions,
`"1"`, `"2"`, missing versions and all other values are errors. There is no
legacy parser or migration command.

```yaml
version: "draft-01"
layouts:
  service: &service
    - for: [package.go]
      types: [Service]
      vars: ["Err*"]
      funcs: [New]
    - for: [run.go]
      funcs: ["Service.*"]
rules:
  - for: ["internal/services/*"]
    exclude: ["generated/**"]
    imports: ["${root}/internal/models"]
    layout: *service
```

`for` is always a nonempty array. Root rules select project-relative package
directories only; an exact path does not include subpackages (use `**`).
`exclude` is relative to each selected package or current layout base.
Layout branches select directories and contain `layout`;
leaves select files and contain `types`, `vars`, `consts`, `funcs`.
Branches cannot contain declaration lists. No declaration settings are inherited.

Omitted, null and empty declaration lists forbid that kind. `["*"]` permits all.
Omitted layout imposes no placement/declaration policy; `layout: []` allows no
Go source paths. Allowed files need not exist.

`layouts` is an optional mapping of reusable YAML sequences. Anchors are ordinary
YAML aliases, not named imports or executable templates. Cyclic aliases are
rejected by yaml.v3; the library error is returned.

Paths use `/`. Globs use Go `path.Match` per segment: `*`, `?`, `[a-z]`,
`[^a-z]`; a complete `**` segment spans zero or more levels. No regex, extglob
or brace expansion. Absolute selectors and `..` traversal are forbidden.
Only the exact `*` in rules/layout `for` is a fallback; AST selectors have no
fallback, and overlapping layers are errors. See [path selection](for.md).

`${root}` expands to the module path from root `go.mod` in imports and AST
comment target paths, not in package selectors or layer names.
`$module` is rejected. Filename-prefix placeholders belong only in declaration
lists; see [declarations](layout.md#declaration-lists).

Imports accepts only a list of permitted paths, never allow/deny mappings.
Missing imports, blank `imports:`, null and [] are equivalent: only standard-library
imports are permitted. Standard-library imports are always allowed.
Lists have no allow/deny or visibility mappings. Unknown keys, duplicate
keys, malformed patterns and multiple YAML documents are errors.

## Canonical formatting

`golangarch-lint --format .` rewrites only the selected YAML file after validating
the current schema. It does not need go.mod, load packages or inspect Go source.
Indentation is two spaces. String values use single quotes (an apostrophe inside
a value is doubled); ordinary keys are not forced into quotes.
Lists of values use `[]`, except nonempty imports, which uses a block list.
Structural rules/ast/layout lists remain block lists.

Formatting never adds or removes configuration keys. Missing fields remain
missing, null remains null, and every explicit empty list stays `[]`, including
imports and layout. This is important for explicit overrides of YAML merge.
Anchors, aliases, merge precedence, comments, order and literal placeholders are
preserved. Formatting does not add agent guidance. Only a fully recognized
managed header from earlier output is removed; user comments remain intact.
Writes are atomic, preserve permission bits and reject symlink files; invalid
input or a failed write leaves the original intact.
