#!/usr/bin/env bash
# Manages the Docker Compose stack in code/docker/compose.yaml (HTTPS
# proxy, server and PostgreSQL), which build-agent keeps running between builds.
#
#   scripts/stack.sh up       start the stack, building the images only if one is missing
#   scripts/stack.sh rebuild  rebuild the images from the current checkout and restart the app
#                             (both also make or renew the HTTPS certificate)
#   scripts/stack.sh candidate  rebuild as the next release candidate, such as 1.0.1-rc.1, and
#                             tag the commit and the images with it. Needs a clean checkout of
#                             a commit that is on main. Pushes nothing.
#   scripts/stack.sh status   show the containers, the built version and commit, and /healthz
#   scripts/stack.sh logs     follow the app's logs
#   scripts/stack.sh down     stop the stack; the database volume is kept
#
# Every build gets a new version number from scripts/version.sh, which is put on
# the app image as a label. Builds wait until /healthz answers, then record the
# version in var/stack/built-version and the commit in var/stack/built-commit,
# which test-agent reads to choose its tests.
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

# The file holds the database and admin passwords (SEC-029).
if [[ -n "$(find code/docker/.env -perm /077)" ]]; then
  chmod 600 code/docker/.env
  echo "code/docker/.env can now be read only by its owner"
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

# Shows what the server did at this start about the admin and the sample users.
# It is only information, so a failure here does not stop the script.
show_setup() {
  local since
  since="$(docker inspect -f '{{.State.StartedAt}}' "$(docker compose ps -q app)")" &&
    docker compose logs --no-log-prefix --since "$since" app 2>&1 | sed -n 's/^.* setup: //p' ||
    echo "could not read the server's log: see scripts/stack.sh logs" >&2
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

# Builds the images as version $1. compose.yaml puts APP_VERSION on the app image.
build_images() {
  export APP_VERSION="$1"
  echo "building version $APP_VERSION"
  docker compose build
}

restart_app() {
  docker compose up -d --wait db
  docker compose up -d --no-deps --force-recreate app
  wait_healthy
  show_setup
  record_build
  start_proxy
}

# A candidate must be exactly a commit on main, so that the release cut from it
# holds only reviewed work.
check_candidate() {
  git fetch --quiet --tags origin main
  if [[ -n "$(git status --porcelain)" ]]; then
    echo "a release candidate needs a checkout without changes" >&2; return 1
  fi
  if ! git merge-base --is-ancestor HEAD origin/main; then
    echo "a release candidate needs a commit that is on main" >&2; return 1
  fi
}

tag_candidate() {
  local image
  for image in uno-game uno-game-db uno-game-proxy; do
    docker tag "$image:local" "$image:$APP_VERSION"
  done
  git tag -a "v$APP_VERSION" -m "Release candidate $APP_VERSION"
  echo "tagged v$APP_VERSION in this clone; the release skill says when to push it"
}

record_build() {
  mkdir -p "$state"
  echo "$APP_VERSION" > "$state/built-version"
  echo "built version: $APP_VERSION"
  # A downloaded source archive has no git history.
  if ! commit="$(git rev-parse HEAD 2>/dev/null)"; then commit=unknown
  elif [[ -n "$(git status --porcelain -- code)" ]]; then commit="$commit-dirty"; fi
  echo "$commit" > "$state/built-commit"
  echo "built commit: $commit"
}

case "${1:-status}" in
  up)
    ensure_cert
    if docker image inspect uno-game:local uno-game-db:local uno-game-proxy:local >/dev/null 2>&1; then
      docker compose up -d app
    else
      version="$(scripts/version.sh next)"
      build_images "$version"
      docker compose up -d app
      record_build
    fi
    wait_healthy
    show_setup
    start_proxy ;;
  rebuild)
    ensure_cert
    version="$(scripts/version.sh next)"
    build_images "$version"
    restart_app ;;
  candidate)
    check_candidate
    ensure_cert
    version="$(scripts/version.sh rc)"
    build_images "$version"
    restart_app
    tag_candidate ;;
  status)
    docker compose ps
    echo "built version: $(cat "$state/built-version" 2>/dev/null || echo unknown)"
    echo "built commit: $(cat "$state/built-commit" 2>/dev/null || echo unknown)"
    echo "tested commit: $(cat "$state/tested-commit" 2>/dev/null || echo none)"
    http_health && echo " (healthz)" || echo "healthz: not answering"
    https_health && echo " (healthz over HTTPS)" || echo "healthz over HTTPS: not answering" ;;
  logs) docker compose logs -f app ;;
  down) docker compose down ;;
  *) echo "usage: $0 [up|rebuild|candidate|status|logs|down]" >&2; exit 2 ;;
esac
