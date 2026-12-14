# Acceptance

## Result

The approved configuration and source cleanup are implemented. The full pinned
golangci-lint run exits 0 with **0 issues**, without configuration warnings.
The architecture pipeline exits 0 with **0 error(s), 0 warning(s)**.
Normal/race tests, vet, build, Go 1.25 tests and coverage all pass.

Artifact root: `/tmp/opencode/modernize-final.IoqgOb/`.

## Explicit authorizations and final policy

The initial audit proposed a minimal 95→94 migration. The user subsequently
selected the active set, enabled all internal checks for diagnostic triage,
approved six revive exclusions, added eleven more linters and chose
`default: all` plus an explicit disable list. Final sets are exactly:

- 82 enabled / 33 disabled, compared by names with the approved diagnostic
  profile and checked into `scripts/linters.enabled.txt` /
  `scripts/linters.disabled.txt`; no enabled deprecated linter.
- All revive rules except line-length-limit, add-constant,
  cognitive-complexity, cyclomatic, function-length, max-public-structs.
- All configured available gocritic/staticcheck/govet checks.
- Gosec low/low with separately authorized **G204/G304/G306 exclusions**.
  The earlier proposal for three local G306 comments was superseded by the
  user's explicit rule-level exclusions. No new source suppression was added.
- Four formatters: gci, gofmt, gofumpt, goimports. The three gofumpt extra flags
  preserve ExtraRules behavior; gofmt rewrite rules remain unchanged.
- Existing nakedret max-func-lines: 0, testifylint enable-all and other explicit
  settings were retained when those linters were returned to the active set.

The original expanded diagnostic report had 1194 findings. Six agreed revive
exclusions reduced it to 174. The three later gosec exclusions account for 27
reviewed findings. Remaining source diagnostics were corrected, not hidden by
file/package/test exclusions or additional disabled rules.

## Source and regression changes

- Added package/exported documentation rather than disabling doc rules.
- Removed shadowing, named ambiguous results and aligned struct fields.
- Formatter still operates on yaml.Node: key order, aliases/merges, comments,
  missing/null/empty values and permission preservation remain covered.
- Replaced control-flag helpers with explicit key/value handling and policy
  input; split anonymous nested models without weakening architecture rules.
- Added TestGoListJSONKeys: real capitalized go list keys and camelCase variants
  decode all package/module fields despite the tagliatelle-compatible tags.
- TestMain cancels the build context before any os.Exit path; test exit,
  standalone execution and coverage subprocess behavior are preserved.
- Kept synthetic 0640/0644 permission cases, symlink/atomicity/failure tests,
  architecture mutation tests and all source/test packages in the quality runs.

## Verification

Toolchains verified: Go 1.26.0 primary, actual Go 1.25.0 compatibility suite.
The application directive and dependencies are unchanged.

All commands below exit 0:

- `make lint BINARY=/tmp/opencode/modernize-final.IoqgOb/golangarch-lint`:
  `make-lint.log`; includes build, config smoke, vet, full golangci run and
  `--format --docs --lint .`.
- `go test -count=1 ./...`: `final-tests.log`.
- `go test -race -count=1 ./...`: `final-race.log`.
- `GOTOOLCHAIN=go1.25.0 go test -count=1 ./...`: `final-go125.log`.
- Repeated full golangci run: `repeat-lint.log` contains `0 issues.`.
- Repeated `make lint-config`: `repeat-config.log`, all probes pass.
- `make coverage`: `coverage.log`.
- `gofmt -l cmd internal`: empty; `bash -n scripts/lint-config.sh
  scripts/coverage.sh`: pass; `git diff --check`: clean.
- Strict OpenSpec validation for this change and the linked acceptance changes.

The config smoke runner verifies exact enabled/disabled sets, four formatters,
no active deprecated entries and warning-free normal config commands. Five clean
controls pass; five intentionally bad examples produce expected
errcheck/errorlint/govet/staticcheck/gosec diagnostics. A malformed Go fixture is
explicitly rejected as a successful negative probe. Reports are reset before
each probe to prevent stale-output false passes. Gosec's three accepted
exclusions are exercised separately while an active G401 case still fails.

Formatter fixtures exercise group-params/clothe-returns/balance-calls, compare
legacy/new bytes, repeat formatting for idempotence and verify all three gofmt
rewrite rules. Only the isolated legacy test oracle deliberately emits the old
extra-rules warning; normal configuration/project commands do not.

## Coverage

Weighted production statement coverage: **1077 / 1185 = 90.89%**.
CLI: **107 / 117 = 91.45%**. Native unit/integration/CLI counter merge collected
97 CLI counter files; each production block contributes to the denominator once.
No new threshold, package exclusion or branch-coverage claim is introduced.

| Production package | Covered | Statements | Coverage |
| --- | ---: | ---: | ---: |
| cmd/golangarch-lint | 107 | 117 | 91.45% |
| internal/config | 251 | 286 | 87.76% |
| internal/controller | 16 | 17 | 94.12% |
| internal/dto | 0 | 0 | n/a |
| internal/helpers | 83 | 90 | 92.22% |
| internal/services/astcheck | 331 | 373 | 88.74% |
| internal/services/declarations | 38 | 38 | 100.00% |
| internal/services/imports | 11 | 11 | 100.00% |
| internal/services/layout | 11 | 11 | 100.00% |
| internal/services/scope | 126 | 136 | 92.65% |
| internal/services/templater | 103 | 106 | 97.17% |

Artifacts: `golangarch-coverage.4V8u2E/coverage.txt`, `coverage.html`,
`functions.txt`, `packages-coverage.txt`, `total.txt` under the artifact root.
The previous 90.95% measurement remains historical: this refactor changes the
statement denominator, so its value is not reused as the current measurement.

## Hashes and unchanged contracts

- Approved `.golangci.yml`:
  `94992cb708d8131a0af2004ca30d4024cd14cedad8269b2f8cabc33dfbabb40a`.
- Unchanged `.golangarch.yml`:
  `7399a6f1d42d94486001f24ad230c6bf3ef763fa4b6123ac66e469a0918e4583`.
- Unchanged generated `GOLANGARCH.md`:
  `8dd10940c35a82daf51f4aaf15cb25b070376647d5441fdb7d686c74c7fe700a`.
- Unchanged `go.mod`:
  `778adc417683a646c0e9fb7c06da88fb632d0b8c6c79af35d7bf8b088fa3146c`.
- Unchanged `go.sum`:
  `f150148fb7e59262b47b707f88a3f0d423d6491ff36b0672f5a629be66e12cf6`.

The approved old linter hash and deprecated notices in the preceding cleanup
report remain historical facts. Linked gates are completed using this separately
authorized policy; this does not retroactively claim that the earlier
configuration was warning-free or that its rules changed during source cleanup.

No commit, push, release, spec sync or archive was performed. Prior uncommitted
work was preserved.
