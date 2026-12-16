#!/usr/bin/env bash
set -euo pipefail
cd "$(dirname "$0")/../code"
suite="${1:-full}"
case "$suite" in
  unit) go test -count=1 ./cmd/... ./internal/... ;;
  smoke|uat|regression)
    if ! find "tests/$suite" -name '*_test.go' | grep -q .; then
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
