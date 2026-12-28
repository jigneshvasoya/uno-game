#!/usr/bin/env bash
# Runs the open-source security scanners. Only Docker is needed: every tool
# runs from an image pinned by digest.
#
#   scripts/security.sh secrets  gitleaks over the full git history and the working files
#   scripts/security.sh staged   gitleaks over staged changes (the pre-commit hook)
#   scripts/security.sh code     golangci-lint with gosec, and Semgrep
#   scripts/security.sh deps     govulncheck and Trivy over Go modules and npm packages
#   scripts/security.sh image    hadolint, then Trivy over the app, database and proxy images
#   scripts/security.sh lint     shellcheck and actionlint
#   scripts/security.sh owasp    OWASP Top 10: attacks on the running stack with our own checks
#                                and ZAP, and Semgrep and Trivy. Makes var/security/owasp/index.html.
#                                Only for a stack that can be thrown away: see OWASP_THROWAWAY.
#   scripts/security.sh full     everything except staged (default)
#
# Exits 1 when a scan finds something, 2 when a scan could not run. Detailed
# output goes to var/security/, which git ignores.
#
# IMAGE              app image to scan (default uno-game:local)
# OWASP_THROWAWAY    set to yes to confirm that the running stack's data can be thrown away
# SECURITY_RUN_ARGS  extra "docker run" options, for example for a proxy
# Suites are called by name, which shellcheck cannot see.
# shellcheck disable=SC2329
set -uo pipefail
root="$(cd "$(dirname "$0")/.." && pwd)"
cd "$root" || exit 2

GITLEAKS=zricethezav/gitleaks:v8.30.1@sha256:c00b6bd0aeb3071cbcb79009cb16a60dd9e0a7c60e2be9ab65d25e6bc8abbb7f
GOLANGCI=golangci/golangci-lint:v2.16.0@sha256:8e228091f8898f4c47250baee41ec2a45efe3a4e8d34872a3d041b05ce86ff93
SEMGREP=semgrep/semgrep:1.190.0@sha256:7addb2e70ff1a67e571b3b5ace219c6148b3cb0ba533008a6e1cf5d6ef164402
TRIVY=aquasec/trivy:0.77.0@sha256:6c905f47039ccead7e05e9c452b9a880e02d5a410d7eb6b70fa71fd9f7f54a36
HADOLINT=hadolint/hadolint:v2.18.0@sha256:e4093683fae651e75680fc691340cc9c1b800f207c9f7a87e60d25658bd8ae57
SHELLCHECK=koalaman/shellcheck:v0.12.0@sha256:58f379f5dc85dd049c9795f66706745f7cf9c8638f5149f4a5b87c0d42de4149
ACTIONLINT=rhysd/actionlint:1.7.12@sha256:b1934ee5f1c509618f2508e6eb47ee0d3520686341fec936f3b79331f9315667
ZAP=zaproxy/zap-stable@sha256:d0fa70b1d435b883ed66ab97f8b50a5406dc75e9fbaeef80a8884293c8f9437c # 2.17.1
GOVULNCHECK=golang.org/x/vuln/cmd/govulncheck@v1.11.0
# The same tag as the Go stage of code/docker/Dockerfile, so that the standard
# library checked is the one shipped.
GO_IMAGE="$(sed -n 's/^FROM \(golang:[^ ]*\).*/\1/p' code/docker/Dockerfile)"

out=var/security
known=security/known-vulnerabilities.txt
mkdir -p "$out"
worst=0

read -r -a extra <<<"${SECURITY_RUN_ARGS:-}"
run() { docker run --rm ${extra[@]+"${extra[@]}"} "$@"; }
repo=(-v "$root:/repo:ro" -w /repo)

# result NAME STATUS FOUND: prints one line. STATUS equal to FOUND means the
# tool reported findings; any other non-zero status means it did not finish.
result() {
  if [[ $2 -eq 0 ]]; then echo "PASS  $1"
  elif [[ $2 -eq $3 ]]; then echo "FAIL  $1"; [[ $worst -lt 1 ]] && worst=1
  else echo "ERROR $1 could not run (exit $2)"; worst=2; fi
}

secrets() {
  run "${repo[@]}" "$GITLEAKS" git --redact --no-banner --exit-code 1 .
  result "gitleaks: git history" $? 1
  # Only files git knows or would add, so ignored files such as .env, which
  # hold real secrets on purpose, are not reported.
  local tmp; tmp="$(mktemp -d)"
  git ls-files -z --cached --others --exclude-standard |
    while IFS= read -r -d '' f; do [[ -f $f ]] && printf '%s\0' "$f"; done |
    tar --null -T - -cf - | tar -xf - -C "$tmp"
  run -v "$tmp:/repo:ro" -w /repo "$GITLEAKS" dir --redact --no-banner --exit-code 1 .
  result "gitleaks: working files" $? 1
  rm -rf "$tmp"
}

staged() {
  run "${repo[@]}" "$GITLEAKS" git --staged --redact --no-banner --exit-code 1 .
  result "gitleaks: staged changes" $? 1
}

code() {
  run -v "$root:/repo:ro" -w /repo/code -v uno-security-go:/go/pkg/mod "$GOLANGCI" \
    golangci-lint run --config /repo/security/static-analysis/golangci.yaml ./...
  result "golangci-lint: Go quality and gosec" $? 1
  # The excluded rule repeats gosec G124, which stays on everywhere except the
  # one reviewed place named in golangci.yaml.
  run "${repo[@]}" "$SEMGREP" semgrep scan --metrics=off --error --quiet \
    --exclude-rule go.lang.security.audit.net.cookie-missing-secure.cookie-missing-secure \
    --config p/golang --config p/typescript --config p/react --config p/dockerfile \
    --config p/docker-compose --config p/github-actions --exclude '*.svg' .
  result "semgrep: Go, client, Docker and CI" $? 1
}

