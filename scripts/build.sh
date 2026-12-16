#!/usr/bin/env bash
set -euo pipefail
cd "$(dirname "$0")/../code"
go build -o bin/uno-server ./cmd/server
echo "built code/bin/uno-server"
