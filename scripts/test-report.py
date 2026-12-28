#!/usr/bin/env python3
"""Makes one readable report from the results of scripts/test.sh.

    TEST_REPORTS=var/test-reports scripts/test.sh
    scripts/test-report.py var/test-reports [TITLE]

Reads the JUnit file of each suite in the directory, and writes index.html and
summary.md beside them. Test names are shown as sentences: TestPlayersCanPause
as "Players can pause". A test made of named cases counts as its cases. Exits 1 when a test failed or was skipped, or when a
suite has no results, because none of those is a pass. Exits 2 when it cannot
read the results.
"""
import html
import re
import subprocess
import sys
from datetime import datetime, timezone
from pathlib import Path
from xml.etree import ElementTree  # nosemgrep: use-defused-xml -- reads only our own test results

SUITES = {
    "unit": "Unit: the server",
    "client": "Unit: the web client",
    "smoke": "Smoke: is it running?",
    "uat": "Acceptance: does it do what was asked?",
    "regression": "Regression: do fixed problems stay fixed?",
}

# What each Go package is, for people who do not read the code.
PARTS = {
    "cmd/server": "Setup and commands",
    "internal/feature": "Features",
    "internal/game": "Card rules",
    "internal/password": "Passwords",
    "internal/server": "Server",
    "internal/store": "Database",
    "internal/table": "Table",
    "internal/theme": "Card themes",
    "tests/smoke": "Running game",
    "tests/regression": "Fixed problems",
}

# Words of the game and the code that keep their capitals in a sentence.
NAMES = ("UNO", "Wild Draw 4", "Draw 2", "Wild", "Reverse", "Skip", "Classic", "PIN", "API", "PostgreSQL")

STYLE = """
:root { color-scheme: light dark }
body { font: 16px/1.5 system-ui, sans-serif; max-width: 60rem; margin: 2rem auto; padding: 0 1rem }
table { border-collapse: collapse; width: 100% }
th, td { text-align: left; padding: .3rem .6rem; border-bottom: 1px solid #8886; overflow-wrap: anywhere }
td.n, th.n { text-align: right }
td.n, th.n, .passed, .failed, .skipped { white-space: nowrap }
pre { white-space: pre-wrap; overflow-wrap: anywhere }
summary { cursor: pointer; font-weight: 600; margin: 1rem 0 .5rem }
.failed, .skipped { font-weight: 700 }
"""


def sentence(name):
    """Returns "Players can play Draw 2" for "TestPlayersCanPlayDraw2"."""
    words = re.findall(r"[A-Z]+(?![a-z])|[A-Z]?[a-z]+|[0-9]+", name.removeprefix("Test"))
    text = " ".join(words).lower()
    for known in NAMES:
        text = re.sub(rf"\b{known}(?=s?\b)", known, text, flags=re.IGNORECASE)
    return text[:1].upper() + text[1:]


def readable(group, name):
    """Returns the part of the game and the sentence to show for a test."""
    if " > " in name:  # the web client: "Playing a card > a Wild asks for a color"
        part, _, test = name.partition(" > ")
        return part, test[:1].upper() + test[1:]
    test, _, case = name.partition("/")
    if group.endswith("tests/uat") and case:  # the steps of a scenario
        return sentence(test), case[:1].upper() + case[1:].replace("_", " ")
    part = next((text for package, text in PARTS.items() if group.endswith(package)), group)
    return part, sentence(test) + (": " + case.replace("_", " ") if case else "")


def read_suite(path):
    """Returns (group, name, outcome, seconds, details) for each test in a JUnit file."""
    tests = []
    for case in ElementTree.parse(path).getroot().iter("testcase"):  # nosemgrep: use-defused-xml-parse -- as above
        outcome, details = "passed", ""
        for tag, word in (("skipped", "skipped"), ("failure", "failed"), ("error", "failed")):
            found = case.find(tag)
            if found is not None:
                outcome = word
                details = "\n".join(filter(None, (found.get("message"), found.text)))
        tests.append((case.get("classname", ""), case.get("name", ""), outcome,
                      float(case.get("time") or 0), details))
    # A test that passed with all its cases is counted as those cases.
    parents = {(group, name.partition("/")[0]) for group, name, *_ in tests if "/" in name}
    return [(*readable(test[0], test[1]), *test[2:]) for test in tests
            if test[2] != "passed" or test[:2] not in parents]


