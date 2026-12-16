# REQ-006: Record player times

- **Status:** Draft
- **Priority:** Must
- **Source:** [First version](../inbox/2026-12-15-first-version.md)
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

## Non-functional needs

Times are measured by the server, to the second.

## Open questions

1. **Are these the two times you want?** "Complete his game/reach-to-uno state" could also mean a single time.
2. **Does play continue after the first player finishes?** In Mattel 42001pr the hand ends there, so only the winner would have a finishing time. Suggested: end the game there.
3. **Does paused time count?** Suggested: no.
4. **If a player reaches one card, then has to draw, which time counts?** This draft keeps the first.
