#!/usr/bin/env bash
# Builds code/bin/uno-server. When npm is available, the React client is
# built first and embedded (the "client" build tag); otherwise, or with
# SKIP_CLIENT=1, the server is built without it and shows a placeholder page.
# Each build takes the next version number, written to code/bin/VERSION.
set -euo pipefail
cd "$(dirname "$0")/../code"
version="$(../scripts/version.sh next)"
tags=""
if [[ "${SKIP_CLIENT:-}" != "1" ]] && command -v npm >/dev/null; then
  (cd web && npm ci --no-audit --no-fund && npm run build)
  tags="client"
else
  echo "building without the web client (npm not found or SKIP_CLIENT=1)"
fi
go build -tags "$tags" -o bin/uno-server ./cmd/server
echo "$version" >bin/VERSION
echo "built code/bin/uno-server $version${tags:+ with the web client}"
