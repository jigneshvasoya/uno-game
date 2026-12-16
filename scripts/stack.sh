#!/usr/bin/env bash
# Manages the Docker Compose stack in code/docker/compose.yaml (server and
# PostgreSQL), which build-agent keeps running between builds.
#
#   scripts/stack.sh up       start the stack, building the image only if it is missing
#   scripts/stack.sh rebuild  rebuild the image from the current checkout and restart the app
#   scripts/stack.sh status   show the containers, the built commit and /healthz
#   scripts/stack.sh logs     follow the app's logs
#   scripts/stack.sh down     stop the stack; the database volume is kept
#
# `up` and `rebuild` wait until /healthz answers, then record the commit they
# built in var/stack/built-commit, which test-agent reads to choose its tests.
# Extra compose files can be added with COMPOSE_FILE (colon-separated).
set -euo pipefail
root="$(cd "$(dirname "$0")/.." && pwd)"
cd "$root"
export COMPOSE_FILE="${COMPOSE_FILE:-code/docker/compose.yaml}"
port="${PORT:-8080}"
state="var/stack"

if [[ ! -f code/docker/compose.yaml ]]; then
  echo "code/docker/compose.yaml not found" >&2; exit 1
fi
if [[ ! -f code/docker/.env ]]; then
  echo "code/docker/.env not found: copy code/docker/.env.example and set POSTGRES_PASSWORD" >&2; exit 1
fi

wait_healthy() {
  for _ in $(seq 1 60); do
    if curl -fsS "http://localhost:$port/healthz" >/dev/null 2>&1; then
      echo "stack is healthy on http://localhost:$port"; return 0
    fi
    sleep 1
  done
  echo "stack did not become healthy within 60s" >&2
  docker compose logs --tail 50 app >&2
  return 1
}

record_build() {
  mkdir -p "$state"
  commit="$(git rev-parse HEAD)"
  if [[ -n "$(git status --porcelain -- code)" ]]; then commit="$commit-dirty"; fi
  echo "$commit" > "$state/built-commit"
  echo "built commit: $commit"
}

case "${1:-status}" in
  up)
    if docker image inspect uno-game:local >/dev/null 2>&1; then
      docker compose up -d
    else
      docker compose up -d --build
      record_build
    fi
    wait_healthy ;;
  rebuild)
    docker compose build app
    docker compose up -d --wait db
    docker compose up -d --no-deps --force-recreate app
    wait_healthy
    record_build ;;
  status)
    docker compose ps
    echo "built commit: $(cat "$state/built-commit" 2>/dev/null || echo unknown)"
    echo "tested commit: $(cat "$state/tested-commit" 2>/dev/null || echo none)"
    curl -fsS "http://localhost:$port/healthz" && echo " (healthz)" || echo "healthz: not answering" ;;
  logs) docker compose logs -f app ;;
  down) docker compose down ;;
  *) echo "usage: $0 [up|rebuild|status|logs|down]" >&2; exit 2 ;;
esac
