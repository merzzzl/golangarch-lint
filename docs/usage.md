# Usage

[Documentation index](README.md)

Build from this checkout:

```sh
go build -o golangarch-lint ./cmd/golangarch-lint
./golangarch-lint --lint .
./golangarch-lint --docs .
./golangarch-lint --format --docs --lint .
./golangarch-lint --help
```

Actions are `--format`, `--docs` and `--lint`. Select any combination; each runs
once, always in order format → docs → lint, regardless of flag order.
Use only double-dash flags before the optional root (default `.`).
No action or valid `--help` prints help to stdout and exits 0 without loading
configuration. Invalid arguments print an error and help to stderr, exiting 2.
Old subcommands, single-dash flags, `--json`, report-format and `--output` options
are not supported.

Configuration discovery tries `.golangarch.yml`, then `.golangarch.yaml`.
An explicit `--config path` or `--config=path` is working-directory-relative, not
root-relative. Quote paths containing spaces:

```sh
./golangarch-lint --docs --lint --config 'config/architecture rules.yml' .
```

Only `version: 'draft-01'` is accepted. Docs and lint require root go.mod;
format requires neither go.mod nor source/type loading.
Operational errors stop subsequent actions. Already completed writes are not
rolled back. Format alone never writes Markdown; docs alone never changes YAML.

Without `ast`, lint reads selected source AST without compiling or fetching dependencies.
Source syntax errors fail; type errors do not. Test and hidden files are skipped,
but platform/build-tag variants are checked regardless of the current build.

Root `for` selects packages, never files; exact paths do not include subpackages.
An optional nonempty `ast` block enables typed layer checks for the active build,
using the Go toolchain and dependencies. `rules: []` does not disable AST checks.
Loader/type failures return exit code 2. See [AST layers and hints](ast.md).

Exit codes: 0 means no errors (warnings allowed), 1 means policy violations,
2 means invalid arguments/configuration, filesystem/parser or output failure.
Reports are text only, with each finding's location, severity, check and message,
followed by error/warning counters. Internally each finding also retains the
exact applied configuration node. Results are sorted by path/pos/check/message.
`rule-overlap` is a warning; all matching ordinary policies are still enforced.

`--docs` creates/replaces GOLANGARCH.md (mode 0600) with natural-language instructions, not a
compliance report. It requires valid config/go.mod but never parses source.
The generated DO NOT EDIT document includes a self-contained validation reference,
natural package/file/layer headings and the regeneration command for the same
configuration, shell-quoted relative to the project root.
Regenerate after changing configuration. Do not edit the document manually.

`--format` uses the [canonical YAML style](configuration.md#canonical-formatting),
preserving all keys, missing/null/empty values, anchors/aliases, comments and
permissions. It does not add agent guidance; only a fully recognized managed
header from earlier output is removed. Symlink configuration files are rejected.

## Repository quality and coverage

There are four Make commands: `build`, `install`, `test`, `lint`.
`make test` collects normal/unit/integration/CLI coverage and runs race tests.
`make lint` builds the CLI, validates `.golangci.yml`, runs analyzer/formatter
probes, vet and pinned golangci-lint v2.16.0, then checks the real ARCH policy
including AST. It does not fix sources, format YAML or regenerate Markdown.
No globally installed golangci-lint is needed: the script uses `go run`.
The linter itself requires Go 1.26; the application targets Go 1.25.

The standalone scripts match their CI step names:
`scripts/golangci-lint.sh` runs vet, golangci and its probes;
`scripts/golangarch-lint.sh` checks the repository architecture;
`scripts/tests-coverage.sh` collects coverage and runs race tests.
There are no script modes: `make lint` invokes both lint scripts in order,
and `make test` invokes the coverage script.

The policy has 82 active linters, 33 disabled and four formatters.
`.golangci.yml` and the Makefile version pin are the sources of truth, not
parallel manifests. Isolated clean/negative probes must produce their expected
diagnostics; loader/config errors never count as a pass. Formatter probes
check the current rewrites and idempotence outside the source tree.
Use `LINT_OUTPUT_DIR=/outside/source/artifacts make lint` to keep probe outputs.
ARCH warnings remain visible; only errors fail its gate.

The agreed policy uses `default: all`; review the inventory diff whenever
`GOLANGCI_VERSION` changes rather than automatically accepting a different catalog.
Revive enables all rules except line-length-limit, add-constant,
cognitive-complexity, cyclomatic, function-length and max-public-structs.
Gocritic, staticcheck and govet enable their available internal checks.
Gosec uses low/low with explicit G204/G304/G306 exclusions: the CLI intentionally
reads user-selected paths and launches Go/CLI processes, and permission fixtures
must exercise 0640/0644. These exclusions are a policy choice, not a claim that
arbitrary file/process operations are always safe. Other security rules remain
active. Additional exceptions require review; tests/packages are not excluded
wholesale.

Enabled does not mean every linter has applicable code: testify/slog/HTTP checks
may be idle in this project, and importas needs alias rules to enforce an alias
policy. A zero-finding run alone is not proof of complete coverage.

`make test` runs all production packages with atomic statement counters and
also instruments the CLI binaries used by subprocess tests. Each child has its
own GOCOVERDIR. Native `go tool covdata` merges the unit/integration and child
data before `go tool cover` calculates the final percentages, without counting
the same production block twice. Intermediate `go test` package percentages do
not yet include those CLI counters.

The script prints the final weighted total and package/function coverage and
the directory containing its text profile, HTML, JSON summary and logs.
Artifacts go to a fresh temporary directory outside the source tree; use
`TEST_OUTPUT_DIR=/outside/source/fresh-directory make test` to select it.
The directory must not contain counters from another run. No coverage threshold or package
exclusions are applied. Packages with no executable statements have no meaningful
coverage percentage. Statement coverage is not branch coverage.

### CI and badge provenance

One [CI workflow](../.github/workflows/ci.yml) runs all checks in a single
read-only `quality` job on one runner: `tests-coverage` on Go 1.25, then
`tests-coverage`, `golangci-lint` and `golangarch-lint` on Go 1.26. Each named
step invokes its matching script, also used by Make. Independent checks still
run after a preceding check fails, unless the run is cancelled or the required
Go setup fails. A failed check still fails the job; reports are uploaded even
on check failure.
Pull requests upload coverage reports as artifacts but never publish badges.
Only a trusted push to main with a successful complete `quality` job publishes
measured Go 1.26 coverage JSON, with its source SHA, to the `badges` branch in an
isolated `contents: write` job. This separate runner only publishes the badge;
it does not repeat the checks.
No external coverage token is needed. Workflows ignore pushes to the badge branch.

README has five badges: measured coverage, two CI badges labelled golangci-lint
and golangarch-lint, latest published GitHub Release, and config draft-01.
Both linter-labelled badges show the aggregate CI workflow result, not independent
step results. Follow their shared workflow link for each check's outcome and
coverage artifacts. The release badge is independent of the schema
and is not a claim that the current working tree has been released.
After the first push, verify the CI run, artifact reports and badge
publication. Repository/branch settings must permit the isolated badge job to
write `badges`. Until that successful run, the coverage endpoint can be unavailable
and CI statuses unknown; local tests do not establish remote success.
