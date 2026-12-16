# REQ-004: Recognize returning players

- **Status:** Draft. Approved on 2026-12-15, then changed; REQ-004-AC5, REQ-004-AC6 need approval.
- **Priority:** Must
- **Source:** [First version](../inbox/2026-12-15-first-version.md), [answers](../inbox/2026-12-15-answers.md). Implied by ranks and history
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
- **REQ-004-AC5:** Given a name nobody uses, when a person signs in with it, then they are asked to confirm before a new player is created.
- **REQ-004-AC6:** Given a player forgot their PIN, when the owner resets it, then the player can sign in with the new PIN and keeps their history.

## Non-functional needs

PINs are stored only as secure hashes. No email address or other personal data is collected.

## Decisions

- Players use a name and a PIN.
- The owner resets a forgotten PIN.
- Names ignore capital letters, so "Maya" and "maya" are the same player.

## Open questions

- none
