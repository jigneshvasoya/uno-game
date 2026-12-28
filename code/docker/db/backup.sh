#!/bin/sh
# Saves the game's database once a day in /backups, and keeps the newest three
# copies there, whoever made them (DES-001, Deployment). The backup service of
# compose.yaml runs this. PGHOST, PGUSER, PGPASSWORD and PGDATABASE name the
# database. A copy that fails is tried again after 10 minutes.
set -u
umask 077
cd /backups || exit 1

save() {
  f="uno-daily-$(date -u +%Y%m%dT%H%M%SZ).dump"
  # A copy gets its final name only after pg_restore can read it.
  if pg_dump -Fc >"$f.part" && pg_restore --list "$f.part" | grep -q 'TABLE DATA public players'; then
    mv "$f.part" "$f"
    echo "saved $f"
  else
    rm -f "$f.part"
    echo "the backup failed; it is tried again in 10 minutes" >&2
    return 1
  fi
}

# The names hold no spaces: this script and the release skill make them.
prune() {
  # shellcheck disable=SC2012
  ls -1t uno-*.dump | tail -n +4 | while read -r old; do
    rm -- "$old"
    echo "deleted $old"
  done
}

rm -f uno-daily-*.part # from a copy that was cut off
while :; do
  if [ -z "$(find . -name 'uno-daily-*.dump' -mmin -1440)" ]; then
    save && prune
  fi
  sleep 600
done
