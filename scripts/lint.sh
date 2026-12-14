#!/usr/bin/env bash
set -euo pipefail

root=$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)
cd "$root"
mode=${1:-all}
[[ $# -le 1 ]] || { echo "Usage: $0 [all|golangci|arch]" >&2; exit 2; }
case "$mode" in
  arch) exec go run ./cmd/golangarch-lint --lint . ;;
  all|golangci) ;;
  *) echo "Unknown lint mode: $mode" >&2; exit 2 ;;
esac
version=${GOLANGCI_VERSION:-$(sed -n 's/^GOLANGCI_VERSION := //p' "$root/Makefile")}
[[ -n "$version" ]] || { echo "Missing golangci-lint version" >&2; exit 1; }
golangci=(go run "github.com/golangci/golangci-lint/v2/cmd/golangci-lint@$version")
config="$root/.golangci.yml"
work=${LINT_OUTPUT_DIR:-$(mktemp -d "${TMPDIR:-/tmp}/golangarch-lint.XXXXXX")}
mkdir -p "$work"
work=$(cd "$work" && pwd)
case "$work" in
  "$root"|"$root"/*) echo "Config smoke artifacts must be outside the source tree" >&2; exit 1 ;;
esac
cd "$root"

echo "Lint: golangci-lint $version; artifacts: $work"
"${golangci[@]}" config verify --config "$config"
"${golangci[@]}" linters --json --config "$config" >"$work/linters.json" 2>"$work/linters.stderr"
"${golangci[@]}" formatters --json --config "$config" >"$work/formatters.json" 2>"$work/formatters.stderr"
[[ ! -s "$work/linters.stderr" && ! -s "$work/formatters.stderr" ]] || {
  cat "$work/linters.stderr" "$work/formatters.stderr" >&2
  exit 1
}

# This stdlib-only verifier lives outside ./... and needs no installed JSON tools.
cat >"$work/verify.go" <<'GO'
package main

import (
	"encoding/json"
	"fmt"
	"os"
	"reflect"
	"slices"
	"strings"
)

type entry struct {
	Name string
	Deprecated bool
}
type inventory struct {
	Enabled []entry
	Disabled []entry
}
type issue struct {
	FromLinter string
	Text string
}

func read(path string) []byte {
	data, err := os.ReadFile(path)
	if err != nil { panic(err) }
	return data
}
func names(entries []entry) []string {
	result := make([]string, 0, len(entries))
	for _, entry := range entries { result = append(result, entry.Name) }
	slices.Sort(result)
	return result
}
func equalNames(got []string, want []string) {
	slices.Sort(want)
	if !reflect.DeepEqual(got, want) { panic(fmt.Sprintf("inventory differs:\ngot %v\nwant %v", got, want)) }
}
func main() {
	switch os.Args[1] {
	case "inventory":
		var linters, formatters inventory
		if err := json.Unmarshal(read(os.Args[2]), &linters); err != nil { panic(err) }
		if err := json.Unmarshal(read(os.Args[3]), &formatters); err != nil { panic(err) }
		if len(linters.Enabled) != 82 || len(linters.Disabled) != 33 { panic("unexpected catalog size") }
		for _, entry := range linters.Enabled { if entry.Deprecated { panic("active deprecated linter: " + entry.Name) } }
		equalNames(names(formatters.Enabled), []string{"gci", "gofmt", "gofumpt", "goimports"})
	case "report":
		var report struct { Issues []issue }
		if err := json.Unmarshal(read(os.Args[2]), &report); err != nil { panic(err) }
		expected := os.Args[4]
		if expected == "clean" {
			if len(report.Issues) != 0 { panic(fmt.Sprintf("expected clean fixture, got %v", report.Issues)) }
			return
		}
		found := false
		for _, issue := range report.Issues {
			if issue.FromLinter != os.Args[3] { panic("unexpected linter/loader failure: " + issue.FromLinter) }
			if strings.Contains(issue.Text, expected) { found = true }
		}
		if !found { panic("expected diagnostic absent: " + expected) }
	default:
		panic("unknown verifier mode")
	}
}
GO
go run "$work/verify.go" inventory "$work/linters.json" "$work/formatters.json" \
  >"$work/inventory-check.txt"

make_fixture() {
  local directory="$work/$1"
  mkdir -p "$directory"
  printf 'module example.com/fixture\n\ngo 1.25.0\n' >"$directory/go.mod"
  cat >"$directory/fixture.go"
}

probe() {
  local label=$1 linter=$2 expected=$3 status
  local directory="$work/$label"
  # A failed command must never reuse a report from an earlier successful probe.
  : >"$directory/findings.json"
  : >"$directory/findings.txt"
  if (
    cd "$directory"
    GOWORK=off "${golangci[@]}" run --timeout 2m --config "$config" --enable-only "$linter" \
      --output.json.path "$directory/findings.json" --output.text.path "$directory/findings.txt" ./...
  ) >"$directory/stdout" 2>"$directory/stderr"; then
    status=0
  else
    status=$?
  fi
  if [[ "$expected" == clean ]]; then
    [[ $status == 0 ]] || { cat "$directory/stdout" "$directory/stderr" >&2; return 1; }
  else
    [[ $status == 1 ]] || { cat "$directory/stdout" "$directory/stderr" >&2; return 1; }
  fi
  if grep -Eq 'level=(warning|error)|panic:' "$directory/stderr"; then
    cat "$directory/stderr" >&2
    return 1
  fi
  go run "$work/verify.go" report "$directory/findings.json" "$linter" "$expected" || return 1
  echo "PASS: $label ($linter / $expected)"
}

for linter in errcheck errorlint govet staticcheck gosec; do
  make_fixture "$linter-clean" <<'GO'
// Package fixture supplies a clean control for a single analyzer.
package fixture

// Clean returns a fixed control value.
func Clean() int { return 1 }
GO
  probe "$linter-clean" "$linter" clean
done

make_fixture errcheck-negative <<'GO'
// Package fixture exercises unchecked errors.
package fixture
import "os"
func Broken() { os.Chdir(".") }
GO
probe errcheck-negative errcheck "Error return value"

make_fixture errorlint-negative <<'GO'
// Package fixture exercises error wrapping.
package fixture
import ("errors"; "fmt")
func Broken() error { return fmt.Errorf("%v", errors.New("fixture")) }
GO
probe errorlint-negative errorlint "non-wrapping"

make_fixture govet-negative <<'GO'
// Package fixture exercises printf checking.
package fixture
import "fmt"
func Broken() { fmt.Printf("%d", "text") }
GO
probe govet-negative govet "printf:"

make_fixture loader-negative <<'GO'
package fixture
func Broken(
GO
if probe loader-negative govet "printf:" >"$work/loader-rejection.log" 2>&1; then
  echo "Loader failure was incorrectly accepted as a diagnostic" >&2
  exit 1
fi
echo "PASS: loader failure rejected as a negative-probe result"

make_fixture staticcheck-negative <<'GO'
// Package fixture exercises regular expression checking.
package fixture
import "regexp"
func Broken() { regexp.MustCompile("[") }
GO
probe staticcheck-negative staticcheck "SA1000"

make_fixture gosec-negative <<'GO'
// Package fixture exercises an active weak-cryptography security rule.
package fixture
import "crypto/md5"
func Broken(data []byte) [16]byte { return md5.Sum(data) }
GO
probe gosec-negative gosec "G401:"

make_fixture gosec-exclusions <<'GO'
// Package fixture pins the three explicitly accepted security exclusions.
package fixture
import ("context"; "os"; "os/exec")
func Accepted(ctx context.Context, path string, args []string) {
	_, _ = os.ReadFile(path)
	_ = os.WriteFile("fixture", []byte("synthetic"), 0640)
	_ = exec.CommandContext(ctx, "echo", args...)
}
GO
probe gosec-exclusions gosec clean

# Check the current formatter contract, not a deprecated comparison profile.
make_fixture formatter <<'GO'
package fixture

func combine(a string, b string) (result string) {
	result = a + b
	return
}

func call() string {
	return combine(
		"a", "b")
}
GO
cp "$work/formatter/fixture.go" "$work/formatter-input.golden"
(
  cd "$work/formatter"
  GOWORK=off "${golangci[@]}" fmt --config "$config" fixture.go
) >"$work/formatter/stdout" 2>"$work/formatter/stderr"
[[ ! -s "$work/formatter/stderr" ]] || { cat "$work/formatter/stderr" >&2; exit 1; }
if cmp -s "$work/formatter-input.golden" "$work/formatter/fixture.go"; then
  echo "Formatter probe did not rewrite its input" >&2
  exit 1
fi
grep -Fq 'func combine(a, b string)' "$work/formatter/fixture.go"
grep -Fq 'return result' "$work/formatter/fixture.go"
grep -Eq '^[[:space:]]+\)$' "$work/formatter/fixture.go"
cp "$work/formatter/fixture.go" "$work/formatter-output.golden"
(
  cd "$work/formatter"
  GOWORK=off "${golangci[@]}" fmt --config "$config" fixture.go
) >"$work/formatter/repeat.stdout" 2>"$work/formatter/repeat.stderr"
[[ ! -s "$work/formatter/repeat.stderr" ]]
cmp "$work/formatter-output.golden" "$work/formatter/fixture.go"
echo "PASS: three gofumpt rules and idempotence"

make_fixture formatter-rewrites <<'GO'
package fixture

func rewrite(x interface{}, a []int, b int) []int { _ = x; return a[b:len(a)] }
func low(a []int, b int) []int { return a[0:b] }
GO
(
  cd "$work/formatter-rewrites"
  GOWORK=off "${golangci[@]}" fmt --config "$config" fixture.go
) >"$work/formatter-rewrites/stdout" 2>"$work/formatter-rewrites/stderr"
[[ ! -s "$work/formatter-rewrites/stderr" ]]
grep -Fq 'x any' "$work/formatter-rewrites/fixture.go"
grep -Fq 'return a[b:]' "$work/formatter-rewrites/fixture.go"
grep -Fq 'return a[:b]' "$work/formatter-rewrites/fixture.go"
echo "PASS: gofmt rewrite rules"
echo "PASS: schema, active inventory, analyzer and formatter probes"
go vet ./...
"${golangci[@]}" run --config "$config" ./...
if [[ "$mode" == all ]]; then
  go run ./cmd/golangarch-lint --lint .
fi
