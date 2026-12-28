# DES-005: Accounts, passwords and sign-up approval

- **Status:** Approved by the project owner, [2026-12-28](../../requirements/inbox/2026-12-28-admin-design-approval.md); the end of PINs and the admin lock approved [2026-12-28](../../requirements/inbox/2026-12-28-pin-end-design-approval.md); `is_sample` approved [2026-12-28](../../requirements/inbox/2026-12-28-admin-from-env-approval.md)
- **Requirements:** REQ-004, REQ-011
- **Decisions:** [ADR-009](../decisions/ADR-009-name-and-password.md), [ADR-011](../decisions/ADR-011-admin-sign-in-lock.md)

## Overview

Every account has a state: waiting, accepted or blocked. Anyone can sign up, which makes a waiting account. A waiting player is signed in and can look around, but every game route refuses them until an admin accepts them in the [admin area](DES-006-admin-area-and-features.md).

Passwords replace PINs. Existing players are accepted already. They sign in once with their PIN and must then choose a password.

## Account states

```mermaid
%%{init: {"theme": "base", "themeVariables": {"fontFamily": "Segoe UI, Helvetica, Arial, sans-serif", "fontSize": "14px", "primaryColor": "#EEF2FF", "primaryBorderColor": "#4F46E5", "primaryTextColor": "#1E293B", "secondaryColor": "#F1F5F9", "tertiaryColor": "#F8FAFC", "lineColor": "#64748B", "textColor": "#64748B", "clusterBkg": "#F8FAFC", "clusterBorder": "#94A3B8", "edgeLabelBackground": "#FFFFFF", "noteBkgColor": "#FFF7E6", "noteBorderColor": "#F59E0B", "noteTextColor": "#1E293B", "actorBkg": "#EEF2FF", "actorBorder": "#4F46E5", "actorTextColor": "#1E293B", "actorLineColor": "#94A3B8", "signalColor": "#64748B", "signalTextColor": "#64748B", "sequenceNumberColor": "#FFFFFF"}}}%%
stateDiagram-v2
  [*] --> Waiting: signs up
  [*] --> Accepted: existed before this release
  Waiting --> Accepted: admin accepts, or made an admin on the server
  Waiting --> [*]: admin declines, account deleted
  Accepted --> Blocked: admin blocks
  Blocked --> Accepted: admin unblocks
  classDef client fill:#EEF2FF,stroke:#4F46E5,stroke-width:1.5px,color:#1E293B
  classDef app fill:#E6F8FC,stroke:#00ADD8,stroke-width:1.5px,color:#0B4F5C
  classDef db fill:#EAF0F7,stroke:#336791,stroke-width:1.5px,color:#1E3A5F
  classDef good fill:#ECFDF5,stroke:#059669,stroke-width:1.5px,color:#064E3B
  classDef wait fill:#FFF7E6,stroke:#F59E0B,stroke-width:1.5px,color:#78350F
  classDef bad fill:#FEF2F2,stroke:#DC2626,stroke-width:1.5px,color:#7F1D1D
  class Waiting wait
  class Accepted good
  class Blocked bad
```

Separately, an account has one kind of secret:

| Kind | Stored as | After signing in |
|---|---|---|
| `pin` | bcrypt, from before passwords. Works until `secret_ends_at`. | Must choose a password |
| `none` | Nothing: the PIN ended | Cannot sign in until an admin resets the password |
| `temporary` | Argon2id, made by an admin's reset | Must choose a password |
| `password` | Argon2id | Nothing more to do |

A player who must choose a password can only do that or sign out. For everything else the server treats them as a visitor.

## Components

| Where | Work |
|---|---|
| `internal/password` (new) | Hash and check with Argon2id, check old bcrypt PINs, the password rules, and random temporary passwords. No HTTP or storage. |
| `internal/store` | Migration 003, account state and secret kind, ending sessions |
| `internal/server` | Sign-up, sign-in and password routes; the state check before every game route; closing streams |
| `web/src/screens/Home.tsx` | Password in place of PIN, and sign-ups closed |
| `web/src/screens/Account.tsx` (new) | Waiting for an admin, and Choose a password |

## Data

Migration `003_accounts_and_admin.sql`, shared with DES-006:

