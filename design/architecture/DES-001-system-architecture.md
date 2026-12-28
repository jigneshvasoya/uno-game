# DES-001: System architecture

- **Status:** Approved by the project owner, 2026-12-16, including the Wild cancel changes, and 2026-12-28 for the HTTPS proxy ([Deployment](#deployment), [Security](#security) and the architecture picture); accounts, passwords and admin changes approved [2026-12-28](../../requirements/inbox/2026-12-28-admin-design-approval.md); the `proxy` and `db` images in [Deployment](#deployment) approved 2026-12-28 with [PR 28](https://github.com/jigneshvasoya/uno-game/pull/28); the first admin from `.env` approved [2026-12-28](../../requirements/inbox/2026-12-28-admin-from-env-corrections-approval.md); the limits, the security log and the 4 hours in [Security](#security), and the daily copies in [Deployment](#deployment), approved [2026-12-28](../../requirements/inbox/2026-12-28-medium-findings-approval.md); browser rules in [Security](#security), and the `migrate` service, database accounts and container limits in [Deployment](#deployment), approved [2026-12-28](../../requirements/inbox/2026-12-28-low-findings-approval.md)
- **Requirements:** REQ-001 to REQ-009 and REQ-011 to REQ-013; REQ-010 is in [DES-004](../features/DES-004-card-themes.md)
- **Decisions:** [ADR-006](../decisions/ADR-006-postgres-storage.md) (replaces [ADR-001](../decisions/ADR-001-sqlite-storage.md)), [ADR-002](../decisions/ADR-002-server-sent-events.md), [ADR-003](../decisions/ADR-003-react-client.md), [ADR-009](../decisions/ADR-009-name-and-password.md) (replaces [ADR-004](../decisions/ADR-004-name-and-pin.md)), [ADR-005](../decisions/ADR-005-gin-server.md), [ADR-008](../decisions/ADR-008-https-proxy.md), [ADR-014](../decisions/ADR-014-limited-database-account.md)

## Overview

One Go program serves the React client, runs the game and stores the results in PostgreSQL. Docker Compose starts both together, with a proxy that adds HTTPS. The whole site has one game at a time. Players sign in with a name and password and, once an admin has accepted them, join before the game starts, and can pause and resume it. Every move is saved, so neither a refresh nor a server restart loses the game.

The card rules follow Mattel 42001pr. The points that sheet leaves open are kept apart from everything else as settings.

## Components

![System architecture: inside the Docker Compose stack, the browser reaches the Go server through an HTTPS proxy; internal/server, internal/table, internal/game and internal/store run in the app container and store talks to PostgreSQL](../diagrams/system-architecture.drawio.svg)

<sub>Edit [`system-architecture.drawio.svg`](../diagrams/system-architecture.drawio.svg) in draw.io; see [Diagrams](../diagrams/README.md).</sub>

| Component | Responsibility |
|---|---|
| `internal/game` | Deck, legal moves, card effects, scoring. No HTTP, clock or storage; takes its random source as input. |
| `internal/table` | Who has joined, starting, pausing, resuming, connections and times. Applies one action at a time and builds each player's view. |
| `internal/store` | The only package that uses the database. Connects with `pgx` using `DATABASE_URL`, and applies the embedded migrations at start-up. |
| `internal/server` | Gin routes, sign-in, input checks, rate limits and event streams. |
| `web` | React client, built with Vite and embedded in the Go program. |

### Building the client

- Vite writes to `code/web/dist/`, which Git ignores. Build the client before the Go program for a release.
- A `client` build tag embeds that folder. Without the tag, Go builds and tests run with no client, so they do not need Node.
- During development, Vite serves the client and passes `/api` to Go.
- Do not name a source folder `lib/`: the root `.gitignore` would leave it out.
- Card images are generated into `code/web/public/cards/` with the `uno-card-deck` skill.

## Game states

```mermaid
%%{init: {"theme": "base", "themeVariables": {"fontFamily": "Segoe UI, Helvetica, Arial, sans-serif", "fontSize": "14px", "primaryColor": "#EEF2FF", "primaryBorderColor": "#4F46E5", "primaryTextColor": "#1E293B", "secondaryColor": "#F1F5F9", "tertiaryColor": "#F8FAFC", "lineColor": "#64748B", "textColor": "#64748B", "clusterBkg": "#F8FAFC", "clusterBorder": "#94A3B8", "edgeLabelBackground": "#FFFFFF", "noteBkgColor": "#FFF7E6", "noteBorderColor": "#F59E0B", "noteTextColor": "#1E293B", "actorBkg": "#EEF2FF", "actorBorder": "#4F46E5", "actorTextColor": "#1E293B", "actorLineColor": "#94A3B8", "signalColor": "#64748B", "signalTextColor": "#64748B", "sequenceNumberColor": "#FFFFFF"}}}%%
stateDiagram-v2
  [*] --> Waiting
  Waiting --> Playing: first player starts, 2 to 10 joined
  Playing --> Paused: a player pauses, leaves or is gone 60 s
  Paused --> Playing: starter resumes, everyone connected
  Playing --> Finished: a player plays their last card
  Paused --> Abandoned: starter or admin ends it, or 24 hours pass
  Playing --> Abandoned: admin ends it
  Finished --> Waiting: result saved
  Abandoned --> Waiting: nothing saved to history

  classDef waiting fill:#EEF2FF,stroke:#4F46E5,stroke-width:1.5px,color:#1E293B
  classDef playing fill:#ECFDF5,stroke:#059669,stroke-width:1.5px,color:#064E3B
  classDef paused fill:#FFF7E6,stroke:#F59E0B,stroke-width:1.5px,color:#78350F
  classDef finished fill:#E0F2FE,stroke:#0284C7,stroke-width:1.5px,color:#0C4A6E
  classDef abandoned fill:#FEF2F2,stroke:#DC2626,stroke-width:1.5px,color:#7F1D1D
  class Waiting waiting
  class Playing playing
  class Paused paused
  class Finished finished
  class Abandoned abandoned
```

- A lock means that only one action changes the game at a time. `version` goes up with every change.
- The game engine is one function: current state and action in, new state or error out.
- A player who is disconnected for 60 seconds while waiting is removed. If they were first, the next player to have joined can start the game.
- Cards use the IDs from `deck.json`. Two copies of a card are interchangeable, so copies need no IDs of their own.

### Time

The server counts playing time only while the state is Playing. When the server loads a saved game, playing time continues from the last saved move. A player's time to UNO is saved when they first hold one card, and never replaced. The winner's finishing time is the playing time when the game ends.

### Rules kept as settings

REQ-009 has the rules taken from Mattel 42001pr. That sheet leaves these points open, and the project owner settled them.

| Setting | Value |
|---|---|
| Wild turned up to start | First player chooses the color |
| First player's turn after a starting Draw 2 | Missed |
| Starting Reverse with two players | Treated as a Skip |
| After a successful Wild Draw 4 challenge | The color stays, and the challenger takes a normal turn |
| No cards left to draw | Draw what is available, then play moves on |
| Choosing the dealer | Random |

The project owner also added one house rule: a plain Wild cancels any Wild Draw 4 (REQ-009-AC29 to AC31). Nobody draws, and the player of the Wild chooses the color. A Wild Draw 4 played as a last card cannot be challenged, only cancelled or drawn.

## Data

```mermaid
%%{init: {"theme": "base", "themeVariables": {"fontFamily": "Segoe UI, Helvetica, Arial, sans-serif", "fontSize": "14px", "primaryColor": "#EEF2FF", "primaryBorderColor": "#4F46E5", "primaryTextColor": "#1E293B", "secondaryColor": "#F1F5F9", "tertiaryColor": "#F8FAFC", "lineColor": "#64748B", "textColor": "#64748B", "clusterBkg": "#F8FAFC", "clusterBorder": "#94A3B8", "edgeLabelBackground": "#FFFFFF", "noteBkgColor": "#FFF7E6", "noteBorderColor": "#F59E0B", "noteTextColor": "#1E293B", "actorBkg": "#EEF2FF", "actorBorder": "#4F46E5", "actorTextColor": "#1E293B", "actorLineColor": "#94A3B8", "signalColor": "#64748B", "signalTextColor": "#64748B", "sequenceNumberColor": "#FFFFFF"}}}%%
erDiagram
  PLAYER ||--o{ SESSION : has
  PLAYER ||--o{ RESULT : earns
  GAME ||--|{ RESULT : has
  PLAYER {
    bigint id
    text name "unique, ignoring case"
    text password_hash
  }
  SESSION {
    text token_hash
    bigint player_id
    timestamptz expires_at
  }
  GAME {
    bigint id
    timestamptz started_at
    timestamptz ended_at
    bigint played_ms
  }
  RESULT {
    bigint game_id
    bigint player_id
    boolean won
    int score
    int cards_left
    bigint uno_ms "null if not reached"
    bigint finish_ms "null if not reached"
  }
  CURRENT_GAME {
    int id "always 1"
    bigint version
    jsonb state
  }
```

- `CURRENT_GAME` holds the whole game in progress. It is saved before the players are told about a move.
- When a game finishes, its results are added and `CURRENT_GAME` is cleared in one transaction.
- Ranking and player summaries are calculated from `RESULT`, so they cannot drift from the history.
- IDs are `bigint` identity columns. Times are `timestamptz`, stored in UTC. A unique index on `lower(name)` keeps names unique ignoring case.
- The schema is created and changed by numbered SQL migrations embedded in the program, applied at start-up and recorded in `schema_migrations`. A released migration is never edited.
- The database keeps its files on a Docker volume. Back it up with `pg_dump`.

## Interfaces

Requests and responses use JSON. A session cookie identifies the player.

### Anyone

| Method and path | Purpose |
|---|---|
| `POST /api/players` | Sign up: `{name, password}`. The player waits for an admin (DES-005). |
| `POST /api/session` | Sign in: `{name, password}`. Never creates a player. |
| `DELETE /api/session` | Sign out |
| `GET /api/events` | Stream of table views. Anyone without a seat gets only the state, the number of players and their names. While public history is off, only accepted players get the names (DES-006). |
| `GET /api/games` | Finished games, newest first, 20 at a time |
| `GET /api/games/{id}` | One finished game with every player's result |
| `GET /api/players/{id}` | A player's summary and games |
| `GET /api/ranking` | All players with finished games, in order |
| `GET /healthz` | Health check (exists). 200 when the server can reach the database, otherwise 503. Running the binary with `-healthcheck` calls it on `localhost:PORT` and exits 0 on 200, 1 otherwise. |

### Signed-in players an admin has accepted

| Method and path | Purpose |
|---|---|
| `POST /api/game/join` | Join while waiting |
| `POST /api/game/leave` | Leave. During a game, this pauses it and keeps the seat. |
| `POST /api/game/start` | Start (first player only) |
| `POST /api/game/pause` | Pause (any player) |
| `POST /api/game/resume` | Resume (the player who started, with everyone connected) |
| `POST /api/game/end` | End a paused game without a winner (the player who started) |
| `POST /api/game/actions` | Take a game action |

### Accounts and admins

Choosing a password and the account states are in [DES-005](../features/DES-005-accounts-and-approval.md). The `/api/admin` routes are in [DES-006](../features/DES-006-admin-area-and-features.md).

### Actions

| `type` | Extra fields | When |
|---|---|---|
| `play` | `card`, and `color` for wild cards | Your turn; or a Wild, to cancel a Wild Draw 4 you must answer |
| `draw` |  | Your turn |
| `pass` |  | After drawing a playable card |
| `challenge`, `accept` |  | You must answer a Wild Draw 4 |
| `choose-color` | `color` | You take the first turn and a Wild was turned up |
| `call-uno` |  | Before playing your second-to-last card, or after it until someone catches you |
| `catch` | `player` | That player missed the call |

All but `call-uno` and `catch` also send the `version` the player saw, so a double click cannot act twice. Other players may act at the same moment as those two, so the server judges them in the order they arrive.

### Table view

Every change sends each player a complete view. After a refresh, one message is enough to restore the table.

```json
{
  "version": 42,
  "state": "playing",
  "you": { "id": 1, "hand": ["red-2", "wild"], "playable": ["red-2", "wild"],
           "canCallUno": true, "risksChallenge": true },
  "players": [
    { "id": 1, "name": "Maya", "cards": 2, "connected": true },
    { "id": 2, "name": "Arjun", "cards": 5, "connected": true }
  ],
  "starter": 1,
  "turn": 1,
  "direction": 1,
  "discard": "red-7",
  "color": "red",
  "drawPile": 61,
  "waitingFor": "play",
  "catchable": null,
  "revealed": null,
  "pausedBy": null,
  "lastGame": 118,
  "playedMs": 480000
}
```

| Field | Meaning |
|---|---|
| `playerCount` | How many players are at the table. Sent only to people without a seat, whose `players` list may be empty. |
| `waitingFor` | `play`, `drawn` (play or keep the drawn card), `challenge` (answer a Wild Draw 4: challenge, accept, or cancel it with a Wild) or `color` (choose for a starting Wild) |
| `risksChallenge` | You hold a card of the color in play, so a Wild Draw 4 could be challenged successfully. Sent only to you. |
| `catchable` | The player who has one card and has not called UNO, if any |
| `revealed` | After a challenge, the other player and their cards. Sent only to the challenger, until the next action. |
| `pausedBy` | Who paused the game, or whose connection was lost |
| `lastGame` | The newest finished game. When a game ends, the client opens its results. If the game ended and this did not change, there was no winner. |

### Errors

The body is `{"error": "code", "message": "text for the player"}`.

| Status | Codes |
|---|---|
| 400 | `invalid_request`, `invalid_name`, `weak_password` |
| 401 | `no_session`, `wrong_password` |
| 403 | `not_starter`, `not_in_game` |
| 404 | `not_found`, `unknown_name` (the client then offers to create the player) |
| 409 | `name_taken`, `game_started`, `game_full`, `not_enough_players`, `not_your_turn`, `illegal_move`, `stale_version`, `game_paused`, `players_missing` |
| 429 | `too_many_attempts`, `too_many_sign_ups`, `too_many_streams` |

## Flow

```mermaid
%%{init: {"theme": "base", "themeVariables": {"fontFamily": "Segoe UI, Helvetica, Arial, sans-serif", "fontSize": "14px", "primaryColor": "#EEF2FF", "primaryBorderColor": "#4F46E5", "primaryTextColor": "#1E293B", "secondaryColor": "#F1F5F9", "tertiaryColor": "#F8FAFC", "lineColor": "#64748B", "textColor": "#64748B", "clusterBkg": "#F8FAFC", "clusterBorder": "#94A3B8", "edgeLabelBackground": "#FFFFFF", "noteBkgColor": "#FFF7E6", "noteBorderColor": "#F59E0B", "noteTextColor": "#1E293B", "actorBkg": "#EEF2FF", "actorBorder": "#4F46E5", "actorTextColor": "#1E293B", "actorLineColor": "#94A3B8", "signalColor": "#64748B", "signalTextColor": "#64748B", "sequenceNumberColor": "#FFFFFF"}}}%%
sequenceDiagram
  autonumber
  participant M as Maya
  participant S as Server
  participant D as Database
  participant A as Arjun
  rect rgb(238, 242, 255)
    M->>S: play red-7, version 5
    S->>S: check the move
    S->>D: save the game, version 6
    S-->>M: 204, then Maya's view
    S-->>A: Arjun's view
  end
  rect rgb(255, 247, 230)
    A->>S: pause
    S->>D: save as paused
    S-->>M: view: paused by Arjun
  end
  Note over M,A: browsers close, or the server restarts
  rect rgb(236, 253, 245)
    M->>S: open events
    S-->>M: view: paused, waiting for Arjun
    A->>S: open events
    S-->>M: view: everyone is here
    M->>S: resume
    S-->>A: view: playing, same turn and cards
  end
```

## Failure handling

| Situation | Handling |
|---|---|
| Refresh or brief loss of connection | The browser reconnects and gets the current view. Others keep playing. |
| Gone for 60 seconds | The game pauses |
| Server restarts | The game is loaded as paused, with no moves lost |
| Saving fails | The move is refused and the game stays as it was |
| Database not reachable at start-up | The server retries for 30 seconds, then exits with an error so that Compose restarts it |
| Database lost while running | Moves are refused as above, and `/healthz` reports 503 until it returns |
| Paused for 24 hours | The game ends without a winner and is left out of the history |

## Security

- **Hidden cards:** views are built per player and never contain another hand or the draw pile's contents. The only exception is `revealed`, which shows one hand to a challenger. A test must check this for every action.
- **Shuffling:** uses `crypto/rand` in production and a fixed source in tests.
- **Passwords:** at least 8 characters, or 12 for an admin, stored as Argon2id hashes. After 5 wrong attempts, a name is locked for 15 minutes; for an admin's name, only for the address the attempts came from ([ADR-011](../decisions/ADR-011-admin-sign-in-lock.md)). Attempts are also limited by network address. Details, and the move from PINs, are in [DES-005](../features/DES-005-accounts-and-approval.md).
- **Forgotten passwords:** an admin resets one in the admin area ([DES-006](../features/DES-006-admin-area-and-features.md)). An admin's own is changed on the server computer.
- **Admins:** made only on the server computer: the first from `code/docker/.env` when the server starts, others with a command ([ADR-012](../decisions/ADR-012-admin-from-env.md)). The admin area asks for the password again and closes after 30 minutes without use, and 4 hours after it was opened.
- **Sessions:** a random 128-bit token in an `HttpOnly`, `SameSite=Lax` cookie, also `Secure` over HTTPS, which the proxy reports in `X-Forwarded-Proto`. Only its hash is stored. It lasts 90 days, and is replaced when the player changes their password.
- **Floods:** sign-ups, open event streams and slow connections are limited; see [DES-005](../features/DES-005-accounts-and-approval.md#limits-against-floods).
- **Security log:** sign-ups, sign-ins, wrong passwords, locks and games are kept in the database for 90 days, for admins only ([DES-006](../features/DES-006-admin-area-and-features.md#security-log)).
- **Input:** request bodies are limited to 4 KB and names to 20 characters. Names are shown only as text. Changes from other sites are refused by checking `Origin`.
- **Browser rules:** every answer carries the headers below, as a second line of defense if a script ever gets into a page.

  | Header | Effect |
  |---|---|
  | `Content-Security-Policy` | Scripts, styles, images, fonts and requests only from the game itself, nothing written inside the page, and no other site may show the game in a frame |
  | `X-Frame-Options: DENY` | The same for frames, for older browsers |
  | `X-Content-Type-Options: nosniff` | A file is only what the server says it is |
  | `Referrer-Policy: no-referrer` | Other sites do not learn the game's addresses |
  | `Cross-Origin-Opener-Policy`, `Cross-Origin-Resource-Policy: same-origin` | Other sites cannot reach into the game's window or load its files |
  | `Permissions-Policy` | No camera, microphone, location or payment |
  | `Strict-Transport-Security`, one year | The browser keeps to HTTPS. Sent only over HTTPS and never for `localhost` or a bare address: there it would also force HTTPS on the plain port 8080 and on every other program of the computer. |

- **HTTPS:** players use the proxy's HTTPS address. The proxy and the app's own port listen on `127.0.0.1`, so nothing outside the computer can reach the game.
- **Player addresses:** the app believes forwarding headers only from the proxy's fixed address, so the limit on wrong passwords counts each player's own address. While the game is on one computer, that is a single address.
- **Proxy:** runs without root, without Linux capabilities and on a read-only file system. It shares a network with `app` and cannot reach `db`.
- **Database:** reachable only inside the Compose network, never published on a host port. The app signs in with an account that can read and write the game's rows but not change tables, accounts or old log entries ([ADR-014](../decisions/ADR-014-limited-database-account.md)). The passwords come from an `.env` file that Git ignores, and are never built into an image.

## Testing

| Suite | Covers |
|---|---|
| Unit | Every rule and setting with a fixed shuffle; actions at the same moment; React components. Packages above the store use an in-memory store. |
| Store | Saving and loading a game, results, migrations, against a real PostgreSQL named by `TEST_DATABASE_URL` |
| Smoke | Health, home page, signing in, against the Compose stack |
| UAT | Each acceptance criterion in a real browser with several players |
| Regression | Each fixed defect |

## Requirements coverage

[Traceability](../traceability.md) lists every criterion.

| Requirement | How this design meets it |
|---|---|
| REQ-001 | One current game; join, start and player limits are checked by `internal/table` |
| REQ-002 | Server-checked actions and per-player views. |
| REQ-003 | `GAME` and `RESULT` tables in PostgreSQL, open to anyone |
| REQ-004 | Name and password, with lockout (DES-005) |
| REQ-005 | Ranking calculated from `RESULT` |
| REQ-006 | Server clock that stops while paused |
| REQ-007 | Paused state saved in `CURRENT_GAME` |
| REQ-008 | Complete view on reconnecting, with a 60-second wait before pausing |
| REQ-009 | Rules in `internal/game`, with the settled points as settings |
| REQ-011 | Account states, checked before every game route (DES-005) |
| REQ-012, REQ-013 | The admin area and feature flags (DES-006) |

## Deployment

A Docker Compose stack runs the whole game. `scripts/stack.sh up` makes the certificate and starts it. The files live in `code/docker/` and are written by `build-agent`.

```mermaid
%%{init: {"theme": "base", "themeVariables": {"fontFamily": "Segoe UI, Helvetica, Arial, sans-serif", "fontSize": "14px", "primaryColor": "#EEF2FF", "primaryBorderColor": "#4F46E5", "primaryTextColor": "#1E293B", "secondaryColor": "#F1F5F9", "tertiaryColor": "#F8FAFC", "lineColor": "#64748B", "textColor": "#64748B", "clusterBkg": "#F8FAFC", "clusterBorder": "#94A3B8", "edgeLabelBackground": "#FFFFFF", "noteBkgColor": "#FFF7E6", "noteBorderColor": "#F59E0B", "noteTextColor": "#1E293B", "actorBkg": "#EEF2FF", "actorBorder": "#4F46E5", "actorTextColor": "#1E293B", "actorLineColor": "#94A3B8", "signalColor": "#64748B", "signalTextColor": "#64748B", "sequenceNumberColor": "#FFFFFF"}}}%%
flowchart LR
  P[Player's browser] -- "HTTPS, HTTPS_PORT" --> PROXY
  subgraph Compose[Docker Compose stack]
    PROXY[proxy<br>Traefik]
    PROXY -- "HTTP" --> APP
    APP[app<br>Go server and client]
    DB[(db<br>PostgreSQL)]
    VOL[[volume: pgdata]]
    BAK[backup<br>once a day]
    MIG[migrate<br>before each start]
    MIG -- "tables and accounts" --> DB
    APP -- "rows only" --> DB
    DB --- VOL
    DB --> BAK
  end
  BAK --> COPIES[[var/backups<br>on the computer]]

  classDef client fill:#EEF2FF,stroke:#4F46E5,stroke-width:1.5px,color:#1E293B
  classDef proxy fill:#F1F5F9,stroke:#64748B,stroke-width:1.5px,color:#334155
  classDef app fill:#E6F8FC,stroke:#00ADD8,stroke-width:1.5px,color:#0B4F5C
  classDef db fill:#EAF0F7,stroke:#336791,stroke-width:1.5px,color:#1E3A5F
  classDef volume fill:#FFF7E6,stroke:#F59E0B,stroke-width:1.5px,color:#78350F
  class P client
  class PROXY proxy
  class APP app
  class DB,BAK,MIG db
  class VOL,COPIES volume
  style Compose fill:#F8FAFC,stroke:#94A3B8,stroke-width:1.5px,stroke-dasharray:6 4,color:#334155
```

| Service | Image | Notes |
|---|---|---|
| `proxy` | The Traefik program from its official image, pinned to a major version, on the same small base as `app` | Publishes `HTTPS_PORT` (default 8443) on `127.0.0.1`. Ends HTTPS and passes every request to `app`. Starts once `app` is healthy. Health check: `traefik healthcheck`. |
| `app` | Built from the project's Dockerfile, with the client embedded | Publishes `PORT` (default 8080) on `127.0.0.1`, for checks and tests on the same computer. Starts once `migrate` has succeeded. Restarts unless stopped. Health check: the server binary run with `-healthcheck`, which calls `/healthz` and exits 0 or 1, because the image has no shell or `curl`. |
| `db` | Built from the official `postgres` image, pinned to a major version, with security fixes it does not have yet | Runs as the `postgres` user, not root. Not published to the host. Data on the named volume `pgdata`. Health check: `pg_isready`. |
| `migrate` | The `app` image, run as `uno-server migrate` | Runs before the app starts, then ends. Signs in as the database's owner, applies new migrations, and creates the app's account or renews its password and rights. |
| `backup` | The `db` image | Copies the database to `var/backups` once a day, as the computer's user, and keeps the newest three copies there, release copies included. A copy counts only once `pg_restore` can read it. Not published. Healthy while the last daily copy is at most 25 hours old. |

| Setting | Used by | Default |
|---|---|---|
| `HTTPS_PORT` | `proxy` | `8443` |
| `PORT` | `app` | `8080` |
| `TRUSTED_PROXIES` | `app` | The proxy's fixed address on the network it shares with `app` |
| `DATABASE_URL` | `app` | Built from the settings below, with `APP_DB_PASSWORD`: `postgres://uno_app:PASSWORD@db:5432/DB?sslmode=disable`. TLS is not used inside the Compose network. |
| `POSTGRES_DB`, `POSTGRES_USER` | `db`, `migrate`, `backup` | `uno`, `uno`; can be changed in `.env` |
| `POSTGRES_PASSWORD` | `db`, `migrate`, `backup` | None. Set in `.env`, which Git ignores; Compose refuses to start without it. |
| `APP_DB_PASSWORD` | `migrate`, `app` | A random one that `scripts/stack.sh` writes to `.env` when there is none |

Every service runs without root, without Linux capabilities, without a way to gain rights, and on a read-only file system. Only `db` writes to its volume and `backup` to its folder. Each also has a limit on memory and on the number of processes, so that one cannot take the whole computer:

| Service | Memory | Processes |
|---|---|---|
| `proxy` | 256 MB | 200 |
| `app` | 512 MB | 200 |
| `db` | 1 GB | 200 |
| `backup`, `migrate` | 256 MB | 100 |

The images are built from base images pinned to exact contents (a digest), so the same commit always starts from the same files. The weekly scan reports a base image with a known flaw, and [the Docker guide](../../code/docker/README.md) says how to move to a newer one.

- Stopping or rebuilding the stack keeps the data; only removing the volume loses it. The copies then still hold the games up to a day before: while the database holds fewer finished games than the last copy, no daily copy is made, so they are not replaced. They are on the same computer, so losing that loses both.
- **Certificate:** `scripts/stack.sh` makes a self-signed certificate for `localhost` when there is none, or when it is about to expire. It lasts a year. It cannot sign other certificates, and Git ignores it and its key. Browsers show a warning until the owner accepts or trusts it.
- **Addresses:** players use `https://localhost:8443`. A sign-in there does not carry over to `http://localhost:8080`, because browsers keep `Secure` cookies away from plain HTTP.
- **Opening to the internet** is a later change to this design. It needs a domain name, a public certificate, which Traefik can fetch and renew by itself, and the High findings in the [risk register](../../security/risk-register.md) closed.
- Running the server outside Compose, for development, needs only `DATABASE_URL` pointing at any PostgreSQL. The server applies the migrations itself when that account may.
