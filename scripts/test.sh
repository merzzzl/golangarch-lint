#!/usr/bin/env bash
# Collect unit/integration and instrumented CLI subprocess coverage without filtering packages.
set -euo pipefail

cd -- "$(dirname -- "${BASH_SOURCE[0]}")/.."
root="$(pwd -P)"
output="${TEST_OUTPUT_DIR:-$(mktemp -d "${TMPDIR:-/tmp}/golangarch-test.XXXXXX")}"
mkdir -p -- "$output"
output="$(cd -- "$output" && pwd -P)"
case "$output" in
  "$root"|"$root"/*) echo "Test artifacts must be outside the source tree" >&2; exit 1 ;;
esac
mkdir -- "$output/unit" "$output/cli" "$output/merged"

go version > "$output/toolchain.txt"
go list -f '{{.ImportPath}}' ./... > "$output/packages.txt"
# Package percentages below are intermediate: final numbers also include CLI children.
GOLANGARCH_COVERAGE_DIR="$output/cli" \
  go test -count=1 -coverpkg=./... -covermode=atomic ./... \
  -args "-test.gocoverdir=$output/unit" | tee "$output/tests.txt"

mapfile -t inputs < <(find "$output/unit" "$output/cli" -name 'covmeta.*' -printf '%h\n' | sort -u)
if ((${#inputs[@]} == 0)); then
  echo "No coverage metadata was written" >&2
  exit 1
fi
for source in unit cli; do
  if ! find "$output/$source" -name 'covmeta.*' -print -quit | grep -q . ||
     ! find "$output/$source" -name 'covcounters.*' -print -quit | grep -q .; then
    echo "$source coverage metadata/counters are missing" >&2
    exit 1
  fi
done

input_list="$(IFS=,; echo "${inputs[*]}")"
go tool covdata merge -i="$input_list" -o="$output/merged"
go tool covdata textfmt -i="$output/merged" -o="$output/coverage.txt"
go tool covdata percent -i="$output/merged" > "$output/packages-native.txt"
go tool cover -func="$output/coverage.txt" | tee "$output/functions.txt"
go tool cover -html="$output/coverage.txt" -o="$output/coverage.html"

# A merged production block must contribute to the denominator only once.
awk '
  NR == 1 { next }
  seen[$1]++ { print "Duplicate coverage block: " $1 > "/dev/stderr"; invalid = 1 }
  { total += $2; if ($3 > 0) covered += $2 }
  END {
    if (invalid || total == 0) exit 1
    printf "Weighted total: %d / %d statements (%.2f%%)\n", covered, total, 100 * covered / total
  }
' "$output/coverage.txt" | tee "$output/total.txt"

awk '
  FNR == NR {
    if (FNR == 1) next
    package = $1
    sub(/\/[^/]*$/, "", package)
    total[package] += $2
    if ($3 > 0) covered[package] += $2
    next
  }
  {
    package = $1
    if (total[package] == 0) printf "%s\t0\t0\tn/a\n", package
    else printf "%s\t%d\t%d\t%.2f%%\n", package, covered[package], total[package], 100 * covered[package] / total[package]
  }
' "$output/coverage.txt" "$output/packages.txt" | tee "$output/packages-coverage.txt"

if ! awk '$1 ~ /\/cmd\/golangarch-lint\/main.go:/ && $3 > 0 { found = 1 } END { exit !found }' "$output/coverage.txt"; then
  echo "CLI main has no covered blocks" >&2
  exit 1
fi
printf 'Coverage artifacts: %s\n' "$output"

# Race results are not merged with statement coverage; both must pass.
go test -count=1 -race ./... | tee "$output/race.txt"

read -r covered total percent < <(awk '
  NR > 1 { total += $2; if ($3 > 0) covered += $2 }
  END { printf "%d %d %.6f\n", covered, total, 100 * covered / total }
' "$output/coverage.txt")
toolchain="$(go env GOVERSION)"
source_sha="$(git rev-parse --verify HEAD)"
dirty=false
if [[ -n "$(git status --porcelain)" ]]; then dirty=true; fi
printf '{"covered":%s,"total":%s,"percent":%s,"toolchain":"%s","sourceSha":"%s","dirty":%s}\n' \
  "$covered" "$total" "$percent" "$toolchain" "$source_sha" "$dirty" > "$output/summary.json"
printf '{"schemaVersion":1,"label":"coverage","message":"%.2f%%","color":"brightgreen","sourceSha":"%s"}\n' \
  "$percent" "$source_sha" > "$output/coverage.json"
