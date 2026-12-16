#!/usr/bin/env bash
# Runs the server locally. Needs DATABASE_URL, a PostgreSQL connection string.
set -euo pipefail
cd "$(dirname "$0")/../code"
if [[ -z "${DATABASE_URL:-}" ]]; then
  echo "set DATABASE_URL, for example postgres://user:pass@localhost:5432/uno?sslmode=disable" >&2
  exit 2
fi
exec go run ./cmd/server
