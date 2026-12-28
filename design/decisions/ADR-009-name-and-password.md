# ADR-009: Identify players by name and password

- **Status:** Accepted by the project owner, [2026-12-28](../../requirements/inbox/2026-12-28-admin-design-approval.md). Supersedes [ADR-004](ADR-004-name-and-pin.md)
- **Date:** 2026-12-28
- **Requirements:** REQ-004, REQ-012

## Context

The project owner replaced 6-digit PINs with passwords for everyone (REQ-004). The site will be on the internet later, and admins can now change other people's accounts. What is left to decide is how passwords are stored.

A stolen copy of the database lets someone test guesses on their own computer. The hash decides how slow that is.

## Options considered

| Option | For | Against |
|---|---|---|
| Argon2id | First choice in the [OWASP password guide](https://cheatsheetseries.owasp.org/cheatsheets/Password_Storage_Cheat_Sheet.html). No length limit. Needs memory as well as time, which slows guessing. In `golang.org/x/crypto`, which the server already uses. | Each check uses 19 MiB, so checks at the same moment must be limited |
| bcrypt, as for PINs | Already in use | Ignores or refuses anything past 72 bytes, and REQ-004-AC7 sets no upper limit. OWASP keeps it for older systems. |
| Sign in with another service, such as Google | No passwords to keep | Out of scope in REQ-004. Needs accounts elsewhere and the internet. |

## Decision

Store passwords with Argon2id: 19 MiB of memory, 2 passes, 1 thread, a random 16-byte salt, in the standard encoded form that names its own settings. At most 4 checks run at once, and others wait their turn.

PINs not yet replaced stay as bcrypt hashes in the same column until their player chooses a password.

## Consequences

- The settings can be raised later. A password is hashed again with the new settings at its next right sign-in.
- Someone who knows a player's name can still lock that name for 15 minutes with wrong passwords, as with PINs (SEC-011). For admins, [ADR-011](ADR-011-admin-sign-in-lock.md) changes this.
- A player who never comes back keeps a PIN hash until the PIN ends (DES-005): at first 30 days after the update, and with migration 006 as soon as that is installed. Until then the 5-try lock protects it on the site, but it is weak in a stolen database copy (SEC-012).