deps() {
  # govulncheck lists only flaws in code the server can reach. It has no
  # ignore list, so tracked IDs are taken out here.
  local log="$out/govulncheck.txt" status new
  run -v "$root/code:/src:ro" -w /src -v uno-security-go:/go/pkg/mod "$GO_IMAGE" \
    go run "$GOVULNCHECK" ./... >"$log" 2>&1
  status=$?
  if [[ $status -ne 0 ]] && ! grep -q '^Vulnerability #' "$log"; then
    tail -5 "$log"
    result "govulncheck: reachable Go flaws" 125 1
  else
    new="$(sed -n 's/^Vulnerability #[0-9]*: //p' "$log" | sort -u | comm -23 - <(tracked))"
    [[ -n $new ]] && { echo "New reachable flaws (details in $log):"; echo "$new"; }
    result "govulncheck: reachable Go flaws" "$([[ -z $new ]]; echo $?)" 1
  fi
  trivy fs --scanners vuln --include-dev-deps --skip-dirs code/web/node_modules code
  result "trivy: Go modules and npm packages" $? 1
}

# Unexpired IDs in the known-vulnerabilities list, sorted.
tracked() {
  awk -v today="$(date -u +%F)" '!/^#/ && NF {
    keep = 1
    for (i = 2; i <= NF; i++) if ($i ~ /^exp:/ && substr($i, 5) <= today) keep = 0
    if (keep) print $1 }' "$known" | sort -u
}

# Fails on High and Critical flaws that have a fix and are not tracked.
trivy() {
  run "${repo[@]}" -v uno-security-trivy:/root/.cache/trivy "$TRIVY" "$1" --quiet --disable-telemetry --skip-version-check \
    --severity HIGH,CRITICAL --ignore-unfixed --ignorefile "$known" --exit-code 1 "${@:2}"
}

# Images are scanned as saved files, so that no scanner gets the Docker socket,
# which would give it control of the whole machine.
image() {
  local name tar
  run "${repo[@]}" "$HADOLINT" hadolint --failure-threshold warning \
    code/docker/Dockerfile code/docker/db/Dockerfile code/docker/proxy/Dockerfile
  result "hadolint: Dockerfiles" $? 1
  for name in "${IMAGE:-uno-game:local}" uno-game-db:local uno-game-proxy:local; do
    tar="$out/${name//[:\/]/_}.tar"
    if ! docker save "$name" -o "$tar"; then
      echo "cannot read image $name: run scripts/stack.sh rebuild first" >&2
      result "trivy: image $name" 125 1
      continue
    fi
    trivy image --scanners vuln,secret --image-config-scanners misconfig,secret --input "$tar"
    result "trivy: image $name" $? 1
    if [[ $name == "${IMAGE:-uno-game:local}" ]]; then
      run "${repo[@]}" -v uno-security-trivy:/root/.cache/trivy "$TRIVY" image --quiet --disable-telemetry --skip-version-check \
        --format cyclonedx --input "$tar" >"$out/app.cdx.json"
      result "trivy: app bill of materials ($out/app.cdx.json)" $? 1
    fi
    rm -f "$tar"
  done
}

lint() {
  run "${repo[@]}" "$SHELLCHECK" scripts/*.sh .githooks/*
  result "shellcheck: scripts" $? 1
  run "${repo[@]}" "$ACTIONLINT" -color=false
  result "actionlint: workflows" $? 1
}

# The code scanners run while ZAP attacks, because they do not depend on it.
# scripts/owasp.py judges all the results together, so a scanner's own exit code
# only matters when it left no result.
owasp() {
  local dir="$out/owasp" status
  if [[ ${OWASP_THROWAWAY:-} != yes ]]; then
    echo "The OWASP scan attacks the running stack. Never run it on the game people play on." >&2
    echo "Set OWASP_THROWAWAY=yes for a stack whose data can be thrown away." >&2
    result "owasp: Top 10 scan" 125 1; return
  fi
  python3 scripts/owasp_test.py
  result "owasp: the scan's own tests" $? 1
  rm -rf "$dir"; mkdir -p "$dir"
  run "${repo[@]}" "$SEMGREP" semgrep scan --metrics=off --quiet --json --config p/owasp-top-ten \
    --exclude '*.svg' . >"$dir/semgrep.json" &
  run "${repo[@]}" -v uno-security-trivy:/root/.cache/trivy "$TRIVY" fs --quiet --disable-telemetry --skip-version-check \
    --scanners vuln --include-dev-deps --skip-dirs code/web/node_modules --format json code >"$dir/trivy.json" &
  if python3 scripts/owasp.py probe "$dir"; then
    docker run --rm --network host -v "$root/$dir/zap:/zap/wrk" "$ZAP" \
      zap.sh -cmd -silent -port 8099 -autorun /zap/wrk/plan.yaml >"$dir/zap.log" 2>&1 || tail -5 "$dir/zap.log"
    python3 scripts/owasp.py after "$dir"
  fi
  wait
  python3 scripts/owasp.py clean "$dir"
  python3 scripts/owasp.py report "$dir"
  status=$?
  echo "report: $dir/index.html"
  result "owasp: Top 10 scan" "$status" 1
}

command -v docker >/dev/null || { echo "docker is needed to run the scanners" >&2; exit 2; }
case "${1:-full}" in
  secrets|staged|code|deps|image|lint|owasp) "$1" ;;
  full) for s in secrets code deps image lint owasp; do echo "== $s"; "$s"; done ;;
  *) echo "usage: $0 [secrets|staged|code|deps|image|lint|owasp|full]" >&2; exit 2 ;;
esac
exit "$worst"
