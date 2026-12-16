#!/usr/bin/env bash
set -euo pipefail
cd "$(dirname "$0")/../code"
exec go run ./cmd/server
