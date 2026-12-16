# REQ-001: Join a game

- **Status:** Draft. Approved on 2026-12-15, then changed; REQ-001-AC10, REQ-001-AC11 need approval.
- **Priority:** Must
- **Source:** [First version](../inbox/2026-12-15-first-version.md), [answers](../inbox/2026-12-15-answers.md)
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
- **REQ-001-AC6:** Given 2 to 10 players are waiting, when the player who joined first starts the game, then it starts. Nobody else can start it.
- **REQ-001-AC7:** Given fewer than 2 players are waiting, when the first player tries to start, then it is refused with a reason.
- **REQ-001-AC8:** Given 10 players are waiting, when another person tries to join, then they are refused and told that the game is full.
- **REQ-001-AC9:** Given a game has ended, when anyone opens the site, then they can join the next one.
- **REQ-001-AC10:** Given a player is waiting, when they have been disconnected for 60 seconds, then they are removed and can join again.
- **REQ-001-AC11:** Given the player who joined first leaves or is removed before the start, then the next player to have joined can start the game.

## Non-functional needs

Works in a web browser, with nothing to install.

## Decisions

- The whole site has one game at a time, with no separate rooms.
- The player who joined first starts the game. If they leave before it starts, the next player to have joined takes over.
- 2 to 10 players, as in [Mattel 42001pr](../../knowledge-base/notes/mattel-42001pr.md).
- The next game can begin as soon as the current one ends.
- A 60-second wait, the same as during a game, keeps a refresh from losing a place.

## Open questions

- none
