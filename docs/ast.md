# AST layer dependencies

The repository's own policy checks exactly `cli → controller → services`.
It does not assign config/models/helpers to AST layers; their imports remain
subject to source policy. Cross-service package dependencies are prohibited.
The quality gate requires zero errors and keeps unresolved-call warnings visible.

[Documentation index](README.md)

`ast` is an optional, independent check of dependencies between named layers.
Without it (or with `ast: []`), lint does not load packages, types or call graphs.

```yaml
version: "draft-01"
rules: []
ast:
  - name: usecase
    for: ["internal/usecases/**"]
    depends: [service]
  - name: service
    for: ["internal/services/**"]
    depends: [service, repository]
  - name: repository
    for: ["internal/repos/**"]
    depends: []
```

`for` matches project-relative package directories, not files or import paths.
Exact paths select one package, `**` includes subpackages. Each package belongs
to at most one layer; overlapping layers are errors, not fallback policies.
Repeated selectors in one layer are harmless. No matching package is required.

Names must be nonempty and unique. `depends` lists exact declared layer names,
not globs. Forward references are allowed. Missing and empty `depends` both
forbid dependencies on other packages of named layers.

Imports, calls, function/method values, types, variables and constants are
dependencies. Calls within one package are always permitted. Different packages
of one layer require explicit self-dependency (`service` above). Project packages
without a layer, standard-library and external packages are not restricted by
`ast.depends`; source `imports` policies still apply independently.

Only immediate call edges are checked: `A -> service -> repository` does not
require A to allow repository, but `A -> interface(repository)` does.

## Environment and accuracy

The enabled stage requires a Go toolchain and loadable dependencies. It checks the
active GOOS, GOARCH and build tags (including GOFLAGS), without test variants.
All functions in selected layers are checked, including library code unreachable
from main. Other active packages of the root module provide value-flow context.
Loading/type errors are operational failures, not successful empty reports.

Source checks still parse all selected platform variants independently. Typed
analysis uses a separate snapshot and may parse active sources again.
Source exclusions do not hide loader errors in required packages.

Value-flow analysis finds possible immediate targets rather than treating every
type implementing an interface as a target. It can merge flows conservatively;
its results are not an exact runtime trace. Reflection, unsafe, plugins and open
external inputs cannot in general be resolved completely. An unresolved dynamic
target produces warning `ast-call-unresolved`; a known forbidden target is an
error even when other targets remain unknown.

## Local declarations of possible target packages

For one immediately following call, declare trusted possible implementations:

```go
// The implementation is injected by cmd/api.
// Both configured backends are possible here.
// golangarch:ast depends
// ${root}/internal/repos/postgres
// ${root}/internal/repos/redis
return s.store.Save(ctx, item)
```

The contiguous `//` block requires at least one nonempty explanatory line before
the exact marker and at least one exact package import path after it. `${root}`
means the module path from root go.mod, never a filesystem path. Globs, file
paths and unknown packages are invalid. No blank line or intervening statement
may separate the block from the call. Split expressions containing multiple
calls; annotations never apply to a whole function or package.

The caller's package and layer are inferred. Declared packages are added to
automatically found targets and checked by the same `depends` policy. A valid
declaration replaces only this call's unresolved warning. It cannot remove a
found forbidden target or override permissions. The author is trusted to supply
the possible packages; the comment does not prove a concrete method target.
Invalid declarations produce `ast-hint-invalid` errors and do not suppress the
original warning.
