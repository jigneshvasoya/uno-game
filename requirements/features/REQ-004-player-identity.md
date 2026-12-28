# REQ-004: Recognize returning players

- **Status:** Draft: the changes to AC5, AC6 and the PIN reset decision wait for approval. The rest was approved by the project owner, 2026-12-15
- **Priority:** Must
- **Source:** [First version](../inbox/2026-12-15-first-version.md), [answers](../inbox/2026-12-15-answers.md), [admin ask](../inbox/2026-12-28-admin-and-sign-up-approval.md). Implied by ranks and history
- **Depends on:** none

## User story

As a player, I want the site to know me each time I play, so that my wins, times and history are added together.

## Scope

**In:** recognizing the same player across games.

**Out:** none.

## Acceptance criteria

- **REQ-004-AC1:** Given a player has played before, when they sign in with the same name and PIN and play again, then both games appear under the same player.
- **REQ-004-AC2:** Given a name belongs to an existing player, when someone enters it with the wrong PIN, then they are refused.
- **REQ-004-AC3:** Given repeated wrong PINs for a name, when another attempt is made, then it is refused for a while, even with the right PIN.
- **REQ-004-AC4:** Given a signed-in player, when they use another device, then they can sign in there with the same name and PIN.
- **REQ-004-AC5:** Given a name nobody uses, when a person signs in with it, then they are asked to confirm before a new player is created. The new player then waits for an admin (REQ-011).
- **REQ-004-AC6:** Given a player forgot their PIN, when an admin resets it (REQ-012-AC9), then the player can sign in with the new PIN and keeps their history.

## Non-functional needs

PINs are stored only as secure hashes. No email address or other personal data is collected.

## Decisions

- Players use a name and a PIN.
- An admin resets a forgotten PIN in the admin area. Before 2026-12-28 this was the owner, with a command on the server.
- Names ignore capital letters, so "Maya" and "maya" are the same player.

## Open questions

- none
