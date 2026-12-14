# Acceptance

## Status

Implementation and functional verification are complete. The user explicitly
approved stopping the expensive old baseline and revising acceptance to partial
old evidence plus complete optimized measurements. This is not a claim that the
original complete baseline series finished.
No commit, push, tag, archive or spec sync has been performed.
All nine tracked tasks are complete under the explicitly revised D3 criteria.
The cancelled baseline process and its old CLI children are no longer running.
Strict change validation, all ten unchanged main specs and git diff --check pass.
Remote CI for this uncommitted revision has not been run or claimed successful.

## Scope and implementation

- One per-analysis scan indexes original SSA stores by exact address and by
  field index with `typeutil.Map`'s `types.Identical` key semantics.
- Return tuples are indexed per function; graph-only targets have return bodies
  indexed too, matching the original result traversal without extending its
  store scope. Callsite targets are indexed from the existing VTA graph.
- Unknown inputs form a lazy graph keyed by SSA value and tuple-result index.
  An iterative reverse worklist propagates open inputs through cycles to a
  fixed point. Completed results are reused only inside the current analysis.
- No AST/VTA pruning, timeout/depth shortcuts, new CLI flags, dependencies or
  policy permissions. Known forbidden targets remain independent of unknowns.
- `docs/architecture.md` describes index lifetime and graph semantics.

## Regression controls

- Address, field, alias/generic and receiver-type separation; multiple tuple
  results; mutual recursion/Phi/open cycles and query-order independence.
- A test counts and removes the program instructions after preparation, then
  checks 100 repeated reads (including factory results); queries cannot obtain
  their answers by rescanning the original program.
- Memoization checks that repeated unknown-cycle queries do not expand more nodes.
- Graph-only result target and explicit invoke-argument fixtures, including an
  external bodyless result, preserve the original behavior.
- A malformed incoming callgraph edge must retain the original failure behavior,
  not silently become an unresolved warning; the final suite covers that path.
- `flow_reference_test.go` keeps the original algorithm as a small-fixture
  differential oracle; it is not linked into the CLI.
- Full AST/hints and controller/self-mutation suites pass:
  `/tmp/opencode/ast-optimization/typed-final.txt`.

## Performance checkpoints (not final medians)

Reference: AMD Ryzen 7 7840HS, linux/amd64, 16 affinity CPUs, cgroup CPU limit
8 cores and memory limit 6 GiB. Resource/hash metadata:
`/tmp/opencode/ast-optimization/reference.json`.

The original source snapshot is
`/tmp/opencode/ast-optimization/before-source`; it was taken before edits so
background old-algorithm runs cannot inspect new production code.

Preliminary already-built new CLI self-lint: 1.78s wall, 3.71s user, 0.63s
system, 583692 KiB peak RSS (`self-smoke.time`).

On the unchanged original source snapshot, the new analyzer produced an exact
byte-for-byte match of the original report: 0 errors / 34 visible warnings
(`unchanged-source-new.report`). The current refactored analyzer has different
internal callsites, so its own warning count is checked separately.

The repeated-read benchmark grows original SSA function count 64 → 512 → 4096.
Before: median approximately 2.1us → 19us → 1.2ms per query.
After: approximately 20ns per cached query, no per-query allocations.
Reports: `benchmark-before.txt`, `benchmark-after-final.txt`, with three samples.
These numbers exclude preparation deliberately; end-to-end/RSS measurements
include index construction and remain required for final acceptance.

An external Go overlay, never production profiling flags, captures LOAD,
SSA, VTA and FLOW phases plus CPU samples. Intermediate profiled run:
LOAD 2.56s, SSA 0.80s, VTA 0.98s, FLOW 0.21s while other verification jobs ran.
`after-profile-final.log` / `after-profile-final/phases.txt`.
Remaining dominant CPU costs are type/SSA/VTA loading and GC, not repeated stores.

## Completed optimized measurements

The first completed `after` measurement command was:

```sh
python3 /tmp/opencode/ast-optimization/measure.py after /tmp/opencode/ast-optimization/after-source
```

Each already-built binary analyzed its frozen source snapshot with its matching
Go executable on PATH and `GOTOOLCHAIN=local`. Cold means a fresh, separate empty
GOCACHE for the analysis (not clearing downloaded modules or rebuilding the CLI).
The following three runs reused that cache. All caps/hardware match reference.json;
other verification/baseline work ran concurrently, so these are local reference
measurements, not a controlled dedicated-runner SLA.

```text
Go        cold wall   warm wall samples       warm median   warm peak RSS range
1.25.0    1.83s       1.54 / 1.51 / 1.49s      1.51s         570256–580756 KiB
1.26.0    1.99s       1.60 / 1.62 / 1.58s      1.60s         601924–617580 KiB
```

`after/timings.json` contains all eight independent wall/user/system/RSS records.
Full CPU profiles for both versions are `after/cpu-1.25.0.pprof` and
`after/cpu-1.26.0.pprof`. Per-version `.report` files contain the final warm report;
the measurement tool reused that version's report filename between runs.
The CLI completed all eight runs successfully, with the full self-policy enabled.

