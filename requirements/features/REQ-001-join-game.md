# REQ-001: Join a game

- **Status:** Draft
- **Priority:** Must
- **Source:** [First version](../inbox/2026-12-15-first-version.md)
- **Depends on:** none

## User story

As a player, I want to join a game from my web browser, so that I can play with others.

## Scope

**In:** joining before the game starts, starting the game, and closing it to new players.

**Out:** more than one game at a time.

## Acceptance criteria

- **REQ-001-AC1:** Given a game that has not started, when a person opens the site and joins, then they appear in the list of players.
- **REQ-001-AC2:** Given a player is waiting, when another person joins, then the waiting player sees them without refreshing.
- **REQ-001-AC3:** Given a game that has started, when a new person tries to join, then they are refused and told that the game has started.
- **REQ-001-AC4:** Given a game that has started, when an existing player returns, then they get their own place back and do not count as a new player.
- **REQ-001-AC5:** Given a game already exists, when anyone tries to create a second one at the same time, then they are refused.

## Non-functional needs

Works in a web browser, with nothing to install.

## Open questions

1. **What does "just have one game" mean?** This draft assumes one game running at a time for the whole site, with no separate rooms.
2. **Who can start the game?** Suggested: the first player to join.
3. **How many players can join?** Suggested: 2 to 10, as in [Mattel 42001pr](../../knowledge-base/notes/mattel-42001pr.md).
4. **When can the next game begin?** Suggested: as soon as the current one ends. A paused game would hold up everyone else.
