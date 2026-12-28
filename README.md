# uno-game

A multiplayer UNO game for the web: a Go server (Gin) with a React client, storing games in PostgreSQL and running as a Docker Compose stack.

![The game table](design/features/screens/table.png)

## Contents

- [Run the game with Docker Compose](#run-the-game-with-docker-compose)
- [Repository layout](#repository-layout)
- [Requirements](#requirements)
- [Design](#design)
- [Code](#code)
- [Build, run and test scripts](#build-run-and-test-scripts)
- [Security](#security)
- [Knowledge base](#knowledge-base)
- [Agents and workflow](#agents-and-workflow)

## Run the game with Docker Compose

The stack in [`code/docker/`](code/docker/) has three services: `proxy`, which adds HTTPS, `app`, the server with the client built in, and `db`, PostgreSQL. From the repository root, copy the settings file, set `POSTGRES_PASSWORD`, and start it:

```sh
cp code/docker/.env.example code/docker/.env
scripts/stack.sh up
```

Open <https://localhost:8443>. The certificate is self-signed, so the browser warns until you accept or [trust it](code/docker/README.md#the-certificate). Only the computer that runs the game can open it. New players wait until an admin accepts them, so sign up first and then [make yourself an admin](code/README.md#admins). [`scripts/stack.sh`](scripts/README.md) also has `rebuild`, `status`, `logs` and `down`. See the [Docker README](code/docker/README.md) for the services, settings, building the image alone and backups.

## Repository layout

| Directory | Holds | Owning agent |
|---|---|---|
| [`requirements/`](requirements/README.md) | Raw asks and structured feature requirements | `requirements-agent` |
| [`design/`](design/README.md) | Designs, decision records, diagrams, traceability | `design-agent` |
| [`code/`](code/README.md) | Go server, React client, Docker files and tests | `development-agent`, `build-agent`, `test-agent` |
| [`scripts/`](scripts/README.md) | Build, run, stack, test and security scan scripts | `build-agent` |
| [`.github/workflows/`](.github/workflows/), [`.githooks/`](.githooks/) | The Security workflow and the gitleaks commit hook | `build-agent` |
| [`security/`](security/README.md) | Threat model, scan reports, SOC 2 records, risk register | `threat-model-agent`, `static-analysis-agent`, `image-scan-agent`, `soc2-agent` |
| [`knowledge-base/`](knowledge-base/README.md) | UNO rule sources, notes and the reference card deck | `kb-agent` |
| [`.claude/agents/`](.claude/agents/) | Agent definitions | project owner |
| [`.claude/skills/`](.claude/skills/) | Skills the agents use | `kb-agent` for knowledge-base skills, otherwise project owner |

[`CLAUDE.md`](CLAUDE.md) holds the rules every agent follows.

## Requirements

Each feature is a requirement `REQ-nnn` with numbered acceptance criteria, citing the knowledge base for game rules. Raw asks go in [`requirements/inbox/`](requirements/inbox/) and become files in [`requirements/features/`](requirements/features/). Thirteen requirements are approved, from joining and playing a game to history, ranking, card themes, sign-up approval, the admin area and feature flags. The [requirements index](requirements/README.md#index) lists them with their status.

## Design

[DES-001](design/architecture/DES-001-system-architecture.md) describes the system architecture, and feature designs cover the [screens](design/features/DES-002-screens.md), the [web client](design/features/DES-003-web-client.md) and [card themes](design/features/DES-004-card-themes.md). Decision records in [`design/decisions/`](design/decisions/README.md) explain choices such as Gin, React, server-sent events and PostgreSQL. The [API list](design/api.md) names every route of the server. [Traceability](design/traceability.md) maps every acceptance criterion to its design, code and tests, and the [diagrams guide](design/diagrams/README.md) sets how diagrams are drawn. Start at the [design index](design/README.md).

## Code

| Path | Purpose |
|---|---|
| [`code/cmd/server/`](code/cmd/server/) | Program entry point |
| [`code/internal/`](code/internal/) | `server` (HTTP and event stream), `store` (PostgreSQL and migrations), `game` (rules engine), `table` (the site's one game), `theme` (card themes) |
| [`code/web/`](code/web/README.md) | React and TypeScript client, built with Vite and embedded in the server |
| [`code/docker/`](code/docker/README.md) | Dockerfile and Compose stack |
| [`code/tests/`](code/tests/README.md) | Smoke, UAT and regression suites; unit tests sit beside the source |

The [code README](code/README.md) lists the configuration variables, such as `PORT` and `DATABASE_URL`.

## Build, run and test scripts

| Script | Purpose |
|---|---|
| `scripts/build.sh` | Compile the server to `code/bin/`, embedding the client when `npm` is available |
| `scripts/run.sh` | Run the server locally (`PORT`, default 8080; `DATABASE_URL` required) |
| `scripts/stack.sh [up\|rebuild\|candidate\|status\|logs\|down]` | Manage the Docker Compose stack |
| `scripts/version.sh [base\|next\|rc]` | Work out the version number, which goes up on each build |
| `scripts/release-check.sh` | Check that the project's records are ready for a release |
| `scripts/test.sh [unit\|smoke\|uat\|regression\|full]` | Run tests (default `full`). Set `TEST_DATABASE_URL` to include the store tests. |
| `scripts/security.sh [secrets\|staged\|code\|deps\|image\|lint\|full]` | Run the security scans in Docker (default `full`) |

Running without Docker needs Go (the version in [`code/docker/Dockerfile`](code/docker/Dockerfile)), Node for the client, and a PostgreSQL database. See the [scripts README](scripts/README.md) and the [tests README](code/tests/README.md).

## Security

[`security/`](security/README.md) holds the threat model, the latest scan reports, the SOC 2 control matrix and the [risk register](security/risk-register.md) of open findings. `scripts/security.sh` runs the scanners (gitleaks, golangci-lint with gosec, Semgrep, govulncheck, Trivy, hadolint), and the [Security workflow](.github/workflows/security.yml) runs them on every pull request. Turn on the hook that stops secrets from being committed once in each clone:

```sh
git config core.hooksPath .githooks
```

## Knowledge base

UNO editions and house rules differ, so the game's rules come from cited sources rather than memory. [`knowledge-base/`](knowledge-base/README.md) indexes external rule sheets in [`links.md`](knowledge-base/links.md), keeps our own summaries in [`notes/`](knowledge-base/notes/README.md), and holds the original [reference card deck](knowledge-base/card-deck/README.md) with its themes and generator. Agents read it through the `uno-rules` and `uno-card-deck` skills.

## Agents and workflow

Work moves through five stages, each done by an agent in [`.claude/agents/`](.claude/agents/) and each starting only from the approved output of the one before.

```mermaid
%%{init: {"theme": "base", "themeVariables": {"fontFamily": "Segoe UI, Helvetica, Arial, sans-serif", "fontSize": "14px", "primaryColor": "#EEF2FF", "primaryBorderColor": "#4F46E5", "primaryTextColor": "#1E293B", "secondaryColor": "#F1F5F9", "tertiaryColor": "#F8FAFC", "lineColor": "#64748B", "textColor": "#64748B", "clusterBkg": "#F8FAFC", "clusterBorder": "#94A3B8", "edgeLabelBackground": "#FFFFFF", "noteBkgColor": "#FFF7E6", "noteBorderColor": "#F59E0B", "noteTextColor": "#1E293B", "actorBkg": "#EEF2FF", "actorBorder": "#4F46E5", "actorTextColor": "#1E293B", "actorLineColor": "#94A3B8", "signalColor": "#64748B", "signalTextColor": "#64748B", "sequenceNumberColor": "#FFFFFF"}}}%%
flowchart LR
  ask[/Raw ask/] --> R[requirements-agent] --> D[design-agent] --> C[development-agent] --> B[build-agent] --> T[test-agent]
  K[kb-agent] --> KB[(knowledge-base)]
  KB --> R
  KB --> D
  KB --> C
  T -. defects .-> C
  T -. gaps .-> R
  T --> V[review-agent] --> M[/Owner merges/]
  SA[threat-model, static-analysis,<br>image-scan and soc2 agents] --> SEC[(security)]
  SEC --> V
  V -. blocking findings .-> C

  classDef input fill:#FFF7E6,stroke:#F59E0B,stroke-width:1.5px,color:#78350F
  classDef agent fill:#EEF2FF,stroke:#4F46E5,stroke-width:1.5px,color:#1E293B
  classDef kb fill:#ECFDF5,stroke:#059669,stroke-width:1.5px,color:#064E3B
  class ask,M input
  class R,D,C,B,T,V,SA agent
  class K,KB,SEC kb
```

1. Put a raw ask in `requirements/inbox/`.
2. Have each agent do its stage, for example `Use the requirements-agent to process requirements/inbox/my-ask.md`.
3. Review and approve the result before starting the next stage. Only the project owner approves.

Six more agents check the work without changing it:

| Agent | Checks |
|---|---|
| `threat-model-agent` | How the design and code could be attacked |
| `static-analysis-agent` | Code, packages and git history, for flaws and secrets |
| `image-scan-agent` | Docker images, Dockerfile and Compose settings |
| `soc2-agent` | Controls and evidence against the SOC 2 criteria |
| `release-agent` | Every stage and record before a release, which it then cuts with the [`release` skill](.claude/skills/release/SKILL.md) |
| `review-agent` | Each change before it merges: tests, scans and code practice |

Pull requests follow the [`github-pr` skill](.claude/skills/github-pr/SKILL.md): each one needs passing tests and security scans, a `review-agent` review when it changes code, scripts, Docker files or workflows, an assignee and a label. Security-related ones also get the `SECURITY` label. Each is merged only on the owner's ask.