```mermaid
%%{init: {"theme": "base", "themeVariables": {"fontFamily": "Segoe UI, Helvetica, Arial, sans-serif", "fontSize": "14px", "primaryColor": "#EEF2FF", "primaryBorderColor": "#4F46E5", "primaryTextColor": "#1E293B", "secondaryColor": "#F1F5F9", "tertiaryColor": "#F8FAFC", "lineColor": "#64748B", "textColor": "#64748B", "clusterBkg": "#F8FAFC", "clusterBorder": "#94A3B8", "edgeLabelBackground": "#FFFFFF", "noteBkgColor": "#FFF7E6", "noteBorderColor": "#F59E0B", "noteTextColor": "#1E293B", "actorBkg": "#EEF2FF", "actorBorder": "#4F46E5", "actorTextColor": "#1E293B", "actorLineColor": "#94A3B8", "signalColor": "#64748B", "signalTextColor": "#64748B", "sequenceNumberColor": "#FFFFFF"}}}%%
erDiagram
  PLAYER ||--o{ SESSION : has
  PLAYER {
    text name
    text password_hash "renamed from pin_hash"
    text secret_kind "new: pin, temporary, password or none"
    timestamptz secret_ends_at "end of a PIN, else null (004)"
    text state "new: waiting, accepted or blocked"
    boolean is_admin "new, default false"
    boolean is_sample "default false (005, DES-006)"
  }
  SESSION {
    text token_hash
    bigint player_id
    timestamptz expires_at
    timestamptz admin_until "new, null outside the admin area"
  }
  FEATURE_FLAG {
    text id
    boolean is_on
    text changed_by "admin name"
    timestamptz changed_at
  }
  ADMIN_ACTIVITY {
    bigint id
    timestamptz at
    text actor "admin name, or Server computer"
    text action
    text target "player or flag name, may be null"
  }
```

- Players who already exist become `accepted` with kind `pin`. New rows are `waiting` unless the code says otherwise.
- The migration deletes every session, so everyone signs in once more (REQ-004-AC9). A game in progress comes back paused, as after any restart, and its players keep their seats.
- The activity table keeps names as text, so an entry stays readable after a declined account is deleted.
- The previous version of the program refuses to start on the new schema. Going back means restoring the backup taken before the update.

### The end of PINs

Migration `004_end_of_pins.sql` adds `secret_ends_at` to `PLAYER`, allows the kind `none`, and gives every remaining PIN an end 30 days after the moment it runs (REQ-004-AC12). It is empty for the other kinds.

- **The rule** is checked at each use: from `secret_ends_at` on, a PIN no longer signs in, and no longer counts as the current password when choosing a new one.
- **The clean-up** runs when the server starts and once an hour. For each PIN that ended, it deletes the hash and the player's sessions and sets the kind to `none`. The PIN is then gone from the database too, but not from older backups.
- The account, its history and a seat in a game stay. An admin's reset gives it a temporary password, and `admin set` a password, as for anyone else.
- Someone who installs this version straight over one with PINs gets both migrations at once, and the same 30 days.

## Password rules

| Rule | Message |
|---|---|
| At least 8 characters, or 12 for an admin | Use at least 8 characters. |
| Not the player's name, ignoring case | Your password can't be your name. |
| Not in the list of common passwords, ignoring case | That password is too common. Choose another. |

