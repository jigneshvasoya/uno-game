# Project guide

Multiplayer UNO web application in Go. These rules apply to every agent.

## Stages

requirements -> design -> code -> build -> test. Each stage reads the approved output of the one before it.

- Only the user sets a requirement or design to `Approved`. Do not start the next stage from a `Draft`.
- If an input is missing, unclear or contradictory, report it. Do not fill the gap with a guess.
- Stay in your own directories. Report problems in another stage's files instead of fixing them there.
- A gap found in a later stage goes back to its stage. A rule the code needs but no approved requirement states (for example a house rule such as a plain Wild cancelling a Wild Draw 4) is added to a requirement and approved before it is coded. Ask the user precise questions: the exact situation, the choices, and what each choice means for play.
- An approved document that changes stays changed only after the user approves it again. Say in the pull request which approved documents it edits and which parts need re-approval.

## Security and review

- `threat-model-agent`, `static-analysis-agent`, `image-scan-agent` and `soc2-agent` keep `security/` current; start at `security/README.md`. They report, and the agent that owns the files fixes.
- Every security-related pull request and issue gets the `SECURITY` label.
- Every finding goes in `security/risk-register.md`. Only the user accepts a risk.
- `review-agent` reviews every pull request that changes code, scripts, Docker files or workflows before the user is asked to merge.
- Never commit a secret or print one in a report. Turn on the gitleaks hook in each clone: `git config core.hooksPath .githooks`.

## IDs and traceability

| Item | ID | Location |
|---|---|---|
| Requirement | `REQ-001` | `requirements/features/REQ-001-short-name.md` |
| Acceptance criterion | `REQ-001-AC1` | inside the requirement |
| Design | `DES-001` | `design/features/DES-001-short-name.md` |
| Decision | `ADR-001` | `design/decisions/ADR-001-short-name.md` |
| Security finding | `SEC-001` | a row in `security/risk-register.md` |
| Threat model | `TM-001` | `security/threat-model/TM-001-short-name.md` |

IDs are never reused. `design/traceability.md` maps each requirement to its design, code and tests; update your columns whenever you change the work they describe. Name the criterion in a comment above each test that covers it.

## Game rules

Rules come from approved requirements, which cite `knowledge-base/`. Do not rely on memory: UNO editions and house rules differ. Summarize external documents and link to them; do not copy them in.

Use the `uno-rules` skill to look up rules and the `uno-card-deck` skill for card artwork and the deck list. Only `kb-agent` changes `knowledge-base/`.

## System

- Go server (Gin) with a React client in `code/web/`, built into the image by a Node stage of `code/docker/Dockerfile` (DES-003).
- PostgreSQL through `pgx`, reached with `DATABASE_URL` ([ADR-006](design/decisions/ADR-006-postgres-storage.md); it superseded SQLite in ADR-001).
- The game runs as a Docker Compose stack of four services: `proxy` (Traefik, HTTPS with a self-signed certificate), `app`, `db` and `backup` (a daily copy of the database) ([ADR-008](design/decisions/ADR-008-https-proxy.md)). A `migrate` step runs before the app: it updates the database as its owner and sets up the limited account `uno_app`, which is all the app gets ([ADR-014](design/decisions/ADR-014-limited-database-account.md)). A new table needs its rights in `appRights` (`internal/store/account.go`). Ports are published on `127.0.0.1` only.
- Diagrams follow `design/diagrams/README.md`: styled Mermaid with the shared theme, and draw.io `.drawio.svg` for the architecture picture.

## The owner's machine

The project owner runs the stack on `jignesh-pc` (Ubuntu, arm64, Docker) from `~/workspace/uno-game`, at `https://localhost:8443`. Tests there use `http://localhost:8080`.

- Go is not installed there. Run Go commands in a throwaway container, for example `docker run --rm --network host -v "$PWD/code:/src" -w /src golang:1.27-alpine go test ./...`, with the same `golang` image as `code/docker/Dockerfile`. Add `-v go-mod-cache:/go/pkg/mod` to keep downloaded modules between runs.
- Its DNS server breaks Go module downloads during image builds. The git-ignored `var/stack/dns-workaround.yaml` pins the hosts; include it with `COMPOSE_FILE=code/docker/compose.yaml:var/stack/dns-workaround.yaml`. If the database image cannot download from `cdn.alpinelinux.org`, pin that host there too. Keep it out of git, and keep the committed compose file free of machine-specific settings.
- Back up the game's database once a day and when a final release is published, not before rebuilds or updates, and keep only the newest three copies in `var/backups/`. The stack's `backup` service makes the daily copy, and the `release` skill has the steps for the other. Deleting the oldest copies beyond three is part of both.

## Pull requests

Follow `.claude/skills/github-pr/SKILL.md` for every pull request. Each one needs an assignee and a label, plus `SECURITY` when it is security-related. Commit as the owner. Never merge without the user's explicit ask, and ask again if a commit lands after they asked.

## Releases

`release-agent` runs releases with `.claude/skills/release/SKILL.md`. Every stage and record must be up to date before the candidate is built. A release is cut only from a release candidate that passed every test and security scan, and only when the user asks for it. Tags are pushed and releases published from `jignesh-pc`, because cloud sessions cannot do either. Each release has the test report and the OWASP report of its commit attached, from the Tests and Security workflows. Every final release ends with the owner's game on `jignesh-pc` updated to it, after the backup.

## Commands

- `scripts/build.sh`: compile to `code/bin/`
- `scripts/run.sh`: run locally (`PORT`, default 8080)
- `scripts/stack.sh [up|rebuild|candidate|status|logs|down]`: the Docker Compose stack (HTTPS proxy, server and PostgreSQL). `build-agent` keeps it running and rebuilds it after final code changes; `test-agent` tests every build.
- `scripts/version.sh [base|next|rc]`: the version number, which goes up on each build. `VERSION` holds the release being worked towards.
- `scripts/release-check.sh`: check that approvals, test results, the risk register and the reports are ready for a release
- `scripts/test.sh [unit|smoke|uat|regression|full]`: run tests (default `full`). With `TEST_REPORTS=DIR` it also saves the results, and `scripts/test-report.py DIR` makes a readable report of them.
- `scripts/security.sh [secrets|staged|code|deps|image|lint|owasp|full]`: run the security scans in Docker (default `full`). `owasp`, also part of `full`, attacks the running stack: only on a throwaway one, with `OWASP_THROWAWAY=yes` and its admin in `UAT_ADMIN_NAME` and `UAT_ADMIN_PASSWORD`, never on the owner's game.

The root `.gitignore` ignores directories named `build/`, `dist/`, `lib/` and `var/`. Do not use those names for files that must be committed.
