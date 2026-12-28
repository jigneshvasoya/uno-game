#!/usr/bin/env bash
# Manages the Docker Compose stack in code/docker/compose.yaml (HTTPS
# proxy, server and PostgreSQL), which build-agent keeps running between builds.
#
#   scripts/stack.sh up       start the stack, building the images only if one is missing
#   scripts/stack.sh rebuild  rebuild the images from the current checkout and restart the app
#                             (both also make or renew the HTTPS certificate)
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
state="var/stack"
certs="var/certs"
# The proxy runs as the owner of the certificate's key.
PROXY_UID="$(id -u)"
export PROXY_UID

if [[ ! -f code/docker/compose.yaml ]]; then
  echo "code/docker/compose.yaml not found" >&2; exit 1
fi
if [[ ! -f code/docker/.env ]]; then
  echo "code/docker/.env not found: copy code/docker/.env.example and set POSTGRES_PASSWORD" >&2; exit 1
fi

# The published port of a running service, whether set in the shell or in .env.
published() {
  local at
  at="$(docker compose port "$1" "$2" 2>/dev/null)" && echo "${at##*:}"
}

http_health() {
  curl -fsS "http://localhost:$(published app 8080)/healthz"
}

# Checks the proxy against the certificate on disk, so it also fails when the
# proxy still serves an older one.
https_health() {
  curl -fsS --cacert "$certs/cert.pem" "https://localhost:$(published proxy 8443)/healthz"
}

wait_healthy() {
  for _ in $(seq 1 60); do
    if http_health >/dev/null 2>&1; then
      echo "server is healthy on http://localhost:$(published app 8080)"; return 0
    fi
    sleep 1
  done
  echo "stack did not become healthy within 60s" >&2
  docker compose logs --tail 50 app >&2
  return 1
}

# Makes the self-signed certificate for localhost, or a new one in the last 30
# days of its year. It is not a certificate authority, so trusting it cannot
# make a browser trust anything else.
ensure_cert() {
  if openssl x509 -checkend 2592000 -noout -in "$certs/cert.pem" >/dev/null 2>&1; then return; fi
  command -v openssl >/dev/null || { echo "openssl is needed to make the HTTPS certificate" >&2; exit 1; }
  mkdir -p "$certs"
  if ! (umask 077 && openssl req -x509 -newkey ec -pkeyopt ec_paramgen_curve:P-256 -nodes -days 365 \
    -subj "/CN=localhost" -addext "subjectAltName=DNS:localhost,IP:127.0.0.1" \
    -addext "basicConstraints=critical,CA:FALSE" -addext "extendedKeyUsage=serverAuth" \
    -keyout "$certs/key.pem" -out "$certs/cert.pem" 2>"$certs/openssl.log"); then
    cat "$certs/openssl.log" >&2
    echo "could not make the HTTPS certificate in $certs" >&2
    exit 1
  fi
  chmod 644 "$certs/cert.pem"
  echo "made a new certificate in $certs: browsers warn until you accept or trust it"
}

# Starts the proxy, restarts it if it does not serve the certificate on disk,
# and checks that the game answers over HTTPS.
start_proxy() {
  docker compose up -d --wait --no-deps proxy
  if ! https_health >/dev/null 2>&1; then
    docker compose up -d --wait --no-deps --force-recreate proxy
  fi
  if ! https_health >/dev/null; then
    echo "the proxy does not answer over HTTPS" >&2
    docker compose logs --tail 20 proxy >&2
    return 1
  fi
  echo "play at https://localhost:$(published proxy 8443)"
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
    ensure_cert
    if docker image inspect uno-game:local uno-game-db:local uno-game-proxy:local >/dev/null 2>&1; then
      docker compose up -d app
    else
      docker compose build
      docker compose up -d app
      record_build
    fi
    wait_healthy
    start_proxy ;;
  rebuild)
    ensure_cert
    docker compose build
    docker compose up -d --wait db
    docker compose up -d --no-deps --force-recreate app
    wait_healthy
    record_build
    start_proxy ;;
  status)
    docker compose ps
    echo "built commit: $(cat "$state/built-commit" 2>/dev/null || echo unknown)"
    echo "tested commit: $(cat "$state/tested-commit" 2>/dev/null || echo none)"
    http_health && echo " (healthz)" || echo "healthz: not answering"
    https_health && echo " (healthz over HTTPS)" || echo "healthz over HTTPS: not answering" ;;
  logs) docker compose logs -f app ;;
  down) docker compose down ;;
  *) echo "usage: $0 [up|rebuild|status|logs|down]" >&2; exit 2 ;;
esac
