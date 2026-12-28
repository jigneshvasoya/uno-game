#!/usr/bin/env bash
# Checks that the project's records are ready for a release: approvals, test
# results, the risk register, and reports made for the code being released. It
# reads documents only; the release skill lists the checks a person or an agent
# has to make. Exits 1 when something is not ready, 2 when it cannot check.
# check() calls the functions by name, and the backquotes are Markdown.
# shellcheck disable=SC2329,SC2016
set -uo pipefail
cd "$(dirname "$0")/.." || exit 2
table=design/traceability.md
register=security/risk-register.md
# A change to any of these makes a report old: what ships, and what the scans skip.
covered=(code scripts .github .gitleaks.toml .semgrepignore security/known-vulnerabilities.txt
  security/static-analysis/golangci.yaml security/owasp/known-findings.txt)

if ! dirty="$(git status --porcelain)" || [[ -n $dirty ]]; then
  echo "commit or undo the changes first: only committed records are part of a release" >&2; exit 2
fi
# A missing or reworded table must not look like one without problems.
if ! grep -qE '^\| REQ-[0-9]+-AC[0-9]+ ' "$table" || ! grep -qE '^\| SEC-[0-9]+ ' "$register"; then
  echo "cannot read $table or $register" >&2; exit 2
fi

failed=0
# check NAME COMMAND...: passes when the command succeeds and prints nothing.
check() {
  local name=$1 problems
  shift
  problems="$("$@")" || problems="$problems
the check itself failed"
  if [[ -z $problems ]]; then echo "PASS  $name"; return; fi
  echo "FAIL  $name"; printf '%s\n' "$problems" | sed '/^$/d; s/^/      /'; failed=1
}

approvals() {
  local f line
  for f in requirements/features/REQ-*.md design/architecture/DES-*.md design/features/DES-*.md design/decisions/ADR-*.md; do
    line="$(grep -m1 '^- \*\*Status:\*\*' "$f")"
    if [[ ! $line =~ ^-\ \*\*Status:\*\*\ (Approved|Accepted|Superseded) ]] ||
      grep -qiE 'pending|draft|proposed|not (yet )?(approved|accepted)|unapproved' <<<"$line"; then
      echo "$f: ${line:-no status line}"
    fi
  done
}

api() { [[ -s design/api.md ]] || echo "design/api.md does not exist"; }

# Criteria without a row in the traceability table.
untraced() {
  comm -23 <(grep -ohE '^- \*\*REQ-[0-9]+-AC[0-9]+' requirements/features/*.md | sed 's/^- \*\*//' | sort -u) \
    <(grep -oE '^\| REQ-[0-9]+-AC[0-9]+' "$table" | sed 's/^| //' | sort -u)
}

# Rows without code, tests or a passing result that names a commit. Columns
# count from the right, because a link in an earlier one may hold a "|".
unproven() {
  awk -F'|' '/^\| REQ-[0-9]+-AC[0-9]+ / {
    for (i = NF - 3; i < NF; i++) gsub(/^ +| +$/, "", $i)
    id = $2; gsub(/ /, "", id); missing = ""
    if ($(NF-3) == "") missing = missing " code"
    if ($(NF-2) == "") missing = missing " tests"
    if ($(NF-1) !~ /^Pass[ ,].*`[0-9a-f]+`/) missing = missing " passing-result-with-commit"
    if (missing != "") print id ": no" missing }' "$table"
}

# changed_since COMMIT PATH...: says why something checked at COMMIT is old, if it is.
changed_since() {
  local commit=$1
  shift
  if ! git merge-base --is-ancestor "$commit" HEAD 2>/dev/null; then
    echo "$commit is not part of this version"
  elif ! git diff --quiet "$commit" HEAD -- "$@"; then
    echo "there are changes since $commit"
  fi
}

# Results from a run on older code.
old_results() {
  local commit why
  awk -F'|' '/^\| REQ-[0-9]+-AC[0-9]+ / && match($(NF-1), /`[0-9a-f]+`/) {
    print substr($(NF-1), RSTART + 1, RLENGTH - 2) }' "$table" | sort -u |
    while read -r commit; do
      why="$(changed_since "$commit" code)"
      if [[ -n $why ]]; then echo "results at $commit: $why"; fi
    done
}

# Unfinished findings that are High or Critical, past their due date, or
# written in a way this cannot read.
risks() {
  awk -F'|' -v today="$(date -u +%F)" '/^\| SEC-[0-9]+ / {
    for (i = 1; i <= NF; i++) gsub(/^ +| +$/, "", $i)
    status = $(NF-1); due = $(NF-2); severity = $(NF-5)
    if (status ~ /^(Fixed|Accepted)/) next
    if (severity !~ /^(Critical|High|Medium|Low)$/) print $2 ": cannot read the severity \"" severity "\""
    else if (severity ~ /^(High|Critical)$/) print $2 ": " severity " and " status
    else if (due !~ /^[0-9][0-9][0-9][0-9]-[0-9][0-9]-[0-9][0-9]$/) print $2 ": cannot read the due date \"" due "\""
    else if (due < today) print $2 ": due " due " and " status }' "$register"
}

# A report covers the first commit its Checked or Scanned line names. Later
# ones on that line are rechecks of a part.
old_report() {
  local line commit
  line="$(grep -m1 -E '^- \*\*(Checked|Scanned):\*\*' "$1")"
  commit="$(grep -oE 'at commit \[?`[0-9a-f]{7,40}`' <<<"$line" | head -1 | grep -oE '[0-9a-f]{7,40}')"
  if [[ -z $commit ]]; then
    printf '%s\n' "its Checked or Scanned line does not say \"at commit \`hash\`\""
  else
    changed_since "$commit" "${covered[@]}"
  fi
}

check "requirements, designs and decisions are approved" approvals
check "the API is documented" api
check "every criterion is in the traceability table" untraced
check "every criterion has code, tests and a passing result" unproven
check "the results are from this code" old_results
check "no High, Critical or overdue finding is left" risks
for report in security/threat-model/TM-*.md security/static-analysis/report.md \
  security/image-scans/report.md security/owasp/report.md security/soc2/controls.md; do
  check "$report is current" old_report "$report"
done
exit "$failed"
