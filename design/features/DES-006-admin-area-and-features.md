# DES-006: Admin area and feature flags

- **Status:** Approved by the project owner, [2026-12-28](../../requirements/inbox/2026-12-28-admin-design-approval.md); names at the table approved [2026-12-28](../../requirements/inbox/2026-12-28-pin-end-design-approval.md); the last game's winner hidden, approved [2026-12-28](../../requirements/inbox/2026-12-28-last-game-winner-approval.md); the admin from `.env` and the sample users approved [2026-12-28](../../requirements/inbox/2026-12-28-admin-from-env-approval.md), with one row corrected [the same day](../../requirements/inbox/2026-12-28-admin-from-env-corrections-approval.md); the 4 hours, the [Security log](#security-log) and the password hash in `.env` approved [2026-12-28](../../requirements/inbox/2026-12-28-medium-findings-approval.md); the mark for sample users and the 3 days of a temporary password approved [2026-12-28](../../requirements/inbox/2026-12-28-low-findings-approval.md)
- **Requirements:** REQ-012, REQ-013, REQ-014, and REQ-007-AC11
- **Decisions:** [ADR-010](../decisions/ADR-010-built-in-feature-flags.md), [ADR-012](../decisions/ADR-012-admin-from-env.md), [ADR-013](../decisions/ADR-013-admin-password-hash.md)

## Overview

The admin area is part of the same site, at `/admin`, with five pages: Users, Current game, Features, Activity and Security. An admin is an ordinary player with a mark on their account. They enter their password again to open the area, after 30 minutes without use, and 4 hours after opening it.

Admins are made only on the server computer: the first from `.env` when the server starts, others with a command. Features are switched with flags kept in the database.

## Components

```mermaid
%%{init: {"theme": "base", "themeVariables": {"fontFamily": "Segoe UI, Helvetica, Arial, sans-serif", "fontSize": "14px", "primaryColor": "#EEF2FF", "primaryBorderColor": "#4F46E5", "primaryTextColor": "#1E293B", "secondaryColor": "#F1F5F9", "tertiaryColor": "#F8FAFC", "lineColor": "#64748B", "textColor": "#64748B", "clusterBkg": "#F8FAFC", "clusterBorder": "#94A3B8", "edgeLabelBackground": "#FFFFFF", "noteBkgColor": "#FFF7E6", "noteBorderColor": "#F59E0B", "noteTextColor": "#1E293B", "actorBkg": "#EEF2FF", "actorBorder": "#4F46E5", "actorTextColor": "#1E293B", "actorLineColor": "#94A3B8", "signalColor": "#64748B", "signalTextColor": "#64748B", "sequenceNumberColor": "#FFFFFF"}}}%%
flowchart LR
  subgraph Client[code/web/src]
    ADM[screens/admin<br>Users, Game, Features, Activity]
    REST[Home, Lobby, Table, History]
  end
  subgraph Server[code/internal]
    API[server<br>/api/admin, account check]
    FEAT[feature<br>list of flags, values in memory]
    TBL[table<br>remove player, end game, theme and rule flags]
    ST[store<br>change and activity entry together]
    CLI[cmd/server admin<br>make or remove an admin]
  end
  DB[(PostgreSQL)]
  ADM -- "fetch" --> API
  API -- "features event" --> REST
  API --> FEAT
  API --> TBL
  TBL --> FEAT
  API --> ST
  FEAT --> ST
  TBL --> ST
  CLI --> ST
  ST --> DB
  classDef client fill:#EEF2FF,stroke:#4F46E5,stroke-width:1.5px,color:#1E293B
  classDef app fill:#E6F8FC,stroke:#00ADD8,stroke-width:1.5px,color:#0B4F5C
  classDef db fill:#EAF0F7,stroke:#336791,stroke-width:1.5px,color:#1E3A5F
  classDef good fill:#ECFDF5,stroke:#059669,stroke-width:1.5px,color:#064E3B
  classDef wait fill:#FFF7E6,stroke:#F59E0B,stroke-width:1.5px,color:#78350F
  classDef bad fill:#FEF2F2,stroke:#DC2626,stroke-width:1.5px,color:#7F1D1D
  class ADM,REST client
  class API,FEAT,TBL,ST,CLI app
  class DB db
```

