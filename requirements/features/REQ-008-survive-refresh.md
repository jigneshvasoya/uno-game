# REQ-008: Keep the game after a browser refresh

- **Status:** Approved by the project owner, 2026-12-15
- **Priority:** Must
- **Source:** [First version](../inbox/2026-12-15-first-version.md)
- **Depends on:** REQ-001, REQ-002

## User story

As a player, I want to refresh my browser without losing anything, so that an accident does not end my game.

## Scope

**In:** refreshing, or closing and reopening the page in the same browser.

**Out:** moving a game to another device, which depends on REQ-004.

## Acceptance criteria

- **REQ-008-AC1:** Given a player in a game, when they refresh, then they return to the same game with the same cards and the current table.
- **REQ-008-AC2:** Given it is a player's turn, when they refresh, then it is still their turn.
- **REQ-008-AC3:** Given a player refreshes, when the page loads again, then no card is played, drawn or lost.
- **REQ-008-AC4:** Given a player is choosing a color or answering a challenge, when they refresh, then they are asked for the same choice again.
- **REQ-008-AC5:** Given others are playing, when one player refreshes, then the others can continue.

## Non-functional needs

None stated.

## Open questions

- none
