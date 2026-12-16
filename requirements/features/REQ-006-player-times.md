# REQ-006: Record player times

- **Status:** Approved by the project owner, 2026-12-15
- **Priority:** Must
- **Source:** [First version](../inbox/2026-12-15-first-version.md), [answers](../inbox/2026-12-15-answers.md)
- **Depends on:** REQ-002

## User story

As a player, I want my times recorded, so that I can see how fast I play.

## Scope

**In:** time to reach UNO and time to finish, for each player in each game.

**Out:** time limits on turns.

## Acceptance criteria

- **REQ-006-AC1:** Given a started game, when a player first has one card left, then the time since the start is recorded as their time to UNO.
- **REQ-006-AC2:** Given a started game, when a player plays their last card, then the time since the start is recorded as their finishing time.
- **REQ-006-AC3:** Given a player never reaches one of these points, when the game ends, then that time is shown as not reached, not as zero.
- **REQ-006-AC4:** Given a finished game, when anyone opens its history, then they see the recorded times.
- **REQ-006-AC5:** Given a game was paused, when times are recorded, then paused time is not counted.
- **REQ-006-AC6:** Given a player reached one card and then drew more, when they reach one card again, then their first time to UNO is kept.

## Non-functional needs

Times are measured by the server, to the second.

## Decisions

- Both times are recorded: time to reach one card, and time to finish.
- The game ends when the first player finishes, so only the winner has a finishing time.
- Paused time does not count.
- The first time to UNO is kept.

## Open questions

- none
