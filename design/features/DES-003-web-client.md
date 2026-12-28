# DES-003: Web client

- **Status:** Approved by the project owner, 2026-12-16; password and account changes approved [2026-12-28](../../requirements/inbox/2026-12-28-admin-design-approval.md)
- **Requirements:** REQ-001 to REQ-008, and REQ-009 where a rule shows on screen
- **Decisions:** [ADR-003](../decisions/ADR-003-react-client.md), [ADR-002](../decisions/ADR-002-server-sent-events.md)

## Overview

This design builds the React client that shows the eight screens of [DES-002](DES-002-screens.md), on the server interfaces of [DES-001](../architecture/DES-001-system-architecture.md). It also says what server work the client needs, because today every game route answers `501 not_implemented`, and it adds a Node stage to the Docker image so the Compose stack serves the real client.

No new requirement is needed. REQ-001 to REQ-008 already ask for a game played in a web browser with nothing to install, and DES-002 already designs its screens. This document only decides how the client is built.

The client holds no game rules. The server says which cards are playable, whose turn it is and what it is waiting for, and the client draws that.

## Components

```mermaid
%%{init: {"theme": "base", "themeVariables": {"fontFamily": "Segoe UI, Helvetica, Arial, sans-serif", "fontSize": "14px", "primaryColor": "#EEF2FF", "primaryBorderColor": "#4F46E5", "primaryTextColor": "#1E293B", "secondaryColor": "#F1F5F9", "tertiaryColor": "#F8FAFC", "lineColor": "#64748B", "textColor": "#64748B", "clusterBkg": "#F8FAFC", "clusterBorder": "#94A3B8", "edgeLabelBackground": "#FFFFFF", "noteBkgColor": "#FFF7E6", "noteBorderColor": "#F59E0B", "noteTextColor": "#1E293B", "actorBkg": "#EEF2FF", "actorBorder": "#4F46E5", "actorTextColor": "#1E293B", "actorLineColor": "#94A3B8", "signalColor": "#64748B", "signalTextColor": "#64748B", "sequenceNumberColor": "#FFFFFF"}}}%%
flowchart TB
  subgraph Client[code/web/src]
    MAIN[main.tsx] --> APP[App<br>router and banners]
    APP --> HOME[Home]
    APP --> PLAY[Play<br>Lobby, Table, Paused]
    APP --> HIST[PastGames, Results, Player]
    PLAY --> TABLE[Table] --> HAND[Hand, Card, ColorDialog]
    APP --> SESS[useSession]
    APP --> VIEW[useTableView]
    SESS --> API[api.ts]
    VIEW --> API
    HIST --> API
  end
  API -- "fetch: JSON" --> S[Go server /api]
  VIEW -- "EventSource /api/events" --> S
  classDef client fill:#EEF2FF,stroke:#4F46E5,stroke-width:1.5px,color:#1E293B
  classDef app fill:#E6F8FC,stroke:#00ADD8,stroke-width:1.5px,color:#0B4F5C
  class MAIN,APP,HOME,PLAY,HIST,TABLE,HAND,SESS,VIEW,API client
  class S app
```

| File | Responsibility |
|---|---|
| `api.ts` | One typed function per route. Sends JSON, turns an error body into an `ApiError` with its `code` and `message`. |
| `types.ts` | The table view and the history shapes below. Card IDs are plain strings from `deck.json`. |
| `useTableView.ts` | Opens `/api/events`, keeps the latest view in React state, reports `connected` or `reconnecting`, and reopens the stream after sign-in or sign-out so the server sees the new session. |
| `useSession.ts` | Asks `GET /api/session` who is signed in; signs in, creates a player and signs out. |
| `router.tsx` | A small router on the History API. Links change the path without reloading; the server already returns `index.html` for any path outside `/api`. |
| `messages.ts` | The texts from DES-002, Messages, keyed by error code or event. The server's `message` is shown when a code has no entry. |
| `cards.ts` | Card names for alt text and announcements, such as "Red 7" and "Wild Draw 4". |
| `screens/` | One component per DES-002 screen. |
| `components/` | `Card`, `Hand`, `Seat`, `ColorDialog`, `ConfirmDialog`, `Banner`, `LiveRegion`. |
| `styles.css` | The styles of [`mockups.html`](screens/mockups.html), moved into the client. |

