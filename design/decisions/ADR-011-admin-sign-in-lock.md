# ADR-011: Count wrong passwords for an admin by network address

- **Status:** Accepted by the project owner, [2026-12-28](../../requirements/inbox/2026-12-28-pin-end-design-approval.md)
- **Date:** 2026-12-28
- **Requirements:** REQ-004-AC13. Changes one consequence of [ADR-009](ADR-009-name-and-password.md) for admins

## Context

Five wrong passwords lock a name for 15 minutes, whoever enters them. Anyone who knows an admin's name can keep that admin from signing in, just when a game must be ended or sign-ups closed (SEC-023). The owner asked for this to be fixed before the game goes on the internet.

## Options considered

| Option | For | Against |
|---|---|---|
| Count per name and network address, for admins only | Small change. Works on any browser the admin uses. | Someone with many addresses gets 5 tries from each. Someone at the admin's own address can still lock them out. |
| Remember browsers an admin has signed in from, and let them past the lock | Also works at a shared address | Another cookie and table to keep. No help on a new browser. |
| No lock for admins | Simplest | Unlimited guesses at the most valuable accounts |

## Decision

For an admin's name, wrong passwords are counted for the name and the network address together: 5 lock that name for that address for 15 minutes. All other names keep one count for everyone.

An IPv6 address counts as its first 64 bits, for this count and for the limit of 20 for each address, because one home connection has all the addresses that share them.

## Consequences

- An attacker with 1,000 addresses can try about 480,000 passwords a day for one admin. An admin's password has at least 12 characters and is not a common one, so that should not find it, unless it is reused from another site.
- By trying a name from two addresses, someone can find out that it belongs to an admin.
- Players can still be locked out, as accepted in ADR-009 (SEC-011).
