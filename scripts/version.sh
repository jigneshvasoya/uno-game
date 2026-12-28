#!/usr/bin/env bash
# Works out the version number of a build. scripts/build.sh and scripts/stack.sh
# call it, so every build gets a new number:
#
#   1.0.1-dev.7  the 7th build of this checkout on the way to 1.0.1
#   1.0.1-rc.2   the 2nd release candidate of 1.0.1, numbered from the git tags
#   1.0.1        a build of the commit tagged v1.0.1, with nothing changed
#
#   scripts/version.sh base  the release being worked towards
#   scripts/version.sh next  take the number for an ordinary build
#   scripts/version.sh rc    the number for the next release candidate; fetch the tags first
#
# VERSION holds the release being worked towards. Once it is tagged, the patch
# number goes up by itself; edit VERSION only for a new minor or major version.
set -euo pipefail
cd "$(dirname "$0")/.."

tags() { git tag "$@" 2>/dev/null || true; }

base() {
  local v
  v="$(tr -d '[:space:]' <VERSION)"
  if [[ ! $v =~ ^[0-9]+\.[0-9]+\.[0-9]+$ ]]; then
    echo "VERSION must hold a number such as 1.0.1, not '$v'" >&2; return 1
  fi
  while [[ -n "$(tags --list "v$v")" ]]; do v="${v%.*}.$((${v##*.} + 1))"; done
  echo "$v"
}

# The release tag on this commit, if nothing has changed since.
released() {
  local tag
  tag="$(tags --points-at HEAD | grep -E '^v[0-9]+\.[0-9]+\.[0-9]+$' | sort -V | tail -1)" || return 0
  if [[ -z "$(git status --porcelain)" ]]; then echo "${tag#v}"; fi
}

next() {
  local v state=var/stack/build-number last_v="" last_n=0
  v="$(released)"
  if [[ -n $v ]]; then echo "$v"; return; fi
  v="$(base)"
  if [[ -f $state ]]; then read -r last_v last_n <"$state" || true; fi
  if [[ $last_v != "$v" || ! $last_n =~ ^[0-9]+$ ]]; then last_n=0; fi
  mkdir -p "${state%/*}"
  echo "$v $((last_n + 1))" >"$state"
  echo "$v-dev.$((last_n + 1))"
}

rc() {
  local v last
  v="$(base)"
  last="$(tags --list "v$v-rc.*" | sed 's/.*-rc\.//' | sort -n | tail -1)"
  echo "$v-rc.$((${last:-0} + 1))"
}

case "${1:-}" in
  base|next|rc) "$1" ;;
  *) echo "usage: $0 [base|next|rc]" >&2; exit 2 ;;
esac
