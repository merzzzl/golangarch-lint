# Acceptance

## Result

All tracked tasks, including execution of verification task 8.4, are complete.
The golangci check was subsequently executed through `go run` and **failed with
862 findings** on the current combined working tree. Completing the execution
task does not mean the quality gate passed. The older change's task 10.2
remains open. See [the follow-up report](golangci-lint.md).

The pre-implementation checkpoint remains in `stash@{0}` with message
`Checkpoint before add-ast-layer-dependencies implementation`. It was restored
using apply, not pop. Earlier draft-01 changes remain in the working tree;
there was no commit, reset, push, release, spec sync or archive.

## Verification commands

Go commands used the available Go 1.26.0 toolchain via PATH. The module directive
remains `go 1.25.0`; x/tools v0.42.0 declares Go 1.24.0. This run does not claim
an additional execution under a Go 1.25 binary.

- `GOPROXY=off GOWORK=off go test -count=1 -json ./...`: passed; 231 test/subtest
  pass events. Full output: `/tmp/opencode/ast-layer-tests.json`.
- `GOPROXY=off GOWORK=off go test -race -count=1 ./...`: passed.
- `go vet ./...`: passed.
- `go build -o /tmp/opencode/golangarch-lint-ast ./cmd/golangarch-lint`: passed.
- Self-lint with the built binary: exit 0, 0 errors, 0 warnings.
- Docs regeneration twice: byte-identical on the repository and AST fixture.
- `git diff --check`: passed.
- `openspec validate add-ast-layer-dependencies --strict`: valid. Informational
  archive notices about requirements not yet in main specs are expected until
  `simplify-config-draft-01` is synced first.
- `command -v golangci-lint` with toolchain and `/root/go/bin` on PATH: absent.

## Contract coverage

| Capability / behavior | Persistent tests |
| --- | --- |
| Strict draft-01 schema, AST types/unknown fields, names, references, selectors | config `TestConfig`, `TestASTConfig`, `TestPackageSelectorAddress` |
| Package selection, exact vs recursive, container dirs, layout limits, exclude/fallback/overlap | scope `TestSelection`, `TestFileSelector`, `TestScanBoundaries` |
| Independent source snapshot, excluded/invalid/platform source, parse once | controller `TestPipeline`, `TestParseOnce`, CLI `TestStandaloneBinary` |
| Membership, repeated selectors, conflicting layers, same package/layer, unassigned/external packages | astcheck `TestPermissions`, `TestNoLoader` |
| AST independent of rules/exclusions and separate imports permissions | controller `TestIndependentASTPipeline`, `TestIndependentDependencyPolicies` |
| Single typed load with composition-root context, no main needed, missing dependencies/type failures | astcheck `TestConcreteCalls`, `TestBuildAndLoading`, fixture harness load counter |
| Active GOOS/build tags/GOFLAGS and no test variants | astcheck `TestBuildAndLoading` |
| Aliased/dot/blank imports; non-call symbols, constants, inferred/aliased/generic types | astcheck `TestASTImportForms`, `TestSymbols` |
| No transitive inspection of hidden struct implementation | astcheck `TestTypesDoNotInspectHiddenImplementation` |
| Interface DI through parameters/constructors/fields, return flows, distinguishable implementers | astcheck `TestConcreteCalls`, `TestMultipleImplementations` |
| Function values, bound methods, generics, closures and immediate edges | astcheck `TestFunctionValuesAndGenerics`, `TestClosureTargetsAreImmediate`, `TestImmediateEdges` |
| Unknown and partially known dynamic calls retain errors and warnings | astcheck `TestOpenAndPartialTargets` |
| Multiline comments/gofmt, explanation/list validation, binding and invalid forms | astcheck `TestHints` |
| Hints never hide found targets, same-package exemption, explicit same-layer permission | astcheck `TestHintCannotHideTarget`, `TestHintSameLayerRequiresSelf` |
| Hint-only external package not in import graph, without second typed load | astcheck `TestExternalHintOnlyPackage` |
| Stdlib/external context has no implicit layer restrictions | astcheck `TestStandardLibraryContext`, `TestExternalHintOnlyPackage`, `TestPermissions` |
| CLI severity/counters/exit codes/text/JSON/provenance/determinism | CLI `TestReports`, `TestASTCallReport` |
| Docs without source/type loading, AST policies, disabled-mode wording and deterministic artifact | CLI `TestDocs`, templater `TestASTInstructions`, `TestSelfInstructionsGolden`, `TestEquivalentInstructions` |
| Self architecture and documented configuration examples | controller `TestSelfMutations`, `TestDocumentedConfigurations`, built binary self-lint |

## Built-binary acceptance fixture

The local module `/tmp/opencode/ast-acceptance` contains caller, contract, repo,
wire and orphan packages. Wire injects repo.Store into caller through a contract
interface. Caller has no source import of repo.

- Default config (`rules: []`, AST enabled): exit 1, one
  `ast-dependency-denied` at the interface call, no warnings.
- `empty.yml` (`ast: []`, source imports policy): exit 0, no findings.
- `warning.yml` (open function parameter in orphan): exit 0, one
  `ast-call-unresolved` warning, no errors.
- Docs succeeds and is deterministic with AST enabled.

## Limits and follow-up

VTA is conservative and not context-sensitive runtime execution. Reflection,
unsafe, plugins and arbitrary external injection are not a whole-program
soundness guarantee. Hints are trusted package declarations, not proof of method
resolution. Packages without a layer are intentionally unrestricted by AST.

The missing standalone golangci-lint binary was not an environment blocker:
the `go run` follow-up completed the check. Its findings still need remediation
before claiming a clean quality gate; no linters were disabled to obtain a pass.
Synchronize the older change before this one's deltas when separately requested;
the main specs are still the historical baseline. The change is not archived.