def count(tests, outcome):
    return sum(test[2] == outcome for test in tests)


def git(*args):
    done = subprocess.run(("git", *args), capture_output=True, text=True, check=False,
                          cwd=Path(__file__).parent)
    return done.stdout.strip() or "unknown"


def main():
    if len(sys.argv) not in (2, 3):
        print(__doc__, file=sys.stderr)
        return 2
    folder = Path(sys.argv[1])
    title = sys.argv[2] if len(sys.argv) == 3 else "UNO test report"
    try:
        folder.mkdir(parents=True, exist_ok=True)
        results = {name: read_suite(folder / f"{name}.xml") if (folder / f"{name}.xml").exists() else []
                   for name in SUITES}
    except (OSError, ValueError, ElementTree.ParseError) as err:
        print(f"cannot read the results in {folder}: {err}", file=sys.stderr)
        return 2

    everything = [test for tests in results.values() for test in tests]
    missing = [name for name, tests in results.items() if not tests]
    failed, skipped = count(everything, "failed"), count(everything, "skipped")
    passed = not (failed or skipped or missing)
    verdict = f"{'Passed' if passed else 'Not passed'}: {count(everything, 'passed')} of {len(everything)} tests passed"
    if failed:
        verdict += f", {failed} failed"
    if skipped:
        verdict += f", {skipped} skipped"
    if missing:
        verdict += f". No results for: {', '.join(missing)}"
    about = f"Commit {git('rev-parse', 'HEAD')}, {datetime.now(timezone.utc):%Y-%m-%d %H:%M} UTC"

    summary = [f"## {title}", "", f"**{verdict}**", "", about, "",
               "| Suite | Passed | Failed | Skipped |", "|---|---|---|---|"]
    rows, details = [], []
    for name, tests in results.items():
        numbers = [count(tests, outcome) for outcome in ("passed", "failed", "skipped")]
        summary.append(f"| {SUITES[name]} | " + " | ".join(map(str, numbers)) + " |")
        rows.append(f"<tr><td>{html.escape(SUITES[name])}</td>"
                    + "".join(f'<td class="n">{n}</td>' for n in numbers) + "</tr>")
        lines = []
        for group, test, outcome, seconds, text in tests:
            more = f"<pre>{html.escape(text)}</pre>" if text else ""
            lines.append(f"<tr><td>{html.escape(test)}{more}</td><td>{html.escape(group)}</td>"
                         f'<td class="{outcome}">{outcome}</td><td class="n">{seconds:.2f} s</td></tr>')
        is_open = " open" if numbers[1] or numbers[2] else ""
        details.append(f"<details{is_open}><summary>{html.escape(SUITES[name])} ({len(tests)})</summary>"
                       '<table><tr><th>Test</th><th>Part</th><th>Result</th><th class="n">Time</th></tr>'
                       + "".join(lines) + "</table></details>")

    (folder / "summary.md").write_text("\n".join(summary) + "\n", encoding="utf-8")
    (folder / "index.html").write_text(
        f'<!DOCTYPE html><html lang="en"><head><meta charset="utf-8"><title>{html.escape(title)}</title>'
        '<meta name="viewport" content="width=device-width, initial-scale=1">'
        f"<style>{STYLE}</style></head><body><h1>{html.escape(title)}</h1>"
        f"<p><strong>{html.escape(verdict)}</strong></p><p>{html.escape(about)}</p>"
        '<table><tr><th>Suite</th><th class="n">Passed</th><th class="n">Failed</th><th class="n">Skipped</th></tr>'
        + "".join(rows) + "</table>" + "".join(details) + "</body></html>\n", encoding="utf-8")
    print(verdict)
    return 0 if passed else 1


if __name__ == "__main__":
    sys.exit(main())
