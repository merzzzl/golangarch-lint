# Acceptance

## Implemented

- Shared raw config discovery/read, preserving `.golangarch.yml` priority and
  working-directory-relative explicit paths. Module-aware Load remains separate.
- YAML-node formatter, with two-space indentation, single-quoted string values,
  flow value lists, block nonempty imports and structural sequences.
  No configuration keys are added or removed: missing/null/[] remain distinct.
  Empty merge overrides, anchors, aliases, comments, order and literal
  placeholders survive formatting; semantic Config is compared before writing.
- Idempotent managed AI guidance, including a shell-quoted regeneration command
  for the same config. Atomic replacement preserves permissions, refuses symlink
  files and cleans only its own temporary file. Invalid inputs and concurrent
  edits are not overwritten. CRLF guidance normalizes without duplication.
- Double-dash action flags and text-only reports. All seven nonempty action
  combinations, all six three-action permutations, repeats, disabled boolean
  actions, argument errors and fail-fast behavior have regression coverage.
  Completed format writes survive a later docs failure.
- Generated DO NOT EDIT Markdown, with an embedded self-contained reference,
  natural package/file/directory/layer headings and separately supplied command
  metadata. Dollar escaping is contextual and idempotent; inline/fenced code
  keeps copyable placeholders. YAML examples in docs and the reference parse.
- README, Makefile, usage/configuration/architecture docs and GOLANGARCH.md use
  the new interface. Docs normalizes its output mode to 0600 without changing YAML.
  Old JSON CLI tests/goldens and report serialization tags were removed.
  astcheck still decodes `go list` JSON internally; this is not a CLI report.

## Verification

Available toolchain: Go 1.26; module target remains Go 1.25.

- `go test -count=1 ./...`: **one pre-existing failure**,
  `TestSelfMutations/path`. Log: `/tmp/opencode/format-actions-tests.txt`.
- `go test -race -count=1 ./...`: the same pre-existing failure, no race reports.
  Log: `/tmp/opencode/format-actions-race.txt`.
- Both regular and race suites **pass** with only that known subtest excluded:
  `go test [-race] -count=1 -skip '^TestSelfMutations/path$' ./...`.
- `go vet ./...`, CLI build, `gofmt -l cmd internal` and `git diff --check`: pass.
- Built-binary smoke on a temporary project: reverse-order combined actions run
  format → docs → lint; the before/after lint report is identical (two intended
  errors). Empty merge override, aliases, comments, placeholders and mode 0640
  survive. Repeated formatting/generation is byte-identical.
- Help without config succeeds; single-dash/unknown/JSON flags fail with help.
  Format still succeeds without go.mod, whereas docs requires it.
- Custom docs command with spaces, apostrophe, dollar and backtick executes
  verbatim from the project root and regenerates identical Markdown.
- Output failures through `/dev/full` return 2; source syntax/type failures and
  warning-only success retain coverage.
- `openspec validate format-config-and-action-flags --strict`: pass.
  The imports change also validates; its expected archive-order notice remains
  until earlier delta specs are synced.

## Existing blockers, preserved scope

`TestSelfMutations/path` expects extra.go to be forbidden, while the user's
current common fallback layout permits that file. The assertion and user rules
are intentionally unchanged; no skip was committed.

The project's own `--lint .` still reports architectural violations (55 errors,
0 warnings in this snapshot), mostly existing file/declaration policy mismatches.
Log: `/tmp/opencode/format-actions-self-lint.txt`. Refactoring those sources or
weakening their policies is outside this change.

At this acceptance run the standalone `golangci-lint` binary was not installed.
A subsequent [go run follow-up](../add-ast-layer-dependencies/golangci-lint.md)
did execute the check: v2.16.0 reported 862 findings with exit 1. The AST change's
execution task 8.4 is now complete, but the older overall quality gate 10.2
remains open. No successful golangci check is claimed.

The project YAML was not formatted or rewritten by this change. Its verification
SHA-256 is `ac6096b01a157940045352a36dc9720ce25dc3bd3da7b8080b87b396c6c7514a`.
No commit, push, release, spec sync or archive was performed. Sync order, only
after a separate request: simplify-config-draft-01 → add-ast-layer-dependencies →
imports-explicit-permission-list → format-config-and-action-flags.
