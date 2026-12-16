# DES-004: Card themes

- **Status:** Draft
- **Requirements:** REQ-010
- **Decisions:** [ADR-007](../decisions/ADR-007-pregenerated-theme-images.md)

## Overview

Each game has one card theme. The player who can start the game picks it, can change it at any time, including during the game, and everyone at the table sees the same cards. The server keeps the theme in the table's saved state, so it survives a refresh, a pause and a restart, and adds it to the game's history when the game finishes. A player's last pick is remembered and selected again the next time they are the starting player.

A theme changes only the card images. Rules, card IDs, alt text and the table layout are unchanged (REQ-010, Out).

| ID | Name | Look (REQ-010, Themes) |
|---|---|---|
| `classic` | Classic | The reference deck. The default. |
| `bold-pop` | Bold Pop | Full-bleed flat color, white border, big outlined numerals, a center panel in the color's shape |
| `retro-comic` | Retro Comic | Cream paper, halftone dots, ink outlines, faded print colors |
| `neon-night` | Neon Night | Near-black cards with glowing outlines |

The artwork comes from the reference deck generator (`knowledge-base/card-deck/generate.py --theme`), so every theme keeps the deck's rules: the left stripe shows color and value, each color has its own shape, and 6 and 9 are underlined. 

![The four themes](../../knowledge-base/card-deck/themes/themes-preview.png)

**Bold Pop departs from REQ-010's Themes table in one point:** its center panel is the color's shape in a darker tint, ringed in white and black, not a white panel, because a white numeral on a white panel is hard to read at hand size. This needs the owner's decision; if accepted, the Themes row of REQ-010 is updated to match.

## Who can change the theme

The *theme holder* is the only player who can change it:

- While the game waits to start, the holder is the starter (the player who joined first, or the next one when they leave, REQ-001-AC11).
- During a game, playing or paused, the holder is the starter while they are connected. When the starter has left or lost their connection, the holder is the first connected player in join order (REQ-010-AC15). When the starter comes back, they are the holder again.
- With nobody connected there is no holder, and the theme stays as it is.

"Left the game" in REQ-010-AC15 is read this way because a player who leaves a game in progress keeps their seat (DES-001, Interfaces): they are not connected, so the next player takes over until they return.

## Components

```mermaid
%%{init: {"theme": "base", "themeVariables": {"fontFamily": "Segoe UI, Helvetica, Arial, sans-serif", "fontSize": "14px", "primaryColor": "#EEF2FF", "primaryBorderColor": "#4F46E5", "primaryTextColor": "#1E293B", "secondaryColor": "#F1F5F9", "tertiaryColor": "#F8FAFC", "lineColor": "#64748B", "textColor": "#64748B", "clusterBkg": "#F8FAFC", "clusterBorder": "#94A3B8", "edgeLabelBackground": "#FFFFFF", "noteBkgColor": "#FFF7E6", "noteBorderColor": "#F59E0B", "noteTextColor": "#1E293B", "actorBkg": "#EEF2FF", "actorBorder": "#4F46E5", "actorTextColor": "#1E293B", "actorLineColor": "#94A3B8", "signalColor": "#64748B", "signalTextColor": "#64748B", "sequenceNumberColor": "#FFFFFF"}}}%%
flowchart LR
  subgraph Client[code/web/src]
    PICK[ThemePicker] --> THEMES[themes.ts<br>ids, names, image paths]
    CARD[Card] --> THEMES
    TABLE[Lobby, Table] --> PICK
    TABLE --> CARD
    RES[Results] --> THEMES
  end
  subgraph Server[code/internal]
    API[server<br>POST /api/game/theme] --> TBL[table<br>theme, holder]
    TBL --> TH[theme<br>valid ids]
    TBL --> ST[store<br>players.theme, games.theme]
  end
  PICK -- "fetch" --> API
  TBL -- "view.theme, view.themeHolder" --> TABLE
  ST --> DB[(PostgreSQL)]
  GEN[generate.py --all-themes] -. "public/themes/id/*.svg" .-> CARD
  classDef client fill:#EEF2FF,stroke:#4F46E5,stroke-width:1.5px,color:#1E293B
  classDef app fill:#E6F8FC,stroke:#00ADD8,stroke-width:1.5px,color:#0B4F5C
  classDef db fill:#EAF0F7,stroke:#336791,stroke-width:1.5px,color:#1E3A5F
  classDef kb fill:#ECFDF5,stroke:#059669,stroke-width:1.5px,color:#064E3B
  class PICK,THEMES,CARD,TABLE,RES client
  class API,TBL,TH,ST app
  class DB db
  class GEN kb
```

