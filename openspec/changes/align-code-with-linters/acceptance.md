# Acceptance

## Result

Source cleanup, architectural refactoring and coverage tooling are implemented.
Both linters exit 0 with zero source findings; all tests, race, vet and build
pass. No baseline failures are skipped. At the original verification, tasks
5.2/5.4 and the older quality gate 10.2 remained open because the unchanged
configuration emitted deprecation notices; no historical clean-stderr claim
is made.

The user later authorized a separate configuration policy and completion through
`modernize-golangci-config`. Its full warning-free lint, architecture, normal/race,
Go 1.25 and coverage gates now pass; see
`../modernize-golangci-config/acceptance.md`. The pending gates are resolved on
that explicitly approved new configuration. Original logs, hashes and coverage
below remain the historical cleanup-stage measurements.

## Verification

Available primary toolchain: Go 1.26.0; module remains Go 1.25.0.
The normal full suite also passed under actual Go 1.25.0.

Successful commands (exit 0):

- `go test -count=1 ./...`: `/tmp/opencode/align-final-tests.txt`.
- `go test -race -count=1 ./...`: `/tmp/opencode/align-final-race.txt`.
- `GOTOOLCHAIN=go1.25.0 go test -count=1 ./...`:
  `/tmp/opencode/align-go125-tests.txt`.
- `make lint BINARY=/tmp/opencode/golangarch-aligned`: build, vet, pinned
  golangci-lint v2.16.0 (`0 issues.`), then full
  `--format --docs --lint .` (`0 error(s), 0 warning(s)`).
  Log: `/tmp/opencode/align-make-lint.txt`.
- `COVERAGE_DIR=/tmp/opencode make coverage`: full atomic unit/integration
  coverage plus instrumented CLI subprocesses, native covdata merge/textfmt,
  function/HTML reports and duplicate-block/CLI-counter assertions.
  Log: `/tmp/opencode/align-coverage-final.txt`.
- `openspec validate align-code-with-linters --strict`, `git diff --check`
  and `gofmt -l cmd internal`: pass/clean.
- A second self-docs generation is byte-identical; GOLANGARCH.md SHA-256:
  `8dd10940c35a82daf51f4aaf15cb25b070376647d5441fdb7d686c74c7fe700a`.
  YAML is unchanged by docs.

No new nolint/nosec/ignore, exclusions, test skips, runtime dependencies or
changed Go directive were used. The existing source-only standalone checks
still execute without Go in PATH. Normal binaries are not coverage-instrumented.

## Coverage

Weighted production statement coverage: **1075 / 1182 = 90.95%**.
`go tool cover -func` shows 90.9% at its one-decimal precision.
No arithmetic averaging of package percentages or branch-coverage claim.

| Production package | Covered statements | Statements | Coverage |
| --- | ---: | ---: | ---: |
| cmd/golangarch-lint | 107 | 117 | 91.45% |
| internal/config | 248 | 282 | 87.94% |
| internal/controller | 16 | 17 | 94.12% |
| internal/dto | 0 | 0 | n/a |
| internal/helpers | 83 | 90 | 92.22% |
| internal/services/astcheck | 331 | 373 | 88.74% |
| internal/services/declarations | 38 | 38 | 100.00% |
| internal/services/imports | 11 | 11 | 100.00% |
| internal/services/layout | 11 | 11 | 100.00% |
| internal/services/scope | 127 | 137 | 92.70% |
| internal/services/templater | 103 | 106 | 97.17% |

Final artifacts: `/tmp/opencode/golangarch-coverage.GyFakS/`.

- `coverage.txt`: merged atomic production profile; no *_test.go source files.
- `coverage.html`: browsable statement report.
- `functions.txt`, `packages-coverage.txt`, `total.txt`: exact result breakdowns.
- `packages.txt`, `toolchain.txt`, `tests.txt`: scope/tool/run provenance.
- Native metadata/counters remain in unit, cli and merged subdirectories.
  97 CLI counter files were collected, including generated-shell guidance and
  the independently built standalone binary. main has nonzero covered blocks.

Every production block contributes to the denominator only once. The empty DTO
package has no executable statements, so n/a is not a package exclusion.
The earlier trial run produced the same 1075/1182 result.

Main remaining uncovered areas include filesystem/IO failures in config
discovery and atomic replacement, some conservative value-flow/type forms and
templater exclusion/padding paths. This measurement is not a promise of full
runtime-path coverage.

## Original immutable rules and deprecation notices (historical)

The cleanup-stage hashes matched the approved baseline:

- `.golangarch.yml`: `7399a6f1d42d94486001f24ad230c6bf3ef763fa4b6123ac66e469a0918e4583`
- `.golangci.yml`: `7da1252992f25065dde33ed23ead628e9723d36f6330567680035f903a59e1ac`

golangci-lint v2.16.0 emitted notices that gofumpt extra-rules is deprecated
and gomodguard was replaced by gomodguard_v2. These are configuration/tooling
notices, not source findings. They were not hidden by logging flags or fixed by
changing rules. Acceptance was left open, not silently granted. The user later
chose the separately authorized configuration update documented above.

## Baseline

The immutable config hashes match design D1.
Fresh full baseline runs, all exit 1:

- golangci-lint v2.16.0: 862 findings.
  `/tmp/opencode/align-baseline-golangci.txt`
- golangarch-lint: 55 errors, 0 warnings.
  `/tmp/opencode/align-baseline-golangarch.txt`
- `go test -count=1 ./...`: existing TestSelfMutations/path failure.
  `/tmp/opencode/align-baseline-tests.txt`

These were baseline failures, not accepted final exceptions; all are resolved.

The user approved adopting the externally whitespace-only modified golangci
config as the new immutable baseline: SHA-256
`7da1252992f25065dde33ed23ead628e9723d36f6330567680035f903a59e1ac`.
Only one blank line before issues was removed; rules did not change.

## Scope and follow-up

Config models/decoders moved to types.go; validation and explicit typed
format-only loading use allowed entry points. Controller entry points now live
in lint.go/docs.go; service Run wrappers live in package.go, with filename-bound
private implementations and AST helper functions.

Tests use external packages and minimal standard export_test.go bridges where
whitebox assertions are necessary. The stale self path mutation now checks a
real forbidden declaration, with separate allowed-fallback and closed-layout
coverage. Assertions for parse-once, loader boundaries, permissions, hints,
provenance and formatter graph/atomic behavior remain.

No commit, push, release, spec sync or archive. User work was not reset.
Future sync order remains the four earlier changes, then this refactor change.
