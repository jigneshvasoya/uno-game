#!/usr/bin/env bash
set -euo pipefail
cd "$(dirname "$0")/../code"
suite="${1:-full}"
case "$suite" in
  unit)
    go test -count=1 ./cmd/... ./internal/...
    # The client's tests need Node; they are skipped without npm.
    if command -v npm >/dev/null; then
      (cd web && { [[ -d node_modules ]] || npm ci --no-audit --no-fund; } && npm test)
    else
      echo "npm not found: skipping the web client's tests"
    fi ;;
  smoke|uat|regression)
    if [[ -z "$(find "tests/$suite" -name '*_test.go')" ]]; then
      echo "no $suite tests yet"
      exit 0
    fi
    go test -count=1 "./tests/$suite/..." ;;
  full)
    go vet ./...
    for s in unit smoke uat regression; do
      echo "== $s"
      "../scripts/test.sh" "$s"
    done ;;
  *) echo "usage: $0 [unit|smoke|uat|regression|full]" >&2; exit 2 ;;
esac
