#!/usr/bin/env bash
# Checks that the project's records are ready for a release: approvals, test
# results, the risk register, and reports made for the code being released. It
# reads documents only; the release skill lists the checks a person or an agent
# has to make. Exits 1 when something is not ready.
set -uo pipefail
cd "$(dirname "$0")/.." || exit 2

# A missing or reworded table must not look like one without problems.
if ! grep -qE '^\| REQ-[0-9]+-AC[0-9]+ ' design/traceability.md || ! grep -qE '^\| SEC-[0-9]+ ' security/risk-register.md; then
  echo "cannot read design/traceability.md or security/risk-register.md" >&2; exit 2
fi

failed=0
# check NAME PROBLEMS: passes when there are none.
check() {
  if [[ -z $2 ]]; then echo "PASS  $1"; return; fi
  echo "FAIL  $1"; printf '%s\n' "$2" | sed 's/^/      /'; failed=1
}

approvals() {
  local f line
  for f in requirements/features/REQ-*.md design/architecture/DES-*.md design/features/DES-*.md design/decisions/ADR-*.md; do
    line="$(grep -m1 '^- \*\*Status:\*\*' "$f")"
    if [[ ! $line =~ ^-\ \*\*Status:\*\*\ (Approved|Accepted|Superseded) || $line == *[Pp]ending* ]]; then
      echo "$f: ${line:-no status line}"
    fi
  done
}

# Criteria without a row in the traceability table.
untraced() {
  comm -23 <(grep -ohE '^- \*\*REQ-[0-9]+-AC[0-9]+' requirements/features/*.md | sed 's/^- \*\*//' | sort -u) \
    <(grep -oE '^\| REQ-[0-9]+-AC[0-9]+' design/traceability.md | sed 's/^| //' | sort -u)
}

# Rows without code, tests or a passing result. Columns count from the right,
# because a link in an earlier one may hold a "|".
unproven() {
  awk -F'|' '/^\| REQ-[0-9]+-AC[0-9]+ / {
    for (i = NF - 3; i < NF; i++) gsub(/^ +| +$/, "", $i)
    id = $2; gsub(/ /, "", id); missing = ""
    if ($(NF-3) == "") missing = missing " code"
    if ($(NF-2) == "") missing = missing " tests"
    if ($(NF-1) !~ /^Pass/) missing = missing " passing-result"
    if (missing != "") print id ": no" missing }' design/traceability.md
}

# Unfinished findings that are High or Critical, or past their due date.
risks() {
  awk -F'|' -v today="$(date -u +%F)" '/^\| SEC-[0-9]+ / {
    for (i = 1; i <= NF; i++) gsub(/^ +| +$/, "", $i)
    status = $(NF-1); due = $(NF-2); severity = $4
    if (status ~ /^(Fixed|Accepted)/) next
    if (severity ~ /^(High|Critical)/) print $2 ": " severity " and " status
    else if (due < today) print $2 ": due " due " and " status }' security/risk-register.md
}

# A report counts for this code when nothing that ships has changed since the
# commit it names.
stale() {
  local line commit
  line="$(grep -m1 -E '^- \*\*(Checked|Scanned):\*\*' "$1")"
  # shellcheck disable=SC2016 # the backquotes are Markdown
  commit="$(sed -nE 's/.*at commit \[?`([0-9a-f]{7,40})`.*/\1/p' <<<"$line")"
  if [[ -z $commit ]]; then
    echo "$1 does not say \"at commit \`hash\`\" on its Checked or Scanned line"
  elif ! git merge-base --is-ancestor "$commit" HEAD 2>/dev/null; then
    echo "$1 names $commit, which is not part of this version"
  elif ! git diff --quiet "$commit" HEAD -- code scripts .github; then
    echo "$1 was made at $commit; code, scripts or workflows have changed since"
  fi
}

check "requirements, designs and decisions are approved" "$(approvals)"
check "every criterion is in the traceability table" "$(untraced)"
check "every criterion has code, tests and a passing result" "$(unproven)"
check "no High, Critical or overdue finding is left" "$(risks)"
for report in security/threat-model/TM-*.md security/static-analysis/report.md \
  security/image-scans/report.md security/soc2/controls.md; do
  check "$report is current" "$(stale "$report")"
done
exit "$failed"
