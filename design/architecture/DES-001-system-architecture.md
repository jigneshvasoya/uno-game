# DES-001: System architecture

- **Status:** Draft
- **Requirements:** none yet; see [Assumed scope](#assumed-scope)
- **Decisions:** [ADR-001](../decisions/ADR-001-in-memory-state.md), [ADR-002](../decisions/ADR-002-server-sent-events.md), [ADR-003](../decisions/ADR-003-plain-web-client.md), [ADR-004](../decisions/ADR-004-no-accounts.md)

## Overview

One Go program serves the web client and runs every game. Players create or join a room with a code. The server holds the game state, checks each move and sends every player their own view of the table.

Game rules are still undecided, so they are kept apart from everything else. Each open rule is a setting, and choosing a baseline later should not change the rest of the design.

## Assumed scope

No requirement has been approved yet. This design assumes the points below. They must become approved requirements before implementation starts.

| # | Assumption |
|---|---|
| 1 | Friends play privately by sharing a room code. There is no public matchmaking. |
| 2 | Players choose a name and need no account. |
| 3 | A room holds 2 to 10 players, as in [Mattel 42001pr](../../knowledge-base/notes/mattel-42001pr.md). |
| 4 | Nobody can join a game that has started. |
| 5 | Only people play; there are no computer players. |
| 6 | Games are lost if the server restarts. |
| 7 | It works in current phone and desktop browsers. |
| 8 | No chat, player history or rankings. |

## Components

```mermaid
flowchart LR
  subgraph Browser
    UI[Web client]
  end
  subgraph Server[Go server]
    HTTP[internal/server<br>HTTP, sessions, events]
    ROOM[internal/room<br>rooms, players, timers]
    GAME[internal/game<br>rules and scoring]
    WEB[web<br>embedded client and cards]
  end
  UI -- "actions: POST" --> HTTP
  HTTP -- "table view: event stream" --> UI
  WEB --> HTTP
  HTTP --> ROOM --> GAME
```

| Component | Responsibility |
|---|---|
| `internal/game` | Deck, legal moves, card effects, scoring. No HTTP, clock or storage; takes its random source as input. |
| `internal/room` | Creates and expires rooms, applies one action at a time, tracks who is connected, builds each player's view. |
| `internal/server` | Routes, session cookies, input checks, rate limits, event streams. |
| `web` | HTML, CSS, JavaScript and card images, embedded in the program. |

Card images and `deck.json` are generated into `code/web/cards/` with the `uno-card-deck` skill.

## Data model and state

```mermaid
classDiagram
  Room "1" --> "1..10" Player
  Room "1" --> "0..1" Game
  Game "1" --> "1" RuleSet
  Room : code
  Room : hostID
  Room : version
  Room : lastActive
  Player : id
  Player : name
  Player : tokenHash
  Player : connected
  Game : hands
  Game : drawPile
  Game : discardPile
  Game : currentColor
  Game : turn and direction
  Game : scores
  RuleSet : open rules as settings
```

```mermaid
stateDiagram-v2
  [*] --> Lobby: create room
  Lobby --> Playing: host starts
  Playing --> RoundOver: a hand is empty
  RoundOver --> Playing: host starts next round
  RoundOver --> GameOver: winning score reached
  GameOver --> Lobby: host plays again
  Lobby --> [*]: room expires
  Playing --> [*]: room expires
  RoundOver --> [*]: room expires
  GameOver --> [*]: room expires
```

Within a turn, the game also waits for a choice when a drawn card can be played, or when a Wild Draw 4 can be challenged.

- A lock per room means that only one action changes a game at a time. `version` goes up with every change.
- The game engine is one function: current state and action in, new state or error out.
- Cards use the IDs from `deck.json`. Two copies of a card are interchangeable, so copies need no IDs of their own.

### Rules kept as settings

| Setting | Sources | Answer |
|---|---|---|
| Penalty for a missed UNO call | 4 cards in Mattel 42001pr; 2 in the Geeky Hobbies guide | Parked |
| Wild turned up to start | Redraw, or first player picks the color | Parked |
| First player's turn after a starting Draw 2 | Guide says it is lost; Mattel does not say | Parked |
| Whether a held Wild makes a Wild Draw 4 illegal | Guide says most versions do; Mattel does not say | Parked |
| Winning score and scoring method | 500 in both; lowest-total variant exists | Parked |
| Deck | 108 cards in the reference deck | Parked |

The server will not have default answers for parked rules. They are set once the requirements are approved.

## Interfaces

Requests and responses use JSON. The session cookie identifies the player.

| Method and path | Purpose | Success |
|---|---|---|
| `POST /api/rooms` | Create a room: `{name}` | 201 `{code}` |
| `POST /api/rooms/{code}/players` | Join: `{name}` | 201 |
| `DELETE /api/rooms/{code}/players/me` | Leave | 204 |
| `POST /api/rooms/{code}/start` | Start a game, next round or rematch (host) | 204 |
| `POST /api/rooms/{code}/actions` | Take a game action | 204 |
| `GET /api/rooms/{code}/events` | Stream of table views | 200, event stream |
| `GET /healthz` | Health check (exists) | 200 |

### Actions

| `type` | Extra fields | When |
|---|---|---|
| `play` | `card`, `color` for wild cards | Your turn |
| `draw` | | Your turn |
| `pass` | | After drawing a playable card |
| `challenge`, `accept` | | You must answer a Wild Draw 4 |
| `call-uno` | | Before playing your second-to-last card |
| `catch` | `player` | That player missed the call |

`play`, `draw`, `pass`, `challenge` and `accept` also send the `version` the player saw, so a double click cannot act twice. `call-uno` and `catch` omit it, because other players may act at the same moment; the server judges them in the order they arrive.

### Table view

Every change sends each player a complete view, not a list of changes. A player who reconnects is therefore up to date after one message.

```json
{
  "version": 42,
  "phase": "playing",
  "you": { "id": "p1", "hand": ["red-2", "wild"], "playable": ["red-2", "wild"] },
  "players": [
    { "id": "p1", "name": "Maya", "cards": 2, "connected": true },
    { "id": "p2", "name": "Arjun", "cards": 5, "connected": true }
  ],
  "host": "p1",
  "turn": "p1",
  "direction": 1,
  "discard": "red-7",
  "color": "red",
  "drawPile": 61,
  "waitingFor": "play",
  "scores": { "p1": 125, "p2": 64 }
}
```

### Errors

The body is `{"error": "code", "message": "text for the player"}`.

| Status | Codes |
|---|---|
| 400 | `invalid_request`, `invalid_name` |
| 401 | `no_session` |
| 403 | `not_host`, `not_in_room` |
| 404 | `room_not_found` |
| 409 | `room_full`, `game_started`, `not_enough_players`, `not_your_turn`, `illegal_move`, `stale_version` |
| 429 | `too_many_requests` |

## Flow

```mermaid
sequenceDiagram
  participant M as Maya
  participant S as Server
  participant A as Arjun
  M->>S: POST /api/rooms
  S-->>M: 201 code K7M2QX, session cookie
  M->>S: GET events
  A->>S: POST /api/rooms/K7M2QX/players
  S-->>A: 201, session cookie
  A->>S: GET events
  S-->>M: view: Arjun joined
  M->>S: POST start
  S-->>M: view with Maya's hand
  S-->>A: view with Arjun's hand
  M->>S: POST action: play red-7, version 5
  alt legal
    S-->>M: 204, then new view
    S-->>A: new view
  else illegal or out of date
    S-->>M: 409 with the reason
  end
```

## Failure handling and security

| Situation | Handling |
|---|---|
| Connection drops | The browser reconnects and receives the current view. The player keeps their seat and shows as offline. |
| Offline player's turn | See question 1 |
| Host leaves | The connected player who joined earliest becomes host |
| Player leaves during a game | See question 4. If one player remains, the game ends. |
| Room is idle | Removed after 60 minutes without an action |
| Server restarts | Rooms are lost; players see a message and can create a new room |

- **Hidden cards:** views are built per player and never contain another hand or the draw pile's contents. A test must check this for every action.
- **Shuffling:** uses `crypto/rand` in production and a fixed source in tests.
- **Sessions:** random 128-bit token in an `HttpOnly`, `SameSite=Lax` cookie, also `Secure` over HTTPS. The server stores only its hash.
- **Room codes:** 6 characters, without look-alikes such as 0 and O. Joining is rate limited to prevent guessing.
- **Input:** request bodies are limited to 4 KB, names to 20 characters, and names are shown only as text. Changes from other sites are refused by checking `Origin`.

## Testing

| Suite | Covers |
|---|---|
| Unit | Every rule and setting, with a fixed shuffle; concurrent actions in one room |
| Smoke | Health, home page, creating a room |
| UAT | Each acceptance criterion through the HTTP interface |
| Regression | Each fixed defect |

## Requirements coverage

Empty until requirements are approved.

| Criterion | How this design meets it |
|---|---|

## Open questions

1. **What happens when it is an offline player's turn?** Suggested: wait 60 seconds, then draw a card and pass for them.
2. **Is it acceptable to lose games when the server restarts?** Suggested: yes, for the first version.
3. **Where will it run?** Suggested: one Docker container behind HTTPS. The design does not support several copies at once.
4. **What happens to a player's cards when they leave?** The rule sources do not say. Suggested: return them to the bottom of the draw pile.
