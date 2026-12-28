#!/usr/bin/env bash
# Runs the tests: one suite, or all of them (default).
#
#   scripts/test.sh [unit|smoke|uat|regression|full]
#
# TEST_REPORTS  a directory for the results, one JUnit file per suite. Read
#               them with scripts/test-report.py. Without it, results are only
#               printed.
# GOFLAGS       extra options for Go, for example -race
#
# A failing suite does not stop the ones after it, so that a report is complete.
# Code that "go vet" refuses is not tested at all.
set -euo pipefail
reports="${TEST_REPORTS:-}"
if [[ -n $reports ]]; then
  mkdir -p "$reports"
  reports="$(cd "$reports" && pwd)"
fi
cd "$(dirname "$0")/../code"
suite="${1:-full}"

# gotestsum runs "go test" and writes what it reports as a JUnit file.
GOTESTSUM=gotest.tools/gotestsum@v1.13.0

# go_test NAME PACKAGE...: runs the tests of the packages as the suite NAME.
go_test() {
  local name=$1
  shift
  if [[ -n $reports ]]; then
    rm -f "$reports/$name.xml" # an old result must not pass for a new one
    go run "$GOTESTSUM" --format pkgname --junitfile "$reports/$name.xml" -- -count=1 "$@"
  else
    go test -count=1 "$@"
  fi
}

client_test() {
  local options=()
  if [[ -n $reports ]]; then
    options=(-- --reporter=default --reporter=junit "--outputFile.junit=$reports/client.xml")
  fi
  cd web
  [[ -d node_modules ]] || npm ci --no-audit --no-fund
  npm test ${options[@]+"${options[@]}"}
}

failed=0
case "$suite" in
  unit)
    go_test unit ./cmd/... ./internal/... || failed=1
    if [[ -n $reports ]]; then rm -f "$reports/client.xml"; fi
    # The client's tests need Node; they are skipped without npm.
    if command -v npm >/dev/null; then
      (client_test) || failed=1
    else
      echo "npm not found: skipping the web client's tests"
    fi ;;
  smoke|uat|regression)
    if [[ -z "$(find "tests/$suite" -name '*_test.go')" ]]; then
      echo "no $suite tests yet"
      exit 0
    fi
    go_test "$suite" "./tests/$suite/..." || failed=1 ;;
  full)
    if [[ -n $reports ]]; then rm -f "$reports"/{unit,client,smoke,uat,regression}.xml; fi
    go vet ./...
    for s in unit smoke uat regression; do
      echo "== $s"
      TEST_REPORTS="$reports" "../scripts/test.sh" "$s" || failed=1
    done ;;
  *) echo "usage: $0 [unit|smoke|uat|regression|full]" >&2; exit 2 ;;
esac
exit "$failed"