| Where | Work |
|---|---|
| `cmd/server` | The `admin` command, and the admin and sample users set up at start |
| `internal/feature` (new) | The flags with their names, descriptions and defaults; reading and changing them |
| `internal/server` | The `/api/admin` routes and the admin check; flags on sign-up and history routes |
| `internal/table` | Removing a blocked player, ending a game for an admin, and the two flags that affect the table |
| `internal/game` | One more setting: whether a Wild can cancel a Wild Draw 4 |
| `internal/store` | Users, flags and activity. Each admin change and its activity entry are saved in one transaction. |
| `web/src/screens/admin/` (new) | The five pages and the password dialog. Loaded only when opened. |

The tables are in [DES-005, Data](DES-005-accounts-and-approval.md#data).

## Making an admin

### From the settings file

`code/docker/.env` has these settings, which `compose.yaml` passes to the server:

| Setting | Meaning | Default |
|---|---|---|
| `ADMIN_NAME` | The admin's player name | `Admin` |
| `ADMIN_PASSWORD` | Their password, at least 12 characters. `scripts/stack.sh` turns it into the hash below and empties it. | Empty |
| `ADMIN_PASSWORD_HASH` | The Argon2id hash of that password, written by the script | Empty: no admin is made, unless `ADMIN_PASSWORD` is set |
| `SAMPLE_USERS` | `true` adds the [sample users](#sample-users) | `false` |

`.env.example` leaves the password empty, so that nobody runs the game with a password from the public repository.

Before the server answers any request, so that nobody can sign up with the name first, it does the following:

1. Without `ADMIN_PASSWORD` and `ADMIN_PASSWORD_HASH`, it changes nothing. If both are set, the password counts.
2. It checks the name by the sign-up rules and the password by the admin rules. A hash was checked when it was made, so only its form is checked. If one fails, it logs the reason, never the password, and goes on without a change.
3. If no player has the name, it creates an accepted admin with that password.
4. If the player is an accepted admin and the password matches the saved hash, or the hash is the saved one, it changes nothing.
5. Otherwise it does what `admin set` does: the player becomes an accepted admin with that password, and their sessions end.

Steps 3 and 5 write an activity entry as "Server computer". The log says what was done, and `scripts/stack.sh` prints that line after a start.

`scripts/stack.sh up`, `rebuild` and `candidate` replace the password before they start the server (ADR-013):

1. If `.env` has an `ADMIN_PASSWORD` and the shell sets none, the script runs `uno-server admin hash` in a throwaway app container. It reads the name and password from its settings, checks the rules above and prints the hash.
2. The script writes the hash to `ADMIN_PASSWORD_HASH` and empties `ADMIN_PASSWORD`, in a new file that then takes the place of `.env`.
3. If a rule is broken, it says which one, leaves `.env` as it is and goes on. The server then refuses the password too.

The first time this happens, the admin has to sign in once more.

To change the password, set `ADMIN_PASSWORD` in `.env` and run `scripts/stack.sh up`. Changing `ADMIN_NAME` makes another admin and leaves the first one an admin.

### With the command

On the server computer, with the stack running:

```sh
docker compose -f code/docker/compose.yaml exec app uno-server admin set Maya     # make Maya an admin, or change their password
docker compose -f code/docker/compose.yaml exec app uno-server admin remove Maya  # back to an ordinary player
docker compose -f code/docker/compose.yaml exec app uno-server admin list
```

`set` asks for the new password twice without showing it, and never takes it as an argument, where it would stay in the shell's history. The player must have signed up first. It accepts them if they were waiting, unblocks them if they were blocked, and ends their sessions. `remove` ends their sessions too. Both are written to the activity list as "Server computer".

## Sample users

With `SAMPLE_USERS=true`, the server adds these at start if the database has no sample users (REQ-014):

| Accepted | Waiting |
|---|---|
| Sample Asha, Sample Ben, Sample Chloe | Sample Dev, Sample Elena, Sample Farid |

- Migration `005_sample_users.sql` adds `is_sample` to `PLAYER`, false for everyone who exists. Deleting goes by this mark, never by the name.
- Each gets the hash of its own random password, which is thrown away. Signing in answers `401 wrong_password` until an admin resets the password.
- The mark is removed when someone chooses a password for the account or `admin set` names it. An account that can play is therefore never deleted.
- Without `SAMPLE_USERS=true`, the server deletes every player who still has the mark when it starts.
- Adding and deleting them is logged but writes no activity entries, since no person is affected.
- The users page shows "Sample user" beside the state of an account with the mark, from the field `sample` of `GET /users`. A stranger who signs up as "Sample Gita" does not get it (REQ-014-AC6).
- They take part in no games, so the ranking and history do not show them.

## Opening the admin area

```mermaid
%%{init: {"theme": "base", "themeVariables": {"fontFamily": "Segoe UI, Helvetica, Arial, sans-serif", "fontSize": "14px", "primaryColor": "#EEF2FF", "primaryBorderColor": "#4F46E5", "primaryTextColor": "#1E293B", "secondaryColor": "#F1F5F9", "tertiaryColor": "#F8FAFC", "lineColor": "#64748B", "textColor": "#64748B", "clusterBkg": "#F8FAFC", "clusterBorder": "#94A3B8", "edgeLabelBackground": "#FFFFFF", "noteBkgColor": "#FFF7E6", "noteBorderColor": "#F59E0B", "noteTextColor": "#1E293B", "actorBkg": "#EEF2FF", "actorBorder": "#4F46E5", "actorTextColor": "#1E293B", "actorLineColor": "#94A3B8", "signalColor": "#64748B", "signalTextColor": "#64748B", "sequenceNumberColor": "#FFFFFF"}}}%%
sequenceDiagram
  autonumber
  participant M as Maya, admin
  participant S as Server
  participant DB as PostgreSQL
  rect rgb(255, 247, 230)
    M->>S: GET /api/admin/users
    S-->>M: 401 admin_password_needed
    M->>S: POST /api/admin/session with the password
    S->>DB: admin_until = now + 30 minutes
    S-->>M: 204
  end
  rect rgb(236, 253, 245)
    M->>S: GET /api/admin/users
    S->>DB: admin_until = now + 30 minutes
    S-->>M: 200, the users
  end
```

- Every `/api/admin` request checks the session, the admin mark and `admin_until` in the database. Nothing is kept in the browser.
- Each request adds another 30 minutes, but never past `admin_ends_at`, which is 4 hours after the password was entered. The pages never refresh by themselves, so an open page does not keep the area open.
- Wrong passwords here have their own count: 5 lock the admin area for that player for 15 minutes. Wrong tries on the ordinary sign-in form do not lock it.

## Interfaces

All under `/api/admin`:

| Method and path | Purpose |
|---|---|
| `POST /session` | Open the area: `{password}` |
| `DELETE /session` | Close it |
| `GET /users?search=&after=` | Users, 50 at a time: waiting ones first (oldest first), then by name |
| `POST /users/{id}/accept`, `/decline`, `/block`, `/unblock` | Change a user's state |
| `POST /users/{id}/reset-password` | `200 {"password": "mango-tidal-crisp-otter"}`, shown once |
| `GET /game` | State, start time, starter, who paused it and when, and each player's name and connection. Never cards. |
| `POST /game/end` | End the game: `{startedAt}`, so that a page left open cannot end a later game |
| `GET /features` | Every flag with its value and last change |
| `PUT /features/{id}` | `{on}` |
| `GET /activity?before=` | Activity, newest first, 50 at a time |
| `GET /security?before=` | Security log, newest first, 50 at a time |

| Status | Code | When |
|---|---|---|
| 401 | `admin_password_needed` | The area is closed for this session |
| 403 | `not_admin` | Signed in, but not an admin |
| 403 | `is_admin` | Blocking or resetting an admin |
| 409 | `already_changed` | The user or game is no longer in the state the page showed |

A visitor gets `401 no_session`. Answers carry `Cache-Control: no-store`.

A temporary password is four random words from a list of 2,048, which gives 44 bits. With the 5-try lock, that cannot be guessed on the site.

## What each change does

| Change | Account | Sessions | At the table |
|---|---|---|---|
| Accept | `accepted` | Kept; streams reopened | |
| Decline | Deleted | Deleted | |
| Block | `blocked` | Deleted | Waiting to start: removed. Playing: the game pauses as if they left. Paused: they stay missing. |
| Unblock | `accepted` | | |
| Reset password | New temporary password, for 3 days (DES-005) | Deleted | As when a connection is lost: 60 seconds, then the game pauses |

The account is saved first, then the table changes. If the table step fails, the player is already out, and the 60-second wait does the same job.

When an admin ends a game, `ended` in the table view has the new reason `admin`, and `by` is 0. Players see "An admin ended the game. There is no winner."

## Security log

Migration `006_security.sql` adds the table `SECURITY_LOG` (DES-005, Data). The activity list stays as it is: it holds what admins changed, and this log holds who came in.

| Event | When | Address |
|---|---|---|
| `sign-up` | A new account | Yes |
| `sign-in` | A right password | Yes |
| `wrong-password` | A wrong one for an existing name, at sign-in or when changing it | Yes |
| `locked` | The wrong password that locks a name or address. Later refusals are not written, so a flood cannot fill the log. | Yes |
| `password-changed` | A player chose a new password | Yes |
| `admin-opened` | The admin area was opened | Yes |
| `admin-wrong-password` | A wrong password for it | Yes |
| `game-started`, `game-finished`, `game-ended` | With the name of the starter, the winner, or who ended it, if anyone | No |

- Entries hold the player's number as well as the name, so that a name used again later can be told apart.
- An entry that cannot be saved is written to the server's own log, and the player's request goes on. A failing log must not lock everyone out.
- The hourly clean-up deletes entries older than 90 days.
- Passwords, PINs and cookies are never written.

## Feature flags

| ID | Name | When off | Where it is checked |
|---|---|---|---|
| `sign-ups` | New sign-ups | `POST /api/players` answers `sign_ups_closed`. Home hides "New here?" and says that sign-ups are closed. | `server` |
| `card-themes` | Card themes | The table view says `classic` and names no theme holder, a theme change answers `403 feature_off`, and a finished game is saved as `classic`. The table's own choice and each player's remembered theme are kept. | `table` |
| `wild-cancel` | Wild cancels Wild Draw 4 | A Wild is not playable against a Wild Draw 4. After a last-card Wild Draw 4, the next player draws at once. | `game` |
| `public-history` | Public history | The history, player and ranking routes need an accepted player: others get `401 no_session` or `403 not_accepted`. Home and the history pages ask them to sign in. The table view sends them no names, only how many players there are. | `server`, `table` |

- All four are on by default. A flag with no row in the table has its default.
- The flags are read once at start. If that fails, the server does not start. A change is saved, then used, then sent to every open page as the `features` event (DES-005).
- The `wild-cancel` value is copied into the game's own settings when it starts, and saved with it. A later change, a pause or a restart does not affect that game. Games saved before this release keep the house rule.
- Changing `card-themes` or `public-history` sends every table view again at once. The game, the turn and the move version stay the same, as with a theme change (DES-004).

## Screens

A signed-in admin sees an **Admin area** link on Home. The colors, type and buttons are those of DES-002.

![Password dialog](screens/admin-password.png)

**Users** lists waiting people first. **Decline** and **Block** ask for confirmation. Admins have no buttons beside their name.

![Users](screens/admin-users.png)

<img src="screens/admin-users-phone.png" alt="Users on a phone" width="300">

After **Reset password** and a confirmation, the temporary password is shown once, with the words "It works for 3 days."

![Temporary password](screens/admin-reset.png)

**Current game** shows the game in progress or paused. **End this game** asks "End this game without a winner?" first. With no such game, it says "No game is running."

![Current game](screens/admin-game.png)

**Features** has one switch for each flag. A switch shows On or Off in words, not only by color.

![Features](screens/admin-features.png)

**Activity** is read-only. **Security** looks the same, with one more column for the address.

![Activity](screens/admin-activity.png)

Everything works with a keyboard. Dialogs hold the focus and close with Escape, and the result of each action is announced to screen readers, as in DES-003.

## Failure handling and security

| Situation | Behavior |
|---|---|
| Saving a change fails | `503`, and neither the change nor its activity entry is kept |
| An admin loses the role while on a page | The next request answers `403 not_admin`, and the client goes to Home |
| The area closes while a page is open | The password dialog opens over the page, and the action can be repeated |
| Another site sends an admin request | Refused by the `Origin` check and the `SameSite` cookie (DES-001) |
| The only admin is lost, or forgot the password | Set `ADMIN_PASSWORD` in `.env` and start the stack again, or use the server command |
| `ADMIN_PASSWORD` or `ADMIN_NAME` breaks a rule | Logged, and the game runs without the change |
| Someone can read `.env`, or run Docker on the server computer | They get the hash of the admin password, not the password. It is slow to guess, and one of 12 characters that is not common should hold. Until the script has run once after the password was set, the file holds the password itself. `scripts/stack.sh` makes the file readable by its owner only. |

The database password is needed to run the `admin` command, so it works only for someone who already controls the server.

## Testing

| Suite | Covers |
|---|---|
| Unit, `internal/server` | Every admin route as a visitor, player, waiting player, admin with the area closed and open; the 30 minutes with a fake clock; the lock |
| Unit, `internal/feature` | Defaults, unknown IDs, a failed save leaving the value as it was |
| Unit, `internal/table`, `internal/game` | Blocking in each state; an admin ending a game; themes and Wild cancelling with the flag off, changed mid-game, and after a restart |
| Store, PostgreSQL | Each change with its activity entry, and both undone when one fails |
| Command | `admin set`, `remove` and `list` against PostgreSQL; the admin and sample users at start, for each case |
| Unit, client | Each page, the password dialog, and what Home, Lobby and History show with each flag off |
| UAT | REQ-012 and REQ-013 through the HTTP API |
| By hand | Each page in a browser and at phone width, with the keyboard only |

## Requirements coverage

| Criterion | How this design meets it |
|---|---|
| REQ-007-AC11 | `POST /api/admin/game/end`; the starter's own route is unchanged |
| REQ-012-AC1 | The `admin` command; no route changes the admin mark |
| REQ-012-AC2 | The check before every `/api/admin` route |
| REQ-012-AC3 | `POST /api/admin/session` with the account's password; the 12-character rule in `admin set` |
| REQ-012-AC4 | A separate 5-try, 15-minute lock |
| REQ-012-AC5 | `admin_until` |
| REQ-012-AC6 | Users page and `GET /users` |
| REQ-012-AC7 | `blocked` state, sessions deleted, streams closed |
| REQ-012-AC8 | What each change does, Block |
| REQ-012-AC9 | `reset-password`, kind `temporary` (DES-005) |
| REQ-012-AC10 | `403 is_admin` |
| REQ-012-AC11 | Current game page; `ended.reason` is `admin` |
| REQ-012-AC12 | `ADMIN_ACTIVITY`, written with each change; no route edits it |
| REQ-012-AC13 to AC16, AC20 | [From the settings file](#from-the-settings-file) |
| REQ-012-AC17 | `admin_ends_at` |
| REQ-012-AC18, AC19 | [Security log](#security-log) |
| REQ-013-AC1 | Features page and `GET /features` |
| REQ-013-AC2 | Values in memory, changed after saving; `features` event |
| REQ-013-AC3, AC4 | `feature_flags` holds changed values; defaults come from the code |
| REQ-013-AC5 | Checked on the server; the client hides the control |
| REQ-013-AC6 | `sign_ups_closed`; other routes unaffected |
| REQ-013-AC7 | `card-themes` in the table |
| REQ-013-AC8, AC9 | `wild-cancel` copied into the game's settings at the start |
| REQ-013-AC10 | `public-history` on the history, player and ranking routes |
| REQ-013-AC11 | The view for anyone but an accepted player has `playerCount` and an empty `players` list, and `ended.by` is 0 |
| REQ-014-AC1 to AC6 | [Sample users](#sample-users) |

## Open questions

1. None.
