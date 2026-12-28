# UNO Game

**A multiplayer UNO game for the browser. One person hosts it, and 2 to 10 players share a live table.**

[![Tests](https://github.com/jigneshvasoya/uno-game/actions/workflows/tests.yml/badge.svg?branch=main)](https://github.com/jigneshvasoya/uno-game/actions/workflows/tests.yml)
[![Security](https://github.com/jigneshvasoya/uno-game/actions/workflows/security.yml/badge.svg?branch=main)](https://github.com/jigneshvasoya/uno-game/actions/workflows/security.yml)
![Go](https://img.shields.io/badge/server-Go-00ADD8?logo=go&logoColor=white)
![React](https://img.shields.io/badge/client-React-4F46E5?logo=react&logoColor=white)
![PostgreSQL](https://img.shields.io/badge/database-PostgreSQL-336791?logo=postgresql&logoColor=white)
![Docker Compose](https://img.shields.io/badge/runs%20on-Docker%20Compose-2496ED?logo=docker&logoColor=white)

![The game table, with a hand of cards and three other players](design/features/screens/table.png)

## Contents

- [Features](#features)
- [Run the game with Docker Compose](#run-the-game-with-docker-compose)
- [Architecture](#architecture)
- [Development](#development)
- [Documentation](#documentation)
- [Security](#security)
- [How the project is built](#how-the-project-is-built)
- [Known limits](#known-limits)
- [License](#license)

## Features

| Feature | What it does |
|---|---|
| **Live play** | Every move reaches all players at once. The table shows which cards you can play, and other players' hands stay hidden. |
| **Full card rules** | Skip, Reverse, Draw 2, Wild and Wild Draw 4, with challenges, UNO calls and scoring. As a house rule, a Wild can cancel a Wild Draw 4. |
| **Pause and resume** | Any player can pause. Hands and turns survive a refresh, a lost connection or a server restart. |
| **Card themes** | Classic, Bold Pop, Retro Comic and Neon Night, which the player who started the game can change at any time. |
| **History and ranking** | Past games with scores and times, and players ranked by games won. |
| **Accounts** | Sign-in with a name and password. An admin accepts each new player. |
| **Admin area** | Manage players, end a stuck game, switch features on or off, and see every admin change. |

<details>
<summary><b>See the card themes and more screens</b></summary>

![Sample cards in the Classic, Bold Pop, Retro Comic and Neon Night themes](knowledge-base/card-deck/themes/themes-preview.png)

| Results | Admin area |
|---|---|
| ![Results of a finished game](design/features/screens/results.png) | ![The list of users in the admin area](design/features/screens/admin-users.png) |

The screens on this page are the approved [screen designs](design/features/DES-002-screens.md).

</details>

## Run the game with Docker Compose

You need [Docker](https://docs.docker.com/get-started/get-docker/) with Compose, plus `git`, `curl` and `openssl`.

1. Get the code and create the settings file:

   ```sh
   git clone https://github.com/jigneshvasoya/uno-game.git
   cd uno-game
   cp code/docker/.env.example code/docker/.env
   ```

2. In `code/docker/.env`, set your own `POSTGRES_PASSWORD`, and an `ADMIN_PASSWORD` of at least 12 characters. Then start the game:

   ```sh
   scripts/stack.sh up
   ```

3. Open <https://localhost:8443>. The certificate is self-signed, so the browser warns until you accept or [trust it](code/docker/README.md#the-certificate).

4. Sign in as `Admin` with that password, which the script has replaced with a hash in the file, and accept new players in the **Admin area**. [Admins](code/README.md#admins) explains how to use another name, add more admins and try the area with sample users.

| To | Run |
|---|---|
| See what is running | `scripts/stack.sh status` |
| Follow the server's logs | `scripts/stack.sh logs` |
| Rebuild after a code change | `scripts/stack.sh rebuild` |
| Stop, keeping the database | `scripts/stack.sh down` |

The [Docker guide](code/docker/README.md) covers the services, settings and backups. If your copy still uses PINs, read [how to update it](code/README.md#updating-from-a-version-with-pins) first.

## Architecture

![System architecture: the browser reaches the Go server through an HTTPS proxy, and the server stores games in PostgreSQL](design/diagrams/system-architecture.drawio.svg)

| Part | Built with | Why |
|---|---|---|
| Server | Go and Gin | [ADR-005](design/decisions/ADR-005-gin-server.md) |
| Web client | React and TypeScript, built with Vite and embedded in the server | [ADR-003](design/decisions/ADR-003-react-client.md) |
| Live updates | Server-sent events | [ADR-002](design/decisions/ADR-002-server-sent-events.md) |
| Database | PostgreSQL | [ADR-006](design/decisions/ADR-006-postgres-storage.md) |
| HTTPS proxy | Traefik | [ADR-008](design/decisions/ADR-008-https-proxy.md) |

[DES-001](design/architecture/DES-001-system-architecture.md) describes the whole system, and the [API reference](design/api.md) lists every route.

## Development

Working without Docker needs Go (the version in the [`Dockerfile`](code/docker/Dockerfile)), Node for the client, and a PostgreSQL database.

| Command | Purpose |
|---|---|
| `scripts/build.sh` | Compile the server to `code/bin/`, with the client when `npm` is available |
| `scripts/run.sh` | Run the server locally. Needs `DATABASE_URL`. |
| `scripts/test.sh [suite]` | Run the `unit`, `smoke`, `uat` or `regression` tests, or all of them |
| `scripts/security.sh [suite]` | Run the security scans in Docker |

The [Tests workflow](.github/workflows/tests.yml) runs every suite on each pull request and on `main`. Its report is kept with the run for 90 days, and each release from 1.0.2 on has the report of its own code attached.

The [scripts guide](scripts/README.md) lists every script and option, the [code guide](code/README.md#configuration) the server's settings, and the [test guide](code/tests/README.md) what each suite needs.

### Repository layout

| Directory | Holds |
|---|---|
| [`code/`](code/README.md) | Go server, React client, Docker files and tests |
| [`design/`](design/README.md) | Designs, decisions, diagrams and traceability |
| [`requirements/`](requirements/README.md) | Raw asks and the requirements made from them |
| [`knowledge-base/`](knowledge-base/README.md) | UNO rule sources, notes and the reference card deck |
| [`scripts/`](scripts/README.md) | Build, run, test, scan and release scripts |
| [`security/`](security/README.md) | Threat model, scan reports, risk register and SOC 2 records |
| [`.claude/`](.claude/) | The agents and skills that work on the project |
| [`.github/workflows/`](.github/workflows/), [`.githooks/`](.githooks/) | The Tests and Security workflows, and the commit hook that finds secrets |

## Documentation

| To learn about | Read |
|---|---|
| What the game must do | [Requirements index](requirements/README.md#index) |
| How it is designed, and why | [Design index](design/README.md#index) |
| Every route of the server | [API reference](design/api.md) |
| Which code and tests cover each requirement | [Traceability](design/traceability.md) |
| The rules of UNO and their sources | [Knowledge base](knowledge-base/README.md) |
| The card artwork and themes | [Card deck](knowledge-base/card-deck/README.md) |

## Security

The [Security workflow](.github/workflows/security.yml) scans every pull request for secrets, code flaws, known flaws in packages and Docker images, and the [OWASP Top 10](security/README.md#scan-for-the-owasp-top-10). Open findings are in the [risk register](security/risk-register.md), and the [security guide](security/README.md) explains the scans, the threat model and the SOC 2 records.

Before your first commit, turn on the hook that stops secrets from being committed:

```sh
git config core.hooksPath .githooks
```

## How the project is built

Claude agents do the work in five stages: requirements, design, code, build and test. Each stage starts only from output that the project owner has approved.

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

To add a feature:

1. Describe it in a file in [`requirements/inbox/`](requirements/inbox/README.md).
2. Ask each agent to do its stage, for example `Use the requirements-agent to process requirements/inbox/my-ask.md`.
3. Review and approve the result before the next stage starts.

<details>
<summary><b>See all the agents</b></summary>

| Agent | Does |
|---|---|
| [`requirements-agent`](.claude/agents/requirements-agent.md) | Turns asks into testable requirements |
| [`design-agent`](.claude/agents/design-agent.md) | Writes designs, decisions and diagrams |
| [`development-agent`](.claude/agents/development-agent.md) | Writes the code and its tests |
| [`build-agent`](.claude/agents/build-agent.md) | Builds the images and keeps the stack and scripts working |
| [`test-agent`](.claude/agents/test-agent.md) | Tests every build against the requirements |
| [`kb-agent`](.claude/agents/kb-agent.md) | Maintains the knowledge base and card deck |
| [`review-agent`](.claude/agents/review-agent.md) | Reviews code, script, Docker and workflow changes before they merge |
| [`threat-model-agent`](.claude/agents/threat-model-agent.md) | Models how the design and code could be attacked |
| [`static-analysis-agent`](.claude/agents/static-analysis-agent.md) | Scans the code, packages and git history |
| [`image-scan-agent`](.claude/agents/image-scan-agent.md) | Scans the Docker images and settings |
| [`soc2-agent`](.claude/agents/soc2-agent.md) | Checks controls and evidence against the SOC 2 criteria |
| [`release-agent`](.claude/agents/release-agent.md) | Checks every record, then cuts the release |

</details>

[`CLAUDE.md`](CLAUDE.md) holds the rules every agent follows. Pull requests follow the [`github-pr` skill](.claude/skills/github-pr/SKILL.md), releases follow the [`release` skill](.claude/skills/release/SKILL.md), and only the owner decides when to merge.

## Known limits

- Only the computer that runs the game can open it. Playing from other devices needs the changes listed in the [Docker guide](code/docker/README.md#who-can-reach-the-game).
- There is one table, so one game at a time.
- Backups are not automatic.

## License

The game is free software under the [GNU Affero General Public License, version 3](LICENSE) (`AGPL-3.0-only`). You may use, change and share it. If you share a changed version, or let others play one over a network, you must offer them its source code under the same license.

These parts come from others and keep their own licenses:

| Part | License |
|---|---|
| Fredoka font, also used for the digits on the cards | [SIL Open Font License 1.1](code/web/public/fonts/fredoka-LICENSE.txt) |
| [Word and password lists](code/internal/password/README.md) | MIT |
| React and the Go modules built into the game, listed in [`package.json`](code/web/package.json) and [`go.mod`](code/go.mod) | Their own open-source licenses |

---

UNO is a trademark of Mattel. This is an unofficial project, not affiliated with or endorsed by Mattel, and its card artwork is original.
