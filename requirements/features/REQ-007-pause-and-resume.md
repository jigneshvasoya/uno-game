# REQ-007: Pause and resume a game

- **Status:** Draft
- **Priority:** Must
- **Source:** [First version](../inbox/2026-12-15-first-version.md)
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

## Non-functional needs

See question 3 about server restarts.

## Open questions

1. **Who can pause and resume?** Suggested: any player can pause; the player who started the game resumes it.
2. **How long can a game stay paused?** With one game at a time, it blocks everyone else. Suggested: 24 hours, then it ends without a winner.
3. **Must a game survive a server restart or update?** Suggested: yes, since "resume from last state" implies it.
4. **Must everyone be back before it resumes?** Suggested: yes.
