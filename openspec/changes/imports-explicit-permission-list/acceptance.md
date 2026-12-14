# Acceptance

Implemented list-only imports: Filter/Allow/Deny removed, all source projections
use Patterns. Missing/blank/null/[] permit stdlib only. Mappings and malformed
members are rejected with imports provenance. Root substitution and independent
AST policies are preserved. User self-config was not rewritten.

Verification (available Go 1.26 toolchain; module remains Go 1.25):
- Config, imports/controller regression, CLI, scope, AST and templater tests pass.
- Built-binary smoke: missing/blank/null/[] each allow fmt and reject the one
  unlisted external import with exit 1 and one import-denied.
- `go test -count=1 ./...`: one pre-existing failure,
  TestSelfMutations/path. Log: /tmp/opencode/imports-tests.txt.
- `go test -race -count=1 ./...`: same pre-existing assertion failure; no race
  reports. Log: /tmp/opencode/imports-race.txt.
- `go vet ./...`, CLI build and `git diff --check`: pass.
- Generated GOLANGARCH.md and its golden agree.
- Strict OpenSpec validation passes. The Root module placeholders archive notice
  is expected until the earlier changes are synced.

Baseline before this change also failed TestSelfMutations/import and the
generated-doc golden. Both are resolved. TestSelfMutations/path still expects
extra.go to be forbidden even though the user's new common layout permits it.
This change intentionally does not modify that unrelated layout/test policy.

No commit, push, archive, or spec sync. Later CLI/formatter work supersedes the
old invocation syntax in this intermediate verification. Sync order:
simplify-config-draft-01 → add-ast-layer-dependencies →
imports-explicit-permission-list → format-config-and-action-flags.
