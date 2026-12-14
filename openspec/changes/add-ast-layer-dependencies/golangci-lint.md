# golangci-lint follow-up

The absence of a standalone binary was not a sufficient environment blocker.
The project check was executed with the available Go 1.26.0 toolchain:

```sh
go run github.com/golangci/golangci-lint/v2/cmd/golangci-lint@v2.16.0 run ./...
```

Version v2.16.0 was resolved from the Go module proxy and pinned in this command.
It requires Go 1.26.0 and accepts the current `.golangci.yml`. The repository does
not otherwise pin a golangci-lint version; its `default: all` set can change
between tool versions. In particular, this version enables `exhaustruct_v5`
despite the older `exhaustruct` name in the disable list.

Result: **exit 1, 862 findings**, not a configuration/loading failure or a pass.
Full output: `/tmp/opencode/golangci-lint-v2.16.0.txt`.

- wsl_v5: 504
- nlreturn: 68
- paralleltest: 63
- exhaustruct_v5: 58
- revive: 43
- wrapcheck: 23
- err113: 19
- testpackage: 18
- mnd: 16
- tparallel: 8
- noctx: 7
- gofumpt: 6
- intrange: 6
- modernize: 4
- errcheck: 3
- perfsprint: 3
- gosec: 2
- gosmopolitan: 2
- musttag: 2
- prealloc: 2
- staticcheck: 2
- decorder, gocritic, godoclint: 1 each

These are findings on the combined uncommitted state, not a measured diff against
an earlier clean baseline. The current run does not attribute all findings to a
particular change.

Task 8.4 is complete because the requested check was actually executed and its
failure recorded. Task 10.2 of simplify-config-draft-01 remains open: the overall
quality gate has not passed. The existing TestSelfMutations/path failure is also
still recorded in the later formatter change's acceptance.

No source/config autofixes, disabled checks, commits, sync or archive were
performed as part of this verification follow-up.
