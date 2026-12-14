# Implementation acceptance

## Baseline before implementation

The working tree already contains uncommitted changes from earlier work.
Do not treat the repository-wide git diff as this change's own diff.

The current ARCH policy is authoritative. The user explicitly approved adapting
code to its prohibitions, not restoring previously permitted imports.
Only the agreed three-layer AST and mechanical naming/path changes are authorized
policy changes; additional permissions require separate approval.

Initial read-only self lint (Go 1.26): **13 errors, 0 warnings**.
Eleven errors are services importing config; two are config importing helpers.
These are pre-existing source-policy violations, not AST violations.

Baseline SHA-256:

```text
.golangarch.yml a4fe0550e32ac1ae44c7c2847d856c6346a1b01be92ef6ffdec294d0100f3b7a
.golangci.yml 94992cb708d8131a0af2004ca30d4024cd14cedad8269b2f8cabc33dfbabb40a
GOLANGARCH.md 8dd10940c35a82daf51f4aaf15cb25b070376647d5441fdb7d686c74c7fe700a
```

Historical change tree hashes (sorted relative filename + NUL + bytes + NUL
for every file, SHA-256 of concatenation); counts include metadata:

```text
add-ast-layer-dependencies 11 68468a4ae97ee00c0a3453ac8d33993b9da44c6f052aaca9874611bdeaf7811a
align-code-with-linters 5 645a426d8a7e42c59d9f77b1b596a4d3c9e6c38ce7a460c2d641f505ddb440fd
archive 1 1207f4981ef87ae3564dfe4dc13b89ffb0f13bb6dcaae60a243e4ccc5cc1e69a
format-config-and-action-flags 8 0883488d84dad0fc803c57cda65bb9b5e00a0567f7de4e7d53394f8623761dea
imports-explicit-permission-list 8 c470e814840e3ad8c55f8a5fed295c357f9d42f3fcf53accaf24cb1cf3a4f14c
modernize-golangci-config 6 3dbbb6cc97a4bd1639aa9aacb09cf7ac3e98a7bbff8946ce9a3503c78038d5f5
simplify-config-draft-01 15 0f73acc09e7878cbae0132559d070f67323ae572b9abcaaf8fbf545faf397623
```

## Baseline prerequisites and resolution

- Historical simplify-config-draft-01 lacks `retire_capabilities: true`.
  The sync skill cannot retire configuration-migration/signatures without that
  marker. The user separately approved retiring those two capabilities through
  removal deltas and a marker in this active change only. See baseline sync below.
- The formatter-service proposal was replaced after explicit user approval by
  pure Config.Format returning bytes; the only additional source permission is
  Config.Format. This prerequisite is resolved without new service imports.

No commit, push, release or archive has been performed. Only the two explicitly
approved retirement deltas of this change have been synced; its three runtime/
quality deltas remain pending a separate sync request.

## Verified implementation checkpoint

- Renamed dto to models, Scope to SourceSet, services/scope to selection.
- Services consume data-only models; the controller explicitly projects config,
  deep-copying lists and preserving absent/empty nested layout distinctions.
- Removed config → helpers and services → config imports, rather than permitting
  them. No source-policy permissions have been added.
- Reduced helpers to generic glob operations; moved domain functions to owners.
- Removed managed YAML banner generation and only recognize the full own header
  for removal. Added user-comment and incomplete/foreign-header regressions.
- Moved CLI exact output expectations into TestReports and removed testdata.
- Added the three agreed AST layers with typed negative mutation tests, including
  a resolved interface call through an unassigned model package.
- Updated docs naming and layout/declaration reference; regenerated GOLANGARCH.

Checks on Go 1.26:

```text
go test ./...                       PASS /tmp/opencode/streamline-tests.txt
go test -race ./...                 PASS /tmp/opencode/streamline-race.txt
golangci-lint v2.16.0 run ./...      0 issues /tmp/opencode/streamline-golangci.txt
self --lint                        0 errors / 34 warnings
                                   /tmp/opencode/streamline-self-ast.txt
existing coverage collector         1107/1212 statements = 91.34%
                                   /tmp/opencode/golangarch-coverage.tF68DF
git diff --check                   PASS
```

The existing collector was exercised before replacing scripts; Make/CI/script
tasks are not complete. All historical tree hashes and the golangci config hash
still match the baseline above. Source YAML changes are limited to dto → models,
the already requested banner removal, and the agreed AST block.

## Final runnable implementation

The user approved exactly Config.Format as a method returning formatted bytes.
Config.Load now only loads/decodes (typed Raw mode is module-free); explicit Validate
in main checks the loaded model before actions. Config.Format
is pure and returns []byte/error. Controller.New needs no configuration and the
three independent actions own their orchestration/output. FormatOnly is removed.
Atomic IO tests moved to controller; config has a no-write raw-load/format test.

Only the following ARCH changes were made: dto → models paths, requested banner
removal, the agreed AST block, and the separately approved Config.Format method
permission. Import lists otherwise match the baseline exactly; golangci config
and historical change hashes remain unchanged.

Make has exactly build/install/test/lint; only test.sh/lint.sh remain in scripts.
Test merges normal/unit/integration/CLI coverage before race; lint modes are
read-only. Old manifests/scripts and small CLI golden files are removed without
losing their checks.

Final local verification:

```text
make build / make install           PASS (install GOBIN=/tmp/opencode/streamline-install)
make test, Go 1.26.0                PASS /tmp/opencode/streamline-test-guards.txt
make test, Go 1.25.0                PASS /tmp/opencode/streamline-go125.txt
make lint, Go 1.26.0                0 issues; ARCH 0 errors / 33 warnings
                                   /tmp/opencode/streamline-make-lint.txt
coverage, both toolchains          1114/1219 statements = 91.39%
                                   /tmp/opencode/streamline-test-guards
                                   /tmp/opencode/streamline-test-go125
actionlint v1.7.12                  PASS /tmp/opencode/streamline-actionlint.txt
bash -n                            PASS
script/publication negative checks PASS /tmp/opencode/streamline-script-checks.txt
                                   /tmp/opencode/streamline-script-checks.u3ur8_j0
read-only all/golangci/arch         PASS (input hashes unchanged)
README                             44 lines, exactly 5 badges
local docs links/YAML examples      PASS
repeated --docs                    byte-identical
```

Negative script checks cover failed unit/race commands, missing unit/CLI
metadata/counters, duplicate denominator blocks, and rejection of dirty,
wrong-SHA, wrong-percentage, fake-badge and zero-denominator publication data.
The clean publication case is a synthetic validation fixture, not a publication.
Actual local summary correctly records dirty=true for the uncommitted checkout.

Actions refs were verified through GitHub's read-only API and pinned to commits.
Tests/CI workflow syntax and equivalent local script modes pass. No GitHub run,
badge publication, branch write, commit/push/release or archive has occurred.
These remote operations remain deployment follow-up, not a claimed local pass.

## Baseline sync completed without rewriting history

The user explicitly approved the partial-sync resolution:

1. Added retire_capabilities only to this active change and synced only
   `/root/projects/golangarch-lint/openspec/changes/streamline-project-and-self-ast/specs/configuration-migration/spec.md`
   and `/root/projects/golangarch-lint/openspec/changes/streamline-project-and-self-ast/specs/signatures/spec.md`.
2. Retired `openspec/specs/configuration-migration/spec.md`, including its Purpose
   describing conversion, and `openspec/specs/signatures/spec.md`, including its
   Purpose describing receiver/input/output policies. Each consisted only of
   the canonical title/Purpose/Requirements; every requirement was removed by
   the selected deltas. Only empty directories were removed.
3. Merged the eight remaining simplify-config-draft-01 delta paths, then
   add-ast-layer-dependencies, imports-explicit-permission-list and
   format-config-and-action-flags in that order. All surviving modified scenario
   names were preserved. Current source pointers/Purpose text were refreshed.
   The surviving file-selector example was reconciled with package-only
   selectors, and schema identification was separated from project publication.
4. align-code-with-linters and modernize-golangci-config have skip_specs and no
   delta paths: no runtime requirements were invented for these tooling changes.

The reviewed cumulative merge is recorded in `/tmp/opencode/streamline-baseline`.
All ten main specs match that merge byte-for-byte; there are no delta-operation
headers in main specs. Strict validation passes for all ten specs and the active
change, without the previous missing-reference advisory.

The three remaining active deltas (config-formatting, instruction-generation,
repository-quality) were deliberately NOT synced. Consequently the main baseline
still includes the old YAML-header requirement; the active config-formatting
delta removes it. This is the explicitly agreed baseline-versus-active-change
boundary, not a return of the banner in runtime code.

Final audit: `/tmp/opencode/streamline-final-audit.txt` confirms historical hashes,
unchanged HEAD/golangci config, exact authorized ARCH changes, removed paths,
links, four targets/two scripts/five badges, main-spec merge and measured profile
provenance. Rejected unsupported inputs remain covered by negative tests/scenarios;
there is no compatibility runtime or migration guide.

The final instrumented/race repeats also pass on both actual toolchains:
`/tmp/opencode/streamline-test-complete.txt` (Go 1.26) and
`/tmp/opencode/streamline-go125-complete.txt` (Go 1.25), both 1114/1219 = 91.39%.
The obsolete background repeat `/tmp/opencode/streamline-lint-complete.txt` was
cancelled (SIGTERM, 143) after the user's Load/Validate correction invalidated its
inputs. It is not a successful acceptance run. The fresh run below passed.

## Follow-up correction: explicit Load then Validate

The user clarified that Validate must not accept/parse []byte. The updated API is
`(*Config).Validate() error`, checking only loaded state without IO. Load performs
strict YAML decoding and leaves semantic validation explicit. Main calls Load,
then Validate, then controller actions; combined format/docs/lint explicitly
reloads and validates the module-aware policy after formatting.

Controller.Format now receives the validated config and original document metadata,
without hidden Load. The formatter retains its independent semantic round-trip
safety checks. No YAML/ARCH/golangci permissions were changed for this correction.

New regressions cover Load succeeding before semantic rejection, Validate after
the source file is removed, validation of a mutated in-memory model, rejection
before any CLI action/output/write, and Format using loaded bytes rather than
reloading a concurrently edited document.

The normal suite passes (`/tmp/opencode/streamline-validation-tests.txt`).
Final verification for this correction is complete:

```text
make test, Go 1.26.0   PASS /tmp/opencode/streamline-validation-complete126.txt
make test, Go 1.25.0   PASS /tmp/opencode/streamline-validation-complete125.txt
make build/install    PASS (install GOBIN=/tmp/opencode/streamline-install)
make lint             0 issues; ARCH 0 errors / 34 warnings
                      /tmp/opencode/streamline-validation-lint-pass.txt
coverage, both        1116 / 1227 statements = 90.95%
audit                 PASS /tmp/opencode/streamline-validation-audit.txt
strict change/specs   PASS (all ten main specs)
git diff --check      PASS
```

The changed denominator reflects the explicit load/validation error branches.
Earlier coverage percentages are checkpoints, not substitutions for this result.
The audit verifies the no-argument model-only API, no controller config.Load,
counter provenance (including CLI), history/config hashes and byte-identical
guide regeneration. All 57 tracked tasks, including the user-requested correction,
are complete. No additional policy permission, commit/push/release/archive or
sync of the three remaining active deltas was performed.