| Where | Work |
|---|---|
| `internal/theme` (new) | The theme IDs, `Default` (`classic`) and `Valid(id)`. The server's only list of themes. |
| `internal/table` | `Theme` in the saved snapshot; `SetTheme`; the holder rule; the theme in each view; the starter's remembered theme when the starter changes while waiting; the theme passed to `FinishGame` |
| `internal/store` | Migration `002_card_themes.sql`; `PlayerTheme`, `SetPlayerTheme`; `theme` in `FinishGame` and the history queries |
| `internal/server` | The `POST /api/game/theme` handler; `theme` in the history responses |
| `web/src/themes.ts` (new) | The four themes with names, and `cardSrc(theme, card)`. An unknown ID gives Classic (REQ-010-AC12). |
| `web/src/components/Card.tsx` | Takes the image from `cardSrc` with the theme of the current view, through a React context set by the Play screens |
| `web/src/components/ThemePicker.tsx` (new) | The theme choice described under Screens |
| `web/src/screens/Lobby.tsx`, `Table.tsx` | Show the theme; the holder gets the **Cards** button |
| `web/src/screens/History.tsx` | Results shows the theme's name |
| `web/public/themes/<id>/` (new) | The images of each theme other than Classic, generated and committed ([ADR-007](../decisions/ADR-007-pregenerated-theme-images.md)) |

Classic keeps its images at `/cards/<id>.svg` (DES-003, Assets), so nothing that exists moves. The other themes are at `/themes/<theme>/<id>.svg`.

## Data and states

```mermaid
%%{init: {"theme": "base", "themeVariables": {"fontFamily": "Segoe UI, Helvetica, Arial, sans-serif", "fontSize": "14px", "primaryColor": "#EEF2FF", "primaryBorderColor": "#4F46E5", "primaryTextColor": "#1E293B", "secondaryColor": "#F1F5F9", "tertiaryColor": "#F8FAFC", "lineColor": "#64748B", "textColor": "#64748B", "clusterBkg": "#F8FAFC", "clusterBorder": "#94A3B8", "edgeLabelBackground": "#FFFFFF", "noteBkgColor": "#FFF7E6", "noteBorderColor": "#F59E0B", "noteTextColor": "#1E293B", "actorBkg": "#EEF2FF", "actorBorder": "#4F46E5", "actorTextColor": "#1E293B", "actorLineColor": "#94A3B8", "signalColor": "#64748B", "signalTextColor": "#64748B", "sequenceNumberColor": "#FFFFFF"}}}%%
erDiagram
  PLAYER ||--o{ RESULT : earns
  GAME ||--|{ RESULT : has
  PLAYER {
    bigint id
    text name
    text pin_hash
    text theme "new: last pick, null if never"
  }
  GAME {
    bigint id
    timestamptz started_at
    timestamptz ended_at
    bigint played_ms
    text theme "new: theme at the end, default classic"
  }
```

- Migration `002_card_themes.sql` adds `players.theme TEXT` (null) and `games.theme TEXT NOT NULL DEFAULT 'classic'`, so games played before this change show Classic.
- The table's snapshot, saved in `current_game.state`, gains `"theme": "neon-night"`. A refresh, a restart or a resume shows the latest theme (REQ-010-AC7, AC14).
- When a game finishes, `games.theme` gets the theme in use at that moment (REQ-010-AC14).
- Any stored ID that `theme.Valid` does not know, in the snapshot, `players.theme` or `games.theme`, is treated as `classic` (REQ-010-AC12). Stored values are never rewritten, so a theme that comes back shows again.

