# ADR-004: Let players join without accounts

- **Status:** Proposed
- **Date:** 2026-12-15
- **Requirements:** none yet

## Context

Friends should be able to start playing quickly. The server still has to recognize a returning player so they get their hand back.

## Options considered

| Option | For | Against |
|---|---|---|
| Name and a private session cookie | Join in seconds; no personal data to protect | No identity across devices or games |
| Accounts with passwords | Lasting identity | Sign-up, password resets and personal data |
| Sign in with Google or similar | Lasting identity without passwords | Outside dependency; some players will not have one |

## Decision

A player gives a name and receives a random session token in a cookie.

## Consequences

- Clearing cookies or changing device means losing the seat.
- Anyone with the room code can join, so codes must be hard to guess.
- Names only need to be unique within a room.
