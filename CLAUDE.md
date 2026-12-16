# Project guide

Multiplayer UNO web application in Go. These rules apply to every agent.

## Stages

requirements -> design -> code -> build -> test. Each stage reads the approved output of the one before it.

- Only the user sets a requirement or design to `Approved`. Do not start the next stage from a `Draft`.
- If an input is missing, unclear or contradictory, report it. Do not fill the gap with a guess.
- Stay in your own directories. Report problems in another stage's files instead of fixing them there.

## IDs and traceability

| Item | ID | Location |
|---|---|---|
| Requirement | `REQ-001` | `requirements/features/REQ-001-short-name.md` |
| Acceptance criterion | `REQ-001-AC1` | inside the requirement |
| Design | `DES-001` | `design/features/DES-001-short-name.md` |
| Decision | `ADR-001` | `design/decisions/ADR-001-short-name.md` |

IDs are never reused. `design/traceability.md` maps each requirement to its design, code and tests; update your columns whenever you change the work they describe. Name the criterion in a comment above each test that covers it.

## Game rules

Rules come from approved requirements, which cite `knowledge-base/`. Do not rely on memory: UNO editions and house rules differ. Summarize external documents and link to them; do not copy them in.

Use the `uno-rules` skill to look up rules and the `uno-card-deck` skill for card artwork and the deck list. Only `kb-agent` changes `knowledge-base/`.

## Pull requests

Follow `.claude/skills/github-pr/SKILL.md` for every pull request. Each one needs an assignee and a label.

## Commands

- `scripts/build.sh`: compile to `code/bin/`
- `scripts/run.sh`: run locally (`PORT`, default 8080)
- `scripts/stack.sh [up|rebuild|status|logs|down]`: the Docker Compose stack (server and PostgreSQL). `build-agent` keeps it running and rebuilds it after final code changes; `test-agent` tests every build.
- `scripts/test.sh [unit|smoke|uat|regression|full]`: run tests (default `full`)

The root `.gitignore` ignores directories named `build/`, `dist/`, `lib/` and `var/`. Do not use those names for files that must be committed.
