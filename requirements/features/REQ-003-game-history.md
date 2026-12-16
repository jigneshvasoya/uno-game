# REQ-003: Game history and player performance

- **Status:** Draft
- **Priority:** Must
- **Source:** [First version](../inbox/2026-12-15-first-version.md)
- **Depends on:** REQ-002, REQ-004

## User story

As anyone visiting the site, I want to see past games and how players performed, so that I can compare results.

## Scope

**In:** a list of finished games, their scores, and a summary for each player.

**Out:** a replay of each move.

## Acceptance criteria

- **REQ-003-AC1:** Given a finished game, when anyone opens the history, then they see its date, players, winner and scores.
- **REQ-003-AC2:** Given a player has finished games, when anyone opens that player's summary, then they see games played, games won, scores and recorded times.
- **REQ-003-AC3:** Given someone who never played, when they open the history, then they can see it without joining a game.
- **REQ-003-AC4:** Given finished games, when the server restarts, then their history is still there.

## Non-functional needs

Finished games must be stored permanently. Names are visible to anyone, so players must be told this before they join.

## Open questions

1. **Does "anyone" mean the public, or only people who play here?** This draft assumes anyone who can open the site.
2. **How long is history kept?** Suggested: forever, unless the owner removes it.
3. **Are unfinished games shown?** Suggested: no.
