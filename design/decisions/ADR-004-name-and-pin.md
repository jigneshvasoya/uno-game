# ADR-004: Identify players by name and PIN

- **Status:** Accepted by the project owner, 2026-12-15; to be superseded by [ADR-009](ADR-009-name-and-password.md), pending approval
- **Date:** 2026-12-15
- **Requirements:** REQ-004

## Context

Ranks and history need the same player to be recognized in every game and on any device (REQ-004). Players should still be able to start quickly.

## Options considered

| Option | For | Against |
|---|---|---|
| Name and PIN | Quick; works on any device; no email | A PIN is easier to guess; the owner must reset forgotten ones |
| Name remembered by the browser | Quickest | A new device or cleared browser starts a new player |
| Email and password | Strongest | Most work, and personal data to protect |

## Decision

Use a name with a 6-digit PIN.

## Consequences

- Wrong attempts must be limited, because there are only a million possible PINs.
- Someone who knows a player's name can lock them out for 15 minutes by guessing.
- Names are public, so the sign-in screen says so.