```mermaid
%%{init: {"theme": "base", "themeVariables": {"fontFamily": "Segoe UI, Helvetica, Arial, sans-serif", "fontSize": "14px", "primaryColor": "#EEF2FF", "primaryBorderColor": "#4F46E5", "primaryTextColor": "#1E293B", "secondaryColor": "#F1F5F9", "tertiaryColor": "#F8FAFC", "lineColor": "#64748B", "textColor": "#64748B", "clusterBkg": "#F8FAFC", "clusterBorder": "#94A3B8", "edgeLabelBackground": "#FFFFFF", "noteBkgColor": "#FFF7E6", "noteBorderColor": "#F59E0B", "noteTextColor": "#1E293B", "actorBkg": "#EEF2FF", "actorBorder": "#4F46E5", "actorTextColor": "#1E293B", "actorLineColor": "#94A3B8", "signalColor": "#64748B", "signalTextColor": "#64748B", "sequenceNumberColor": "#FFFFFF"}}}%%
stateDiagram-v2
  [*] --> Waiting: theme = starter's last pick, or classic
  Waiting --> Waiting: holder picks a theme; starter changes, theme = new starter's last pick
  Waiting --> Playing: start, theme kept
  Playing --> Playing: holder picks a theme
  Playing --> Paused
  Paused --> Paused: holder picks a theme
  Paused --> Playing
  Playing --> [*]: finished, games.theme saved
  Paused --> [*]: ended, nothing saved
  classDef client fill:#EEF2FF,stroke:#4F46E5,stroke-width:1.5px,color:#1E293B
  classDef good fill:#ECFDF5,stroke:#059669,stroke-width:1.5px,color:#064E3B
  classDef wait fill:#FFF7E6,stroke:#F59E0B,stroke-width:1.5px,color:#78350F
  class Waiting client
  class Playing good
  class Paused wait
```

- An empty table, after a game or when the last waiting player leaves, has the theme `classic` (REQ-010-AC4).
- Every pick by the holder also sets that player's `players.theme` (REQ-010-AC5). The table saves the game first; if saving the player's pick fails, the change still stands and the error is logged.
- A theme change makes a new view version but not a new move version, like a connection change (DES-001 table code, `MoveVersion`). An action a player chose just before the change is not refused as stale, and nothing about the game, turn, hands or timers changes (REQ-010-AC8).
- `lastAction` is not changed by a theme change, so the last move's announcement and a challenge's outcome stay on screen.

## Interfaces

### Change the theme

| Method and path | Body | Response |
|---|---|---|
| `POST /api/game/theme` | `{"theme": "neon-night"}` | `204`; every player gets a new view |

| Status | Code | When |
|---|---|---|
| 400 | `invalid_request` | The ID is not a theme. Message: "That card theme does not exist." |
| 401 | `no_session` | Not signed in |
| 403 | `not_in_game` | Not seated at the table |
| 403 | `not_starter` | Seated but not the holder. Message: "Only Maya can change the cards now.", naming the holder |
| 503 | `unavailable` | The game could not be saved |

Picking the theme already in use answers `204` and changes nothing. It is allowed while waiting, playing or paused. The request needs no `version`: the last pick wins.

### Two fields in the table view

| Field | Meaning |
|---|---|
| `theme` | The table's theme ID. Sent to everyone, visitors included. |
| `themeHolder` | The player who can change it, or `null`. Sent to seated players. |

### History

`GET /api/games` items and `GET /api/games/{id}` gain `"theme": "bold-pop"`. The client shows the name from `themes.ts`, or Classic for an unknown ID.

## Flow

```mermaid
%%{init: {"theme": "base", "themeVariables": {"fontFamily": "Segoe UI, Helvetica, Arial, sans-serif", "fontSize": "14px", "primaryColor": "#EEF2FF", "primaryBorderColor": "#4F46E5", "primaryTextColor": "#1E293B", "secondaryColor": "#F1F5F9", "tertiaryColor": "#F8FAFC", "lineColor": "#64748B", "textColor": "#64748B", "clusterBkg": "#F8FAFC", "clusterBorder": "#94A3B8", "edgeLabelBackground": "#FFFFFF", "noteBkgColor": "#FFF7E6", "noteBorderColor": "#F59E0B", "noteTextColor": "#1E293B", "actorBkg": "#EEF2FF", "actorBorder": "#4F46E5", "actorTextColor": "#1E293B", "actorLineColor": "#94A3B8", "signalColor": "#64748B", "signalTextColor": "#64748B", "sequenceNumberColor": "#FFFFFF"}}}%%
sequenceDiagram
  autonumber
  participant H as Holder's client
  participant S as Server
  participant DB as PostgreSQL
  participant O as Other clients
  rect rgb(238, 242, 255)
  H->>S: POST /api/game/theme {theme: neon-night}
  S->>S: holder? valid id?
  S->>DB: save current_game (theme)
  S->>DB: players.theme = neon-night
  S-->>H: 204
  end
  rect rgb(236, 253, 245)
  S-->>H: event: view, theme neon-night
  S-->>O: event: view, theme neon-night
  O->>O: cards redrawn from /themes/neon-night/, "The cards changed to Neon Night." announced
  end
```