No other packages are added at run time: React and React DOM only. Tests add Vitest and Testing Library as development packages (see Testing).

### Assets

- Card images are generated into `code/web/public/cards/` with `generate.py` from the `uno-card-deck` skill and committed, so a build needs no Python. They are served at `/cards/<id>.svg`.
- Fredoka SemiBold and its license are copied from `design/features/screens/` to `code/web/public/fonts/`.

## Pages and routes

| Path | Screen | Who |
|---|---|---|
| `/` | Home, with the ranking | Anyone |
| `/play` | Waiting to start, Table, Paused, chosen from the view's `state` | A player in the current game; others are sent to `/` |
| `/games` | Past games | Anyone |
| `/games/:id` | Results | Anyone |
| `/players/:id` | Player | Anyone |

- A player who opens `/` while seated in a game sees "Return to your game" (DES-002, Home).
- When `lastGame` changes while a player is on `/play`, the client opens `/games/<lastGame>`. When the game returns to `waiting` without a new `lastGame`, it shows the reason from `ended` (below) on Home.
- Choosing a color and the end-game confirmation are dialogs over the table, not pages. A refresh shows them again because the view's `waitingFor` still asks for the choice (REQ-008-AC4).

## Data and states

```mermaid
%%{init: {"theme": "base", "themeVariables": {"fontFamily": "Segoe UI, Helvetica, Arial, sans-serif", "fontSize": "14px", "primaryColor": "#EEF2FF", "primaryBorderColor": "#4F46E5", "primaryTextColor": "#1E293B", "secondaryColor": "#F1F5F9", "tertiaryColor": "#F8FAFC", "lineColor": "#64748B", "textColor": "#64748B", "clusterBkg": "#F8FAFC", "clusterBorder": "#94A3B8", "edgeLabelBackground": "#FFFFFF", "noteBkgColor": "#FFF7E6", "noteBorderColor": "#F59E0B", "noteTextColor": "#1E293B", "actorBkg": "#EEF2FF", "actorBorder": "#4F46E5", "actorTextColor": "#1E293B", "actorLineColor": "#94A3B8", "signalColor": "#64748B", "signalTextColor": "#64748B", "sequenceNumberColor": "#FFFFFF"}}}%%
stateDiagram-v2
  [*] --> SignedOut
  SignedOut --> SignedIn: sign in, or create player
  SignedIn --> Seated: join while waiting
  Seated --> SignedIn: leave while waiting, or removed after 60 s
  Seated --> Seated: playing, paused
  Seated --> SignedIn: game ends
  SignedIn --> SignedOut: sign out
  classDef client fill:#EEF2FF,stroke:#4F46E5,stroke-width:1.5px,color:#1E293B
  classDef good fill:#ECFDF5,stroke:#059669,stroke-width:1.5px,color:#064E3B
  classDef wait fill:#FFF7E6,stroke:#F59E0B,stroke-width:1.5px,color:#78350F
  class SignedOut wait
  class SignedIn client
  class Seated good
```

- The only game state the client keeps is the latest view. Each view replaces the last; nothing is merged, so a lost message cannot leave the screen wrong.
- Local state is limited to what is on screen: the card being chosen, an open dialog, a message, and the form fields.
- Every action sends the `version` of the view it was chosen from, as DES-001 says. Buttons are disabled while a request is in flight.
- `playedMs` counts up on screen once a second while `state` is `playing`, starting from the value in the latest view.

## Interfaces

The client uses the routes of DES-001 as they are. It needs these additions, which do not change anything that exists:

### Who is signed in

