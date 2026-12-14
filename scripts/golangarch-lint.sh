#!/usr/bin/env bash
set -euo pipefail

[[ $# == 0 ]] || { echo "Usage: $0" >&2; exit 2; }
cd -- "$(dirname -- "${BASH_SOURCE[0]}")/.."
exec go run ./cmd/golangarch-lint --lint .
