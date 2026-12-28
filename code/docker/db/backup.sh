#!/bin/sh
# Saves the game's database once a day in /backups, and keeps the newest three
# copies there, release copies included (DES-001, Deployment). The backup
# service of compose.yaml runs this. PGHOST, PGUSER, PGPASSWORD and PGDATABASE
# name the database. A copy that fails is tried again after 10 minutes.
set -u
umask 077
cd /backups || exit 1

# The copies, newest first: the daily ones, and those the release skill makes.
# Their names hold no spaces. Other files are nobody's business here.
copies() {
  # shellcheck disable=SC2012
  ls -1t uno-daily-*.dump uno-v*.dump 2>/dev/null
}

# How many finished games a copy holds. Fails when it cannot be read.
games() {
  pg_restore --list "$1" 2>/dev/null | grep -q 'TABLE DATA public players' || return 1
  pg_restore --data-only --table=games --file=- "$1" | sed -n '/^COPY /,/^\\\.$/p' | grep -cv -e '^COPY ' -e '^\\\.$'
  return 0
}

save() {
  f="uno-daily-$(date -u +%Y%m%dT%H%M%SZ).dump"
  if ! pg_dump -Fc >"$f.part" || ! now="$(games "$f.part")"; then
    rm -f "$f.part"
    echo "the backup failed; it is tried again in 10 minutes" >&2
    return 1
  fi
  # Finished games are never deleted, so fewer of them means that data was
  # lost. Copies of what is left must not push out the good ones.
  last="$(copies | head -1)"
  if [ -n "$last" ] && had="$(games "$last")" && [ "$now" -lt "$had" ]; then
    rm -f "$f.part"
    echo "no backup made: the database holds $now finished games, and $last holds $had. If that is right, move the old copies to another folder" >&2
    return 1
  fi
  mv "$f.part" "$f"
  echo "saved $f"
}

prune() {
  copies | tail -n +4 | while read -r old; do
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
