# REQ-005: Player ranking

- **Status:** Approved by the project owner, 2026-12-15
- **Priority:** Must
- **Source:** [First version](../inbox/2026-12-15-first-version.md), [answers](../inbox/2026-12-15-answers.md)
- **Depends on:** REQ-003, REQ-004

## User story

As a player, I want to be ranked by the games I have won, so that I can see how I compare with others.

## Scope

**In:** one ranking of all players by total wins.

**Out:** rankings by week, month or group.

## Acceptance criteria

- **REQ-005-AC1:** Given players with finished games, when anyone opens the ranking, then players are listed from most to fewest games won.
- **REQ-005-AC2:** Given a game has just finished, when the ranking is opened, then it includes that result.
- **REQ-005-AC3:** Given a player has finished games but no wins, when the ranking is opened, then they are listed with 0 wins.
- **REQ-005-AC4:** Given players with equal wins, when the ranking is opened, then the one who won a higher share of their games comes first. If that is also equal, they share the rank.

## Non-functional needs

None stated.

## Decisions

- Rank is a position, such as 3rd, not a title.
- Equal wins are ordered by share of games won, then share the rank.

## Open questions

- none
