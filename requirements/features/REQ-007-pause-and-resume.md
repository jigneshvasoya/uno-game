# REQ-007: Pause and resume a game

- **Status:** Approved by the project owner, 2026-12-15; the change to AC11 approved [2026-12-28](../inbox/2026-12-28-admin-and-passwords-approval.md)
- **Priority:** Must
- **Source:** [First version](../inbox/2026-12-15-first-version.md), [answers](../inbox/2026-12-15-answers.md), [admin ask](../inbox/2026-12-28-admin-and-sign-up-approval.md)
- **Depends on:** REQ-002, REQ-008

## User story

As a player, I want to pause a game and resume it later, so that we do not lose our progress.

## Scope

**In:** pausing, staying paused, and resuming from the same point.

**Out:** none.

## Acceptance criteria

- **REQ-007-AC1:** Given a game in progress, when it is paused, then every player sees that it is paused.
- **REQ-007-AC2:** Given a paused game, when anyone tries to play or draw a card, then it is refused.
- **REQ-007-AC3:** Given a paused game, when it is resumed, then hands, piles, color, direction, scores and turn are exactly as they were.
- **REQ-007-AC4:** Given a paused game, when every player closes their browser and returns later, then it can still be resumed.
- **REQ-007-AC5:** Given a paused game, when a new person tries to join, then they are refused.
- **REQ-007-AC6:** Given a game in progress, when any player pauses it, then it pauses.
- **REQ-007-AC7:** Given a paused game with every player connected, when the player who started it resumes it, then play continues. Nobody else can resume it.
- **REQ-007-AC8:** Given a paused game with a player missing, when someone tries to resume it, then it is refused and the missing players are named.
- **REQ-007-AC9:** Given a game has been paused for 24 hours, when that time is reached, then it ends without a winner and a new game can begin.
- **REQ-007-AC10:** Given a game in progress or paused, when the server restarts, then the game can be resumed from its last state.
- **REQ-007-AC11:** Given a paused game, when the player who started it ends it, then it ends without a winner and a new game can begin. Nobody else can end it, except an admin (REQ-012-AC11).

## Non-functional needs

The game must be stored after every move, so a restart loses nothing.

## Decisions

- Any player can pause. The player who started the game resumes it, once everyone is back.
- A pause lasts up to 24 hours.
- A game survives a server restart.
- The player who started a game can end it early while it is paused. An admin can end any game.

## Open questions

- none
