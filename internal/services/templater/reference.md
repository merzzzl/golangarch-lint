## Instructions for agents

Use this document as the reference for the configured architecture and the
validator's behavior. You do not need git history or implementation source to
interpret these rules. Read implementation source when actually changing code,
not to guess what a configuration field means.

Do not edit the architecture YAML without an explicit user request. Do not weaken
rules to make violations disappear. This document is generated: change the
configuration or generator when explicitly requested, then regenerate it.

Run `golangarch-lint --lint .` to check, `golangarch-lint --docs .` to regenerate
these instructions, and `golangarch-lint --format .` to canonicalize YAML.
Actions can be combined: `golangarch-lint --format --docs --lint .`.
They run once in that order, regardless of flag order. Use double-dash flags
before the optional root. An explicit `--config path` is working-directory-relative.
No action or `--help` shows help; invalid flags show an error and help.
Reports are always text, not JSON.

## Configuration and formatting

Only the YAML string version `draft-01` is supported. Unknown fields, duplicate
keys, multiple YAML documents, malformed patterns and cyclic aliases are errors.
There is no migration or compatibility mode.

Canonical YAML uses two-space indentation and single-quoted string values;
apostrophes inside a value are doubled. Ordinary keys are not forced into
quotes. Lists of values such as `for`, `funcs` and `depends` use flow `[]`.
Nonempty `imports` and structural lists of rules, layers and layout nodes use
block sequences. Formatting never adds or removes configuration keys: absent
stays absent, null stays null, and every explicit empty sequence stays `[]`.
This includes empty `imports` and `layout`. Anchors, aliases, merge overrides,
field order, user comments and literal placeholders are preserved.
The formatter never adds agent guidance to YAML. It removes only a fully
recognized managed header from earlier output and preserves user comments.

For example, this source-only policy permits standard-library imports and this
module's model packages, with two permitted file shapes:

```yaml
version: 'draft-01'
rules:
  - for: ['internal/usecases/*']
    imports:
      - '${root}/internal/models/**'
    layout:
      - for: ['package.go']
        types: ['Service']
        funcs: ['New']
      - for: ['*.go']
        funcs: ['Service.${private_prefix}*']
```

In this example the ordinary `*.go` also matches `package.go`, so both leaf
policies apply there and produce an overlap warning; use the exact `*` fallback
instead when the second leaf should apply only to other files.

YAML aliases reuse data; they are not another policy-precedence mechanism.
With `<<` merge, explicitly written fields override inherited fields. Lists
replace one another; they are never concatenated. An explicit empty list can
therefore be significant even when a missing standalone list has the same default.
Formatting does not flatten aliases, expand module paths or change permissions.
It validates before writing, replaces the selected regular file atomically,
preserves permission bits and refuses symlink files. It does not need go.mod
or inspect sources; it never regenerates this document unless `--docs` is selected.

## Selecting packages and files

Root `for` selects project-relative **package directories**, never individual
files. Exact paths select only that package; use `**` for subpackages. A directory
without its own non-test Go files does not select all its child packages.
Multiple package matches have separate layout/exclude bases. There is no global
coverage requirement for unselected sources.

Source checks skip hidden entries, symlinks and `*_test.go`. Selected platform
and build-tag source variants are checked independently, without loading types
or requiring installed dependencies. Selected syntax/read errors are operational
failures; type errors alone do not prevent source checks.

Nested layout paths are relative to the current parent base. Layout never adds
packages not selected by the root rule. Excludes are relative to each selected
package or layout branch; a matching excluded directory also excludes its
descendants within that application. Parent exclusions stay active while
descending. Exclusion by one policy does not disable another matching policy.

## Globs, independent rules and fallback

Paths use `/`. Globs use Go `path.Match` in each segment: `*` matches characters
within one segment, `?` matches one character, `[a-z]` is a character class and
`[^a-z]` negates it. A complete `**` segment spans zero or more path segments.
Thus `models/**` includes models itself and all descendants; `models/*` includes
one level below models, not models itself. These are not regex or shell
brace/extglob patterns. Absolute selectors and parent `..` traversal are forbidden.

Every ordinary matching policy is checked independently. Permissions are not
unioned and a later rule does not override an earlier one. Actual overlaps
produce warnings. Matching several patterns of the same rule does not duplicate
the rule's checks.

Only an exact `*` element in a rules/layout `for` is a sibling-local **fallback**:
it applies where no ordinary non-excluded sibling matches. For other files
means this fallback, not an unrestricted exception. `*.go` and `**` are ordinary
patterns. All matching fallbacks apply when none is suppressed. A child match
does not disable its already selected parent branch. AST layers have no fallback;
a package assigned to different layers is a configuration error.

## Layout and declarations

Missing/null layout imposes no placement or declaration restrictions. An explicit
`layout: []` permits no selected source files. A nonempty layout requires every
selected source to match a file leaf. Allowed files need not exist; empty
directories and non-Go files do not acquire file-existence requirements.
Package names must match their directory, except `main` and the project root.

A branch selects directories and has nested layout; a leaf selects files and
contains declaration lists. Do not mix branch layout with declaration lists.
Unlisted declaration kinds are forbidden: missing, null or empty `types`, `vars`,
`consts` or `funcs` permits none of that kind. A `*` permission explicitly permits
all matching names. Child nodes do not inherit declaration permissions.

