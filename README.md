# golangarch-lint

[![coverage](https://img.shields.io/endpoint?url=https%3A%2F%2Fraw.githubusercontent.com%2Fmerzzzl%2Fgolangarch-lint%2Fbadges%2Fcoverage.json)](https://github.com/merzzzl/golangarch-lint/actions/workflows/ci.yml)
[![golangci-lint](https://img.shields.io/github/actions/workflow/status/merzzzl/golangarch-lint/ci.yml?branch=main&label=golangci-lint)](https://github.com/merzzzl/golangarch-lint/actions/workflows/ci.yml)
[![golangarch-lint](https://img.shields.io/github/actions/workflow/status/merzzzl/golangarch-lint/ci.yml?branch=main&label=golangarch-lint)](https://github.com/merzzzl/golangarch-lint/actions/workflows/ci.yml)
[![release](https://img.shields.io/github/v/release/merzzzl/golangarch-lint)](https://github.com/merzzzl/golangarch-lint/releases/latest)
[![config draft-01](https://img.shields.io/badge/config-draft--01-blue)](docs/configuration.md)

Architecture checks for Go: permitted source layout, declarations, source imports
and optional typed dependencies between named package layers.
Configuration uses `version: "draft-01"`.

## Quick start

```sh
go build -o golangarch-lint ./cmd/golangarch-lint
./golangarch-lint --lint .
./golangarch-lint --docs .
```

Create `.golangarch.yml` in the project root:

```yaml
version: "draft-01"
rules:
  - for: ["."]
    imports: []
```

This starting policy permits standard-library imports. Add project and external
dependencies to `imports`; add a layout to constrain source paths and declarations.
Root selectors select packages; use `**` explicitly for subpackages. Without
`ast`, the linter parses selected source without compilation or dependency loading.
Add [AST layer policies](docs/ast.md) to check concrete interface implementations
and typed dependencies; this opt-in stage requires a working Go environment.

## Documentation

See the [documentation index](docs/README.md) for CLI usage, configuration,
path selection, layout/declarations, imports, AST layers and internal architecture.

The project checks itself with [.golangarch.yml](.golangarch.yml). [GOLANGARCH.md](GOLANGARCH.md) contains generated natural-language instructions for AI agents.
Use `--format --docs --lint` to format YAML, regenerate instructions and check
the project in that order. Reports are text only; use `--help` for all options.
