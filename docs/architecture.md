# Internal architecture

[Documentation index](README.md)

The controller selects source paths once, parses each selected file once, then
passes one filesystem/AST snapshot to independent layout, declarations and
imports services. Services share data-only models but do not import each other or depend on
another check's diagnostics.

Config discovery/raw YAML reading is shared by the module-aware loader and the
formatter. Formatting uses YAML nodes and validates a semantic round trip before
an atomic replacement; it never marshals a module-expanded Config. The CLI
selects independent `--format`, `--docs`, `--lint` actions in that fixed order.
`main` explicitly calls `config.Load`, then `cfg.Validate()`, then the selected
controller actions. Load strictly decodes YAML (with an optional raw/module-free
mode); it does not perform semantic model validation, format or write.
`Config.Validate() error` checks only the already loaded model: it takes no bytes,
does not decode and performs no IO. `Config.Format` returns canonical bytes
without writing files; its round-trip safety checks remain independent.
The controller owns independent Lint/Docs/Format actions and atomic file output;
its constructor requires no configuration, and none of its actions loads config.
Format receives the validated raw model and original document metadata. Combined
format/docs/lint runs reload the module-aware policy after writing, then validate
it explicitly again in main before Docs/Lint.
Invocation metadata is kept outside the semantic YAML model.
The templater embeds its full validation/formatting reference in the binary, so
generation never depends on documentation files, git or source at runtime.

The selection service expands `for` contexts and local excludes, resolves sibling
fallback, retains stable rule addresses and reports actual overlaps. Layout
checks closed source coverage and package names. Declarations check explicit
name lists; imports check ImportSpec paths. The templater uses configuration
only, with no source scan.

Without `ast` there is no go/packages loading, SSA, type checking, dependency
download or compilation. All selected platform/tagged files are parsed separately. Type
errors do not stop lint; selected syntax errors do. Excluded/unselected invalid
source is not parsed. Empty selections succeed.

An optional independent `astcheck` service performs package/type loading and
SSA/VTA analysis for the active build. It owns a separate typed snapshot and
never changes source-only imports semantics. All layer functions are checked;
other active root-module packages supply DI/value-flow context. The Go command
provides active filenames before one typed load; root-module package hints are
included even without source imports. Required load/type errors fail lint.
Rules/layout exclusions do not hide those errors. See [AST dependencies](ast.md).

The typed snapshot indexes SSA stores and return values once, and call targets
once per callgraph. Store lookup preserves exact-address matching and
`types.Identical` field-owner type matching, including aliases/generic instances.
Unknown-value analysis lazily builds a dependency graph keyed by SSA value and
tuple-result index. A worklist propagates open inputs backwards through cycles
to a fixed point; completed answers are reused within that snapshot only.
This avoids rescanning every function on each read without narrowing the SSA/VTA
scope, suppressing unresolved warnings or dropping known forbidden targets.
The indexes and memoized graph are released with the analysis, not cached globally.
Callgraph-only wrapper targets still supply return values, while Store indexing
retains the original function set. Malformed SSA/callgraph failures remain
operational errors, not successful reports with unresolved warnings.

The repository's own source conventions are defined by `.golangarch.yml`:
Models and helpers use filename-based names, config/controller methods are
qualified by their owning type, basic services use package.go and run.go, and
astcheck has private helper models and filename-bound implementations. These are
repository policies, not universal built-in conventions.

Config models and YAML decoders live in types.go, controller entry points in
lint.go/docs.go/format.go, and public Service.Run wrappers in package.go. Implementation
helpers are private and filename-prefixed. AST helper models are private in
package.go, with filename-prefixed free functions operating on them.

All service packages may import `golang.org/x/**`; this permission is intentionally
shared, not restricted to astcheck. Services consume `models.Policy` and related
data, never import `config`, and never depend on each other. The controller
projects validated config into independent service inputs, preserving absent
and explicit empty layouts and copying mutable lists.

Config owns schema/YAML validation and does not import helpers. Declaration
prefixes/receivers belong to declarations; standard-library classification to
imports; docs command construction to controller. Helpers contain only generic
glob operations. Literal selector filesystem checks belong to the selecting
services, not the pure `Config.Validate`.

The repository self-check assigns exactly three AST layers:
`cli → controller → services`. Same-package operations remain allowed; direct
CLI-to-service, reverse and inter-service package dependencies are forbidden.
Config, models and helpers are not assigned AST layers: source `imports` policies
remain their dependency gate. Required type loading may still read those packages.
Acceptance requires zero errors, not zero unresolved-call warnings.