Only top-level declarations are checked. Types include aliases, interfaces,
structs, named scalars and generic types. Each name in a grouped variable or
constant declaration is checked separately. `_` has no implicit exemption.
Local declarations, struct fields and interface method entries are not separate
top-level declarations.

Functions match their name. Methods match **Receiver.Method** without pointer
or generic decorations. Globs match the entire resulting name, not just its
method component; a broad function prefix can also match a private receiver.
Do not assume exported/unexported filtering beyond the actual configured globs.

### Filename prefixes

The placeholders \${public_prefix} and \${private_prefix} derive from the filename,
not its receiver type. Strip `.go`, remove separators/non-letter/non-digit
characters, then fix only the first letter to upper/lower case. Subsequent
letters accept either case. The normalized name must begin with a letter.
There is no implicit trailing wildcard: add `*` explicitly when wanted.

For `save_item.go`, `${public_prefix}` matches forms such as `SaveItem` and
`${private_prefix}` starts with lowercase `s`. A method pattern such as
`Service.${private_prefix}*` in that file permits `Service.saveItem...`, not an
arbitrarily named method. Placeholder permissions do not automatically permit
the receiver's type declaration.

## Source imports

`imports` is only a list of permitted import-path globs; mappings such as
allow/deny are not supported. Missing imports, blank `imports:`, null and `[]`
all permit only standard-library imports. With a nonempty list, other imports
must match a listed pattern. Standard-library imports are always allowed.
Classification currently uses the heuristic that the first import-path segment
contains no dot; domainless project paths can therefore be misclassified.

The placeholder \${root} means the module import path from root go.mod, never
a filesystem path. It is supported in import permissions and AST hint target
paths, not in package selectors or layer names. Filename-prefix placeholders
belong in declaration-name lists. The obsolete `$module` placeholder is rejected.

Alias, dot and blank imports are checked by their original paths. Every matching
root policy applies independently. Nested layout leaves do not grant imports.
This check uses source ImportSpec paths only: it does not resolve interface
implementations or impose separate call/signature restrictions.

## Optional typed AST layers

Only a nonempty `ast` enables package/type loading and SSA/value-flow analysis.
It needs a Go toolchain and loadable dependencies for the active GOOS, GOARCH and
build tags, including GOFLAGS, without test variants. All functions of selected
layers are checked, not only those reachable from main. Other active root-module
packages supply injection/value-flow context. Source exclusions do not hide
errors in required typed packages. The typed snapshot is separate from the
build-independent source snapshot and may parse active sources again.

Each layer has a unique nonempty name, package-directory selectors and a
`depends` list of exact existing layer names. Forward/self references are allowed;
layer-name globs are not. A package belongs to at most one layer. Missing/empty
depends forbids dependencies on other packages of named layers.

Same-package references are always allowed. Different packages of one layer
require explicit self-dependency. Callers or targets without a layer, including
stdlib and external packages, have no AST layer restrictions. Source imports
permissions remain independent and may still forbid an otherwise allowed edge.

AST checks imports, functions/methods as values, used types/aliases/generic
arguments, variables, constants and possible immediate concrete call targets.
It does not recursively attribute the hidden fields or implementation calls of
an allowed named type to its user. A forbidden implementation reached through
an interface remains a forbidden immediate dependency. Ordinary `A -> C -> B`
checks A-to-C and C-to-B independently; A does not need to allow B just because
C calls it.

Targets are conservative possibilities, not exact runtime traces. Value-flow
analysis refines interface/function values rather than using every implementing
type in the project as a target. Reflection, unsafe, plugins and arbitrary open
inputs cannot in general be resolved completely. A known forbidden target is an
error. Unknown/partially unknown dynamic targets produce `ast-call-unresolved`
warnings; they never erase known errors.

### Trusted local call hints

Declare possible implementation **packages**, not permission overrides:

```go
// The implementation is injected by the application.
// golangarch:ast depends
// ${root}/internal/repos/postgres
// ${root}/internal/repos/redis
return s.store.Save(ctx, item)
```

Require one contiguous `//` block with a nonempty user explanation, the exact
marker and one or more exact package import paths, one per line. No globs, file
paths, blank separating line or intervening statement. The block binds only to
the immediately following statement with one actual call (including return,
assignment, expression, go or defer). Type conversions do not count as calls.
Split expressions with multiple calls; a hint never covers a whole function or
package. The caller package/layer is determined automatically.

A valid hint adds targets, applies ordinary depends permissions and replaces only
that call's unresolved warning. Hints never remove automatically found targets or
override forbidden dependencies. They are trusted author declarations, not proof
of a concrete method target. Invalid hints are `ast-hint-invalid` errors and do
not suppress the original unknown-target warning.

## Results and limitations

Errors fail lint with exit 1; warnings alone do not. Invalid arguments/config,
source read/syntax failures, typed load failures and output errors return 2.
Successful actions and help return 0. Findings are deterministically sorted by
path, position, check and message. Operational errors stop subsequent actions;
already completed file writes are not rolled back.

`--docs` only describes policy; successful generation does not prove compliance.
It requires valid configuration and root go.mod but never scans source or loads
types. This linter does not replace compilation, tests or a build matrix.
