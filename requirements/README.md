# Requirements

What the game must do. Each feature is one requirement with numbered acceptance criteria, and cites the [knowledge base](../knowledge-base/README.md) for game rules. Maintained by `requirements-agent`.

## Contents

| Path | Purpose |
|---|---|
| [`inbox/`](inbox/README.md) | Raw asks, in any form. Kept unchanged as the source. |
| [`features/`](features/README.md) | One structured requirement per file |
| [`templates/requirement.md`](templates/requirement.md) | Starting point for a requirement |

## Status

`Draft` -> `Approved` -> `Implemented` -> `Verified` (or `Rejected`). Only the project owner approves.

## Index

| ID | Title | Priority | Status |
|---|---|---|---|
| [REQ-001](features/REQ-001-join-game.md) | Join a game | Must | Approved |
| [REQ-002](features/REQ-002-play-game.md) | Play a multiplayer game | Must | Approved |
| [REQ-003](features/REQ-003-game-history.md) | Game history and player performance | Must | Approved |
| [REQ-004](features/REQ-004-player-identity.md) | Recognize returning players | Must | Approved |
| [REQ-005](features/REQ-005-player-ranking.md) | Player ranking | Must | Approved |
| [REQ-006](features/REQ-006-player-times.md) | Record player times | Must | Approved |
| [REQ-007](features/REQ-007-pause-and-resume.md) | Pause and resume a game | Must | Approved |
| [REQ-008](features/REQ-008-survive-refresh.md) | Keep the game after a browser refresh | Must | Approved |
| [REQ-009](features/REQ-009-card-rules.md) | Card rules | Must | Approved |
| [REQ-010](features/REQ-010-card-themes.md) | Card themes | Should | Approved |
| [REQ-011](features/REQ-011-sign-up-approval.md) | Approve new sign-ups | Must | Approved |
| [REQ-012](features/REQ-012-admin-area.md) | Admin area and user management | Must | Approved |
| [REQ-013](features/REQ-013-feature-flags.md) | Feature flags | Must | Approved |
| [REQ-014](features/REQ-014-sample-users.md) | Sample users | Should | Approved |

[Traceability](../design/traceability.md) maps every criterion to its design, code and tests.