After review retained the original malformed-edge failure semantics, all eight
measurements were repeated on the final frozen production sources:

```sh
python3 /tmp/opencode/ast-optimization/measure.py after-final /tmp/opencode/ast-optimization/after-final-source
```

```text
Go        cold wall   warm wall samples       warm median   warm peak RSS range
1.25.0    4.56s       5.12 / 2.32 / 1.93s      2.32s         581028–596152 KiB
1.26.0    1.98s       1.81 / 1.79 / 1.72s      1.79s         584260–605880 KiB
```

These are the final results (`after-final/timings.json`, profiles
`after-final/cpu-{1.25.0,1.26.0}.pprof`). The Go 1.25 run overlapped normal/race/lint
verification; raw CPU times and the resource-contention caveat are retained,
not removed to obtain a faster headline. Both medians meet the ≤10s local target.
Final split-phase overlay output is `verified-profile/phases.txt`; the previous
phase samples and warm medians above remain explicitly intermediate checkpoints.

## User-approved partial original baseline

The old series was stopped on the user's explicit choice to avoid waiting for
more old-algorithm runs. The owned process tree received SIGTERM; shell completion
was confirmed with exit 143. Metadata is retained in `baseline-cancelled.json`.

Only these original Go 1.25 runs completed:

```text
run     wall      user      system   peak RSS
cold    206.23s   206.26s   1.15s    536472 KiB
warm1   3.51s     5.57s     0.53s    539552 KiB
```

The next warm run was cancelled. There is no three-warm original median, no
original Go 1.26 series and no full-length original CPU profile. The existing
30-second sample (`/tmp/opencode/arch-self-cpu.pprof`) shows the original hotspot;
it must not be presented as a completed run or as a complete profile.

The original completed full report is retained from the successful pre-change
lint (`/tmp/opencode/ci-script-split-lint.txt`) as `before-completed.report`.
Its 34 warnings match the optimized analyzer on unchanged original inputs.
No cancelled/incomplete output is used as a passing report.

The two completed old runs show high variability. Neither 206.23s nor the
cancelled 12m36s GitHub run is a defensible old warm median, so no complete
end-to-end acceleration factor is claimed.

## Revised performance acceptance

- Both final optimized warm medians meet ≤10s: Go 1.25 2.32s, Go 1.26 1.79s.
- Median cached-query benchmarks: 64 functions 2094ns → 27.51ns (~76×);
  512 functions 19084ns → 18.14ns (~1052×);
  4096 functions 1204932ns → 18.81ns (~64058×).
  Every fixture exceeds the revised ≥10× repeated-query target, with 0 B/op and
  0 allocs/op. This excludes preparation, deliberately and explicitly.
- Full optimized timings include preparation. Final separate phase sample:
  LOAD 0.770s, SSA 0.349s, VTA 0.549s, FLOW 0.146s
  (`verified-profile/phases.txt`); it is an instrumented local sample, not a CI SLA.
- Prepared-memory and memoization regressions confirm no per-read full-program
  scan. New final warm peak RSS is 581028–596152 KiB (Go 1.25) and
  584260–605880 KiB (Go 1.26). The old Go 1.25 RSS samples are lower, but the
  incomplete old series cannot establish a full cross-version memory comparison.
  The new algorithm trades per-analysis index storage for predictable traversal.
- Full original baseline requirements were changed only after the user chose
  cancellation and revised acceptance. No analyzer checks, tests or policies
  were relaxed, and no new runtime analysis cutoff was introduced.

## Final functional verification

- Pinned golangci-lint v2.16.0: 0 issues; all clean/negative analyzer and formatter
  probes pass; full ARCH: 0 errors / 33 visible warnings (`verified-lint.log`).
- Instrumented normal/CLI coverage and race: PASS on Go 1.25.0 and 1.26.0;
  final coverage 1179/1289 = 91.47% (`verified-test125/summary.json`,
  `verified-test126/summary.json`). Unique production blocks and CLI child counters
  were independently verified; both summaries correctly report `dirty: true`.
- Final binary on original inputs again matches all original diagnostics exactly
  (`unchanged-source-verified.report`). The self-report count is now 33 because
  `flow.go`'s own dynamic callsites changed (five old sites replaced by four);
  warnings are not hidden, and the other original files' warnings remain.
- actionlint v1.7.12: PASS for the already unified CI workflow.
- Final production source hashes match the frozen after snapshot. CLI sources,
  .golangarch.yml, .golangci.yml, go.mod/go.sum, main specs and completed
  streamline-change records remain unchanged by this optimization.
- Original baseline is cancelled, not pending or successful. The agreed reduced
  baseline criteria and all complete optimized measurements are documented above.

All relative artifact names above are under `/tmp/opencode/ast-optimization/`.
Temporary profiles and measurement tools are not tracked or published.
