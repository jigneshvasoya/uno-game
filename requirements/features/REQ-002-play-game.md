# REQ-002: Play a multiplayer game

- **Status:** Draft
- **Priority:** Must
- **Source:** [First version](../inbox/2026-12-15-first-version.md), [answers](../inbox/2026-12-15-answers.md)
- **Depends on:** REQ-001

## User story

As a player, I want to play UNO with others, each on our own device, so that we can play without being together.

## Scope

**In:** taking turns, checking moves, and keeping every player up to date.

**Out:** the detailed card rules, which need their own requirements once the baseline is chosen.

## Acceptance criteria

- **REQ-002-AC1:** Given a started game, when a player makes a move, then every player sees the result without refreshing.
- **REQ-002-AC2:** Given it is not a player's turn, when they try to play or draw a card, then it is refused and the game does not change.
- **REQ-002-AC3:** Given it is a player's turn, when they try to play a card the rules do not allow, then it is refused with a reason and the game does not change.
- **REQ-002-AC4:** Given a game in progress, when the server sends data to a player, then it never contains another player's cards.
- **REQ-002-AC5:** Given a game in progress, when a player plays their last card, then the game ends and every player sees who won and the scores.
- **REQ-002-AC6:** Given a game in progress, when a player leaves or has been disconnected for 60 seconds, then the game pauses.

## Non-functional needs

None stated. How quickly moves must appear is not decided.

## Decisions

- One game is a single round. It ends when someone plays their last card.
- A player leaving or losing connection pauses the game. The 60-second wait lets a refresh go unnoticed.

## Open questions

1. **Which rules are the baseline?** Parked by the project owner. Card effects and scoring cannot be built or tested until it is chosen.
2. **What if a player is connected but never takes their turn?** Suggested: nothing automatic, because any player can pause.