| Method and path | Response |
|---|---|
| `GET /api/session` | `200` with the account of [DES-005](DES-005-accounts-and-approval.md#interfaces), or `401 no_session` |

`POST /api/players` and `POST /api/session` answer with the same body and set the session cookie, so creating a player also signs them in.

### Four fields in the table view

| Field | Meaning |
|---|---|
| `pauseReason` | With `pausedBy`: `paused` (they pressed Pause), `left` (they left) or `disconnected` (gone 60 seconds). Lets the client say "Ben left, so the game is paused." |
| `lastCard` | While `waitingFor` is `challenge`: `true` when the Wild Draw 4 was its player's last card, so it cannot be challenged and the client hides **Challenge** (DES-002, Table). |
| `lastAction` | The change that made this view, so the client can announce it and show a challenge's outcome to everyone: `{"at": 42, "player": 2, "type": "play", "card": "red-7", "color": "red"}`. `type` is an action type from DES-001, or `start`, `pause`, `resume`. A `challenge` adds `"target"` (who played the Wild Draw 4) and `"guilty"`; a `catch` adds `"target"`. It stays until the next action, and `at` is the version that action made, so the client announces each action once. |
| `ended` | While `waiting`, how the previous game ended, until the next one starts: `{"reason": "won" \| "ended" \| "expired", "by": 1}`. `by` is the winner or the player who ended it. Gives "Maya ended the game. There is no winner." and the 24-hour message. |

`you` is present only for a seated player. While waiting it has `id` alone; during a game it has the hand fields shown in DES-001.

### History shapes

DES-001 names these routes; their bodies are:

```json
GET /api/games?before=118
{ "games": [ { "id": 117, "endedAt": "2026-12-15T21:42:00Z", "playedMs": 728000,
               "winner": { "id": 1, "name": "Maya" }, "score": 87, "players": 4 } ],
  "more": true }

GET /api/games/117
{ "id": 117, "startedAt": "…", "endedAt": "…", "playedMs": 728000,
  "results": [ { "player": { "id": 1, "name": "Maya" }, "won": true, "score": 87,
                 "cardsLeft": 0, "unoMs": 680000, "finishMs": 728000 } ] }

GET /api/players/1
{ "id": 1, "name": "Maya", "rank": 2, "played": 15, "won": 7, "totalScore": 642,
  "bestUnoMs": 391000, "bestFinishMs": 422000,
  "games": [ { "id": 117, "endedAt": "…", "won": true, "score": 87,
               "unoMs": 680000, "finishMs": 728000 } ] }

GET /api/ranking
{ "players": [ { "rank": 1, "id": 3, "name": "Sofia", "won": 9, "played": 21 } ] }
```

- `unoMs` and `finishMs` are `null` when not reached, and the client shows "Not reached" (REQ-006-AC3).
- Results list the winner first, then by cards left. `score` is 0 for everyone but the winner.
- Ranking order follows REQ-005-AC4: wins, then share of games won; players equal on both share a rank (1, 2, 2, 4). Within a shared rank, names are in alphabetical order.
- `rank` is `null` for a player with no finished games.
- Dates are shown in the browser's time zone, such as "Dec 15, 9:42 PM". Times are shown as "12 min 8 s".

## Flow

Signing in and joining from the one form on Home (DES-002):

```mermaid
%%{init: {"theme": "base", "themeVariables": {"fontFamily": "Segoe UI, Helvetica, Arial, sans-serif", "fontSize": "14px", "primaryColor": "#EEF2FF", "primaryBorderColor": "#4F46E5", "primaryTextColor": "#1E293B", "secondaryColor": "#F1F5F9", "tertiaryColor": "#F8FAFC", "lineColor": "#64748B", "textColor": "#64748B", "clusterBkg": "#F8FAFC", "clusterBorder": "#94A3B8", "edgeLabelBackground": "#FFFFFF", "noteBkgColor": "#FFF7E6", "noteBorderColor": "#F59E0B", "noteTextColor": "#1E293B", "actorBkg": "#EEF2FF", "actorBorder": "#4F46E5", "actorTextColor": "#1E293B", "actorLineColor": "#94A3B8", "signalColor": "#64748B", "signalTextColor": "#64748B", "sequenceNumberColor": "#FFFFFF"}}}%%
sequenceDiagram
  autonumber
  participant P as Player
  participant C as Client
  participant S as Server
  P->>C: name, password, Join the game
  C->>S: POST /api/session
  alt unknown_name
    S-->>C: 404 unknown_name
    C->>P: Create a new player called Maya?
    P->>C: Create
    C->>S: POST /api/players
  end
  S-->>C: 200, cookie
  C->>C: reopen /api/events
  opt account accepted, and the game is waiting to start
    C->>S: POST /api/game/join
  end
  S-->>C: view with "you"
  C->>P: /play
```

Taking a turn:

```mermaid
%%{init: {"theme": "base", "themeVariables": {"fontFamily": "Segoe UI, Helvetica, Arial, sans-serif", "fontSize": "14px", "primaryColor": "#EEF2FF", "primaryBorderColor": "#4F46E5", "primaryTextColor": "#1E293B", "secondaryColor": "#F1F5F9", "tertiaryColor": "#F8FAFC", "lineColor": "#64748B", "textColor": "#64748B", "clusterBkg": "#F8FAFC", "clusterBorder": "#94A3B8", "edgeLabelBackground": "#FFFFFF", "noteBkgColor": "#FFF7E6", "noteBorderColor": "#F59E0B", "noteTextColor": "#1E293B", "actorBkg": "#EEF2FF", "actorBorder": "#4F46E5", "actorTextColor": "#1E293B", "actorLineColor": "#94A3B8", "signalColor": "#64748B", "signalTextColor": "#64748B", "sequenceNumberColor": "#FFFFFF"}}}%%
sequenceDiagram
  autonumber
  participant P as Player
  participant C as Client
  participant S as Server
  P->>C: select wild
  C->>P: Choose a color
  P->>C: Blue
  C->>S: POST /api/game/actions {type: play, card: wild, color: blue, version: 41}
  S-->>C: 204
  S-->>C: event: view, version 42
  C->>P: table redrawn, "You played Wild, blue" announced
```

### What each control sends

| Control | Shown when | Sends |
|---|---|---|
| A playable card | `you.playable` has it | `play`; a wild opens Choose a color first |
| Draw a card | your turn and `waitingFor` is `play` | `draw` |
| Play it, Keep it | `waitingFor` is `drawn` | `play` the drawn card, or `pass` |
| Draw 4 cards, Challenge | `waitingFor` is `challenge` | `accept`, `challenge`. **Challenge** is hidden when `lastCard` is true. A held Wild stays playable and cancels the Draw 4. |
| Choosing a color | `waitingFor` is `color` and it is your turn | `choose-color` |
| Call UNO | `you.canCallUno` | `call-uno` |
| Catch | beside the player named by `catchable` | `catch` |
| Pause | `state` is `playing` | `POST /api/game/pause` |
| Resume, End game | `state` is `paused` and you are `starter` | `resume`, or `end` after "End this game without a winner?" |

## Failure handling and security

| Situation | Client behavior |
|---|---|
| Event stream drops | `EventSource` reconnects by itself. A banner says "Reconnecting... Your seat is saved." until the next view arrives. Controls are disabled meanwhile. |
| Server restarts | Same as above. The game comes back paused (DES-001), and the Paused screen shows it. |
| An action is refused | The message for its code from DES-002 is shown near the controls. The table is not changed by the client; the next view is the truth. |
| `stale_version` | "The table changed. Check it and try again." |
| `no_session` during a game | The player is sent to Home to sign in again; their seat is kept by the server. |
| Removed while waiting | When the player was in `players` and no longer is, without having left, Home shows "You were disconnected, so you lost your place. Join again." |

- The session cookie is `HttpOnly`, so the client never reads it. Requests are same-origin and send it by default.
- Names are rendered as React text, never as HTML.
- The client shows only what the view contains, so it cannot reveal another player's cards (REQ-002-AC4). Opponents are drawn with `back.svg` and a count.

## Accessibility

The rules in DES-002, Accessibility, are met like this:

- The hand is a toolbar: one card is in the tab order, arrow keys move between cards, Enter or Space plays the selected card.
- An unplayable card can still be selected, and says why it cannot be played (DES-002, Table).
- A polite live region announces turn changes, and each `lastAction`: plays ("Arjun played Red 7"), draws (as counts), UNO calls, catches, pauses and the result.
- Dialogs trap focus, close with Escape where Cancel exists, and return focus to the card.
- Card images have alt text from `cards.ts`. The color in play shows its shape and name.
- Animations are only short transitions on hover and selection, removed under `prefers-reduced-motion`.

## Building

```mermaid
%%{init: {"theme": "base", "themeVariables": {"fontFamily": "Segoe UI, Helvetica, Arial, sans-serif", "fontSize": "14px", "primaryColor": "#EEF2FF", "primaryBorderColor": "#4F46E5", "primaryTextColor": "#1E293B", "secondaryColor": "#F1F5F9", "tertiaryColor": "#F8FAFC", "lineColor": "#64748B", "textColor": "#64748B", "clusterBkg": "#F8FAFC", "clusterBorder": "#94A3B8", "edgeLabelBackground": "#FFFFFF", "noteBkgColor": "#FFF7E6", "noteBorderColor": "#F59E0B", "noteTextColor": "#1E293B", "actorBkg": "#EEF2FF", "actorBorder": "#4F46E5", "actorTextColor": "#1E293B", "actorLineColor": "#94A3B8", "signalColor": "#64748B", "signalTextColor": "#64748B", "sequenceNumberColor": "#FFFFFF"}}}%%
flowchart LR
  N[node stage<br>npm ci, npm run build] -- "web/dist" --> G[go stage<br>go build -tags client]
  G -- "uno-server" --> R[distroless runtime]
  classDef client fill:#EEF2FF,stroke:#4F46E5,stroke-width:1.5px,color:#1E293B
  classDef app fill:#E6F8FC,stroke:#00ADD8,stroke-width:1.5px,color:#0B4F5C
  classDef good fill:#ECFDF5,stroke:#059669,stroke-width:1.5px,color:#064E3B
  class N client
  class G app
  class R good
```

- The Dockerfile gains a first stage on the official `node` image, pinned to an LTS major version. It runs `npm ci` and `npm run build` in `web/`, and the Go stage copies its `dist/` in and builds with `-tags client`.
- `package.json` and `package-lock.json` are copied before the sources, so the packages are cached between builds.
- The runtime image is unchanged: it holds only the server binary, with the client embedded (ADR-003).
- `scripts/build.sh` already builds the client when `npm` is present. `scripts/test.sh unit` also runs `npm test` in `code/web` when `npm` is present.

## Server work this needs

The client cannot work until the routes it calls do. This change implements them as DES-001 designs them, with the additions above:

| Package | Work |
|---|---|
| `internal/store` | Players, sessions, saving and loading the current game, saving a finished game's results in one transaction, history, player summaries and ranking |
| `internal/table` | Joining, leaving, starting, pausing, resuming, ending; connections and the 60-second and 24-hour timers; times to UNO and finish; one action at a time; a view per player |
| `internal/server` | The handlers, session cookies, password lockout and address rate limit, the `Origin` check, and a view per player on the event stream |

Accounts, passwords and the admin pages were added later, in [DES-005](DES-005-accounts-and-approval.md) and [DES-006](DES-006-admin-area-and-features.md).

## Testing

| Suite | Covers |
|---|---|
| Unit, Go | `internal/table` with an in-memory store: every state change, timers with a fake clock, hidden hands in every view; `internal/server` handlers with `httptest`; `internal/store` against `TEST_DATABASE_URL` |
| Unit, client | Vitest with Testing Library: which controls show for each `waitingFor`, the color dialog, the home text for each state, message lookup, time formatting, and the hand's keyboard use |
| Smoke | Home page and client assets served from the built image; sign in; event stream opens |
| UAT | Each acceptance criterion through the HTTP API with several players, against a running server. A browser suite with several players is left for later; until then the test agent checks the screens by hand in a browser after each build. |

## Requirements coverage

| Criterion | How this design meets it |
|---|---|
| REQ-001-AC1 to AC11 | Home and Waiting to start, fed by the event stream; refusals shown from their error codes |
| REQ-002-AC1 | Every player's client redraws from each view, without refreshing |
| REQ-002-AC2, AC3 | Controls follow `turn`, `waitingFor` and `playable`; a refused move shows its reason and nothing changes |
| REQ-002-AC4 | The client shows only its own view; opponents as card backs and counts |
| REQ-002-AC5 | `lastGame` opens Results for everyone |
| REQ-002-AC6 | Paused screen, with `pauseReason` |
| REQ-003-AC1 to AC5 | Past games, Results and Player pages, open without signing in |
| REQ-004-AC1 to AC5 | One sign-in form; confirmation before creating a player; lockout message |
| REQ-005-AC1 to AC4 | Ranking on Home, in the server's order and ranks |
| REQ-006-AC1 to AC6 | Times shown on Results and Player, "Not reached" for `null` |
| REQ-007-AC1 to AC11 | Paused screen with Resume and End game for the starter, missing players named |
| REQ-008-AC1 to AC5 | One view restores the table after a refresh, including a pending choice |
| REQ-009 | The table shows the server's playable cards, the color in play and each choice the rules ask for |

## Open questions

1. **App name.** DES-002 leaves the name open. The client uses the plain heading "Play cards with friends" and the page title "Card game" until a name is chosen.
