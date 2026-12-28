# API

Every route the server registers, kept by `design-agent`. The designs hold the details: this page is the one place to look a route up. It describes the code at the commit that last changed it.

- Requests and responses are JSON, at most 4 KB per request. A `204` has no body.
- The `uno_session` cookie identifies the player.
- An error is `{"error": "code", "message": "text for the player"}`.
- Errors any route may give are not repeated below: `400 invalid_request` for a body that cannot be read, `404 not_found` for a bad `{id}`, `500 internal` and `503 unavailable`.
- Requests that change something are refused with `403 invalid_request` when their `Origin` is another site.

## Who may call

| Who | Means | Refused with |
|---|---|---|
| Anyone | No account needed | |
| Signed in | Any account, also one that is waiting or must choose a password | `401 no_session` |
| Player | An account an admin has accepted | `401 no_session`; `403 must_choose_password`, `blocked` or `not_accepted` |
| History | Anyone, or a Player only when the Public history feature is off | As for Player |
| Admin | An accepted admin | `401 no_session`; `403 must_choose_password` or `not_admin` |
| Open admin area | An admin who entered their password at most 4 hours ago and used the area in the last 30 minutes | As for Admin; `401 admin_password_needed` |

## Accounts

Details: [DES-005, Interfaces](features/DES-005-accounts-and-approval.md#interfaces).

| Method and path | Who | What it does | Errors |
|---|---|---|---|
| `POST /api/players` | Anyone | Sign up with `{name, password}`. `201` with a waiting account. | 400 `invalid_name`, `weak_password`; 403 `sign_ups_closed`, `sign_ups_full`; 409 `name_taken`, `name_too_similar`, `already_changed`; 429 `too_many_sign_ups` |
| `POST /api/session` | Anyone | Sign in with `{name, password}` | 400 `invalid_name`; 401 `wrong_password`; 403 `blocked`, `pin_ended`, `password_ended`; 404 `unknown_name`; 409 `already_changed`; 429 `too_many_attempts` |
| `GET /api/session` | Signed in | The account | |
| `DELETE /api/session` | Anyone | Sign out | |
| `PUT /api/session/password` | Signed in | Choose a password with `{current, new}`. Ends the player's other sessions and replaces this one's cookie. | 400 `weak_password`; 401 `wrong_password`; 403 `pin_ended`, `password_ended`; 409 `already_changed`; 429 `too_many_attempts` |

## Live updates

| Method and path | Who | What it does |
|---|---|---|
| `GET /api/events` | Anyone | A stream of server-sent events: `account`, `features`, then a `view` after every change ([ADR-002](decisions/ADR-002-server-sent-events.md)). The view is in [DES-001, Table view](architecture/DES-001-system-architecture.md#table-view), with more fields in [DES-003](features/DES-003-web-client.md#interfaces) and [DES-004](features/DES-004-card-themes.md). `429 too_many_streams` when [too many are open](features/DES-005-accounts-and-approval.md#limits-against-floods). |

## History and ranking

Details: [DES-003, History shapes](features/DES-003-web-client.md#history-shapes).

| Method and path | Who | What it does | Errors |
|---|---|---|---|
| `GET /api/games?before=` | History | Finished games, newest first, 20 at a time | 400 `invalid_request` |
| `GET /api/games/{id}` | History | One finished game with every player's result | 404 `not_found` |
| `GET /api/players/{id}` | History | A player's summary and games | 404 `not_found` |
| `GET /api/ranking` | History | All players with finished games, in order | |

## The game

Details: [DES-001, Interfaces](architecture/DES-001-system-architecture.md#interfaces), and [DES-004](features/DES-004-card-themes.md#change-the-theme) for the theme. Each answers `204`, and everyone gets a new view. All but `join` answer `403 not_in_game` to a player without a seat, and all answer `503 unavailable` when the game could not be saved.

| Method and path | Who | What it does | Errors |
|---|---|---|---|
| `POST /api/game/join` | Player | Join while waiting, or return to your seat | 409 `game_started`, `game_full` |
| `POST /api/game/leave` | Player | Leave. During a game, this pauses it and keeps the seat. | |
| `POST /api/game/start` | Player who joined first | Start the game | 403 `not_starter`; 409 `game_started`, `not_enough_players` |
| `POST /api/game/pause` | Player | Pause | 409 `game_paused` |
| `POST /api/game/resume` | Player who started | Resume, with everyone connected | 403 `not_starter`; 409 `game_paused`, `players_missing` |
| `POST /api/game/end` | Player who started | End a paused game without a winner | 403 `not_starter`; 409 `game_paused` |
| `POST /api/game/actions` | Player | Play, draw, challenge, call UNO and the other [actions](architecture/DES-001-system-architecture.md#actions) | 400 `invalid_request`; 409 `not_your_turn`, `illegal_move`, `stale_version`, `game_paused` |
| `POST /api/game/theme` | Player who holds the theme choice | Change the cards with `{theme}` | 400 `invalid_request`; 403 `not_starter`, `feature_off` |

## Admin area

Details: [DES-006, Interfaces](features/DES-006-admin-area-and-features.md#interfaces). Answers are never stored by the browser.

| Method and path | Who | What it does | Errors |
|---|---|---|---|
| `POST /api/admin/session` | Admin | Open the admin area with `{password}` | 401 `wrong_password`; 429 `too_many_attempts` |
| `DELETE /api/admin/session` | Admin | Close it | |
| `GET /api/admin/users?search=&after=` | Open admin area | Users, 50 at a time, waiting ones first. `sample` marks the real sample users. | 400 `invalid_request` |
| `POST /api/admin/users/{id}/accept` | Open admin area | Accept a waiting player | 409 `already_changed` |
| `POST /api/admin/users/{id}/decline` | Open admin area | Decline and delete a waiting account | 409 `already_changed` |
| `POST /api/admin/users/{id}/block` | Open admin area | Block a player and take them off the table | 403 `is_admin`; 409 `already_changed` |
| `POST /api/admin/users/{id}/unblock` | Open admin area | Unblock a player | 409 `already_changed` |
| `POST /api/admin/users/{id}/reset-password` | Open admin area | Make a temporary password, shown once, that works for 3 days | 403 `is_admin`; 409 `already_changed` |
| `GET /api/admin/game` | Open admin area | The current game, never its cards | |
| `POST /api/admin/game/end` | Open admin area | End the game with `{startedAt}` | 409 `already_changed` |
| `GET /api/admin/features` | Open admin area | Every feature with its value and last change | |
| `PUT /api/admin/features/{id}` | Open admin area | Turn a feature on or off with `{on}` | 404 `not_found` |
| `GET /api/admin/activity?before=` | Open admin area | What admins changed, newest first, 50 at a time | 400 `invalid_request` |
| `GET /api/admin/security?before=` | Open admin area | Who signed up and in or failed to, with the address, and the games played, newest first, 50 at a time | 400 `invalid_request` |

## Health

| Method and path | Who | What it does |
|---|---|---|
| `GET /healthz` | Anyone | `200` when the server can reach the database, otherwise `503` |

Any other path under `/api` answers `404 not_found`, and a wrong method answers `405 invalid_request`.