## Screens

The screens of DES-002 gain one control. DES-002 itself is not changed.

- **Waiting to start and Table:** a small line near the top: "Cards: Neon Night". For the holder it is a button, **Cards: Neon Night**, that opens the theme choice. Others see it as text (REQ-010-AC3, AC13).
- **Theme choice:** a dialog titled "Choose the cards". One radio option per theme: its name and a row of four preview cards (red 7, yellow skip, wild, back) in that theme. The theme in use is checked (REQ-010-AC1). **Use these cards** sends the pick; **Cancel** closes. It traps focus and closes with Escape, like the other dialogs (DES-003, Accessibility).
- **When the theme changes:** every client draws the cards from the new images at once and announces "The cards changed to Neon Night." in the live region. A dialog that is open stays open.
- **Results:** "Cards: Bold Pop" under the game's times (REQ-010-AC9).
- **Color in play:** unchanged. The color badge with its shape and name is drawn by the client, not by a theme, so a wild card's chosen color reads the same in every theme (REQ-010-AC11).

The browser fetches a theme's images when they are first shown. Each image is at most a few KB, so a change shows within a second on a normal connection; the picker's previews also warm the cache.

## Failure handling and security

| Situation | Behavior |
|---|---|
| Saving the game fails | `503 unavailable`, the theme stays as it was (as for any move) |
| Saving the player's pick fails | The table change stands; the error is logged; the next game may select their previous pick |
| An image fails to load | The card shows its alt text, as today |
| An unknown theme in the saved game, a player row or the history | Classic is used (REQ-010-AC12) |

- The theme ID is checked against `internal/theme` before it is stored or used in a path, so a request cannot point the client at another file.
- Only seated players can change it, and only the holder; the check is on the server.

## Testing

| Suite | Covers |
|---|---|
| Unit, Go `internal/table` | Holder rule while waiting, playing and paused, with the starter connected and gone; refusals; the theme kept on start, refresh and restore; a change that keeps `MoveVersion`; the remembered pick when the starter changes; unknown IDs falling back; the theme passed to `FinishGame` |
| Unit, Go `internal/server` | `POST /api/game/theme` status codes; `theme` in history responses |
| Store, PostgreSQL | Migration 002; `PlayerTheme` and `SetPlayerTheme`; `games.theme` saved and read |
| Unit, Go `internal/theme` | Every non-classic ID has all 55 images in `web/public/themes/<id>/`, with the same `<title>` as the Classic image |
| Unit, client | `cardSrc` for each theme and for an unknown ID; the **Cards** button only for the holder; the picker marks the current theme |
| UAT | REQ-010 criteria through the HTTP API with three players: pick while waiting, start, change mid-game, holder hand-over, refresh, finish and read the history |
| By hand, after each build | The picker and each theme in a browser, and an overlapping hand in each theme |

## Requirements coverage

| Criterion | How this design meets it |
|---|---|
| REQ-010-AC1 | Theme choice dialog with names and preview cards, current one checked |
| REQ-010-AC2 | `POST /api/game/theme` while waiting; every view carries `theme` |
| REQ-010-AC3 | Holder rule on the server; others see text, not a button |
| REQ-010-AC4 | `classic` when the starter has no `players.theme` |
| REQ-010-AC5 | Every pick sets `players.theme`; a new starter's pick is selected |
| REQ-010-AC6 | One `theme` per table; `Card` draws every card, backs included, from it |
| REQ-010-AC7 | `theme` in the saved snapshot and in every view |
| REQ-010-AC8 | Allowed while playing; new view version, same move version; game untouched |
| REQ-010-AC9 | `games.theme`; Results shows its name |
| REQ-010-AC10 | Images from the reference generator, which keeps stripe, shapes and underlines; alt text from `cards.ts`; test compares titles |
| REQ-010-AC11 | The color badge is not themed |
| REQ-010-AC12 | `theme.Valid` on the server and `themes.ts` on the client fall back to Classic |
| REQ-010-AC13 | Holder rule on the server; others see text |
| REQ-010-AC14 | Latest theme in the snapshot; saved to `games.theme` at the finish |
| REQ-010-AC15 | Holder is the first connected player in join order when the starter is gone |

## Open questions

1. None.
