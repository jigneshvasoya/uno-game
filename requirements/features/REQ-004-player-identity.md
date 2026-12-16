# REQ-004: Recognize returning players

- **Status:** Draft
- **Priority:** Must
- **Source:** [First version](../inbox/2026-12-15-first-version.md). Implied by ranks and history
- **Depends on:** none

## User story

As a player, I want the site to know me each time I play, so that my wins, times and history are added together.

## Scope

**In:** recognizing the same player across games.

**Out:** none.

## Acceptance criteria

- **REQ-004-AC1:** Given a player has played before, when they come back and play again, then both games appear under the same player.
- **REQ-004-AC2:** Given a name belongs to an existing player, when someone else tries to use it, then they cannot add results to that player.

## Non-functional needs

Depends on the method chosen. Passwords or email addresses would need to be stored securely.

## Open questions

1. **How should players identify themselves?** This was not in the request, but ranks and history across games need it. Options:
   - **Name and PIN (suggested):** quick, works on any device and needs no email. A forgotten PIN needs help from the owner.
   - **Name remembered by the browser:** quickest, but a new device or cleared browser starts a new player.
   - **Full account with email and password:** strongest, but the most work and personal data to protect.