- Characters are counted, not bytes. Any character is allowed, and spaces count. Text is put in one standard form (Unicode NFC) first, so an accented letter typed on another device still matches.
- The common list is the entries of 8 or more characters among the 100,000 most common passwords in [SecLists](https://github.com/danielmiessler/SecLists) (MIT license), built into the program. Nothing is sent to another service.
- There is no separate upper limit. The 4 KB limit on a request still applies.
- The rules apply when a password is chosen, never at sign-in, so a PIN still works once.

## Interfaces

| Method and path | Change |
|---|---|
| `POST /api/players` | Body `{name, password}`. Makes a waiting account and signs it in: `201` with the account below. |
| `POST /api/session` | Body `{name, password}`. The password may be an old PIN or a temporary one. `200` with the account. |
| `GET /api/session` | `200` with the account |
| `PUT /api/session/password` (new) | Body `{current, new}`. Saves the new password, ends the player's other sessions, `204`. |

The account:

```json
{ "id": 7, "name": "Priya", "state": "waiting", "mustChoosePassword": false, "admin": false }
```

New refusals:

| Status | Code | When |
|---|---|---|
| 400 | `weak_password` | A password rule is broken. The message is the one above. |
| 401 | `wrong_password` | Replaces `wrong_pin` |
| 403 | `not_accepted` | A waiting player used a game route |
| 403 | `must_choose_password` | A player who must choose a password used any other signed-in route |
| 403 | `blocked` | A blocked player signed in with the right password |
| 403 | `pin_ended` | Signing in, with any password, with a name whose PIN has ended |
| 403 | `sign_ups_closed` | The New sign-ups flag is off (DES-006) |

Every route under `/api/game` needs an accepted account. `GET /api/players/{id}` answers `404` for a waiting player, so their name stays private (REQ-011-AC7).

### Two new events on `/api/events`

The stream already sends `view`. It now also sends, first of all:

| Event | Data | Sent |
|---|---|---|
| `account` | The account, or `null` for a visitor | When the stream opens |
| `features` | `{"sign-ups": true, "card-themes": true, "public-history": true}` | When it opens, and to everyone when a flag changes |

When an account changes (accepted, declined, blocked, reset, a new password or signing out), the server closes the streams of the sessions it affects. The browser reconnects by itself after a second and gets the new `account` first. This is how a waiting player is let in without refreshing (REQ-011-AC4), and how a blocked player is put out at once.

The server also checks each stream's session every 20 seconds, with the keep-alive. That covers changes made with the server command and sessions that expire.

## Flow

```mermaid
%%{init: {"theme": "base", "themeVariables": {"fontFamily": "Segoe UI, Helvetica, Arial, sans-serif", "fontSize": "14px", "primaryColor": "#EEF2FF", "primaryBorderColor": "#4F46E5", "primaryTextColor": "#1E293B", "secondaryColor": "#F1F5F9", "tertiaryColor": "#F8FAFC", "lineColor": "#64748B", "textColor": "#64748B", "clusterBkg": "#F8FAFC", "clusterBorder": "#94A3B8", "edgeLabelBackground": "#FFFFFF", "noteBkgColor": "#FFF7E6", "noteBorderColor": "#F59E0B", "noteTextColor": "#1E293B", "actorBkg": "#EEF2FF", "actorBorder": "#4F46E5", "actorTextColor": "#1E293B", "actorLineColor": "#94A3B8", "signalColor": "#64748B", "signalTextColor": "#64748B", "sequenceNumberColor": "#FFFFFF"}}}%%
sequenceDiagram
  autonumber
  participant P as Priya
  participant S as Server
  participant DB as PostgreSQL
  participant A as Admin
  rect rgb(255, 247, 230)
    P->>S: POST /api/players
    S->>DB: account, waiting
    S-->>P: 201, state waiting
    P->>S: join
    S-->>P: 403 not_accepted
  end
  rect rgb(236, 253, 245)
    A->>S: accept Priya
    S->>DB: accepted, with an activity entry
    S-->>P: stream closed
    P->>S: stream opened again
    S-->>P: account: accepted
    P->>S: join
    S-->>P: 204
  end
```

An existing player:

```mermaid
%%{init: {"theme": "base", "themeVariables": {"fontFamily": "Segoe UI, Helvetica, Arial, sans-serif", "fontSize": "14px", "primaryColor": "#EEF2FF", "primaryBorderColor": "#4F46E5", "primaryTextColor": "#1E293B", "secondaryColor": "#F1F5F9", "tertiaryColor": "#F8FAFC", "lineColor": "#64748B", "textColor": "#64748B", "clusterBkg": "#F8FAFC", "clusterBorder": "#94A3B8", "edgeLabelBackground": "#FFFFFF", "noteBkgColor": "#FFF7E6", "noteBorderColor": "#F59E0B", "noteTextColor": "#1E293B", "actorBkg": "#EEF2FF", "actorBorder": "#4F46E5", "actorTextColor": "#1E293B", "actorLineColor": "#94A3B8", "signalColor": "#64748B", "signalTextColor": "#64748B", "sequenceNumberColor": "#FFFFFF"}}}%%
sequenceDiagram
  autonumber
  participant P as Arjun
  participant S as Server
  rect rgb(255, 247, 230)
    P->>S: POST /api/session with the PIN
    S-->>P: 200, mustChoosePassword
    P->>S: any game route
    S-->>P: 403 must_choose_password
  end
  rect rgb(236, 253, 245)
    P->>S: PUT /api/session/password
    S-->>P: 204, the PIN no longer works
    S-->>P: account: accepted, seat and history kept
  end
```

## Screens

These change or add to [DES-002](DES-002-screens.md).

**Home** asks for a password. The confirmation before a new account reads "Create a new player called Priya? An admin must accept you before you can play."

![Home](screens/home.png)

**Waiting for an admin** replaces the join button for a waiting player. When they are accepted, Home appears with "You're in. Join the game."

![Waiting for an admin](screens/waiting.png)

**Choose a password** opens after signing in with a PIN or a temporary password. A signed-in player can also open it from **Change password** on Home, where it asks for the current password too. After a refresh it always asks for the current one.

![Choose a password](screens/password.png)

| Situation | Text |
|---|---|
| Wrong password | That name and password don't match. Try again. |
| Forgot password | Forgot your password? Ask an admin to reset it. |
| Blocked | An admin has blocked this player. |
| PIN ended | The PIN for this name has ended. Ask an admin for a new password. |
| Sign-ups closed | New sign-ups are closed for now. |
| Declined while the page is open | Your sign-up was not accepted. |

## Failure handling and security

- **Lock:** 5 wrong tries lock a name for 15 minutes, and 20 lock an address. For an admin's name, the 5 are counted for each address separately, so others cannot lock an admin out (ADR-011). An IPv6 address counts as its first 64 bits. Changing a password counts wrong current passwords the same way.
- **Cost of a check:** at most 4 password checks run at once, so a burst of sign-ins cannot use up the memory. One that waits more than 5 seconds gets `503`.
- **Two admins at once:** accept and decline act only on an account that is still waiting. The second one gets `409 already_changed`.
- **Secrets:** passwords, PINs and temporary passwords are never logged.
- **Not covered:** sign-ups are still not limited by address (SEC-005). A stranger can fill the waiting list, but not play.

## Testing

| Suite | Covers |
|---|---|
| Unit, `internal/password` | Each rule at its limits, Argon2id and old bcrypt hashes, NFC, temporary passwords |
| Unit, `internal/server` | Each state on each route, all new refusals, lockout, streams closed on each account change; an admin's name tried from two addresses; a PIN just before and at its end |
| Store, PostgreSQL | Migrations 003 and 004 on a database with players, sessions and a paused game; the clean-up |
| UAT | REQ-004 and REQ-011 through the HTTP API |
| By hand | Each screen in a browser, and a password manager filling the form |

## Requirements coverage

| Criterion | How this design meets it |
|---|---|
| REQ-004-AC1, AC4 | Name and password on `POST /api/session`, the same account everywhere |
| REQ-004-AC2, AC3 | `wrong_password`, and the unchanged lock |
| REQ-004-AC5 | Confirmation, then a waiting account |
| REQ-004-AC6 | Kind `temporary` after an admin's reset |
| REQ-004-AC7 | Password rules |
| REQ-004-AC8 | `PUT /api/session/password` ends the other sessions |
| REQ-004-AC9 | Migration deletes sessions; kind `pin` still signs in |
| REQ-004-AC10 | `must_choose_password` until the kind is `password` |
| REQ-004-AC11 | `POST /api/players` applies the password rules |
| REQ-004-AC12 | `secret_ends_at`, the check at each use, the hourly clean-up and `pin_ended` |
| REQ-004-AC13 | The lock counts by name and address for admins |
| REQ-011-AC1 | Sign-up makes a waiting account; Waiting for an admin screen |
| REQ-011-AC2 | `not_accepted` on every game route |
| REQ-011-AC3 | The state is stored with the account |
| REQ-011-AC4 | Stream reopened with the new `account` |
| REQ-011-AC5 | Row deleted, with its sessions |
| REQ-011-AC6 | Migration sets `accepted` |
| REQ-011-AC7 | Waiting players have no results or seat, and their page answers 404 |

## Open questions

1. None.
