# REQ-004: Recognize returning players

- **Status:** Approved by the project owner, 2026-12-15; passwords in place of PINs and AC5 to AC11 approved [2026-12-28](../inbox/2026-12-28-admin-and-passwords-approval.md); AC12 and AC13 approved [2026-12-28](../inbox/2026-12-28-pin-end-approval.md); the changes to AC8 and AC12, AC14 and the network addresses in the security log approved [2026-12-28](../inbox/2026-12-28-medium-findings-approval.md)
- **Priority:** Must
- **Source:** [First version](../inbox/2026-12-15-first-version.md), [answers](../inbox/2026-12-15-answers.md), [admin ask](../inbox/2026-12-28-admin-and-sign-up-approval.md), [passwords](../inbox/2026-12-28-passwords.md), [threat model answers](../inbox/2026-12-28-threat-model-answers.md), [medium findings](../inbox/2026-12-28-fix-medium-findings.md). Implied by ranks and history
- **Depends on:** none

## User story

As a player, I want the site to know me each time I play, so that my wins, times and history are added together.

## Scope

**In:** recognizing the same player across games, passwords, and moving players from PINs to passwords.

**Out:** resetting a password by email, signing in with another service, and a second sign-in step such as a code from a phone.

## Acceptance criteria

- **REQ-004-AC1:** Given a player has played before, when they sign in with the same name and password and play again, then both games appear under the same player.
- **REQ-004-AC2:** Given a name belongs to an existing player, when someone enters it with the wrong password, then they are refused.
- **REQ-004-AC3:** Given repeated wrong passwords for a name, when another attempt is made, then it is refused for a while, even with the right password.
- **REQ-004-AC4:** Given a signed-in player, when they use another device, then they can sign in there with the same name and password.
- **REQ-004-AC5:** Given a name nobody uses, when a person signs in with it, then they are asked to confirm before a new player is created. The new player then waits for an admin (REQ-011).
- **REQ-004-AC6:** Given a player forgot their password, when an admin resets it (REQ-012-AC9), then the player can sign in with the temporary password, must choose a new one before doing anything else, and keeps their history.
- **REQ-004-AC7:** Given a person chooses a password, when it has fewer than 8 characters (12 for an admin), is the same as their name, or is a well-known common password, then it is refused with the reason. Any characters are allowed, including spaces.
- **REQ-004-AC8:** Given a signed-in player, when they enter their current password and a new one, then the new one replaces it, their sign-ins on other devices end, and a copy of the sign-in cookie they had until then no longer works.
- **REQ-004-AC9:** Given a player who signed up with a PIN, when this change is released, then their sign-ins end once, and they can sign in with their name and PIN one more time.
- **REQ-004-AC10:** Given a player has just signed in with their PIN, when they have not chosen a password yet, then they can do nothing else as that player until they choose one. After that the PIN no longer works, and their history and their place in a game are kept.
- **REQ-004-AC11:** Given a name nobody uses, when a person signs up, then they must choose a password. Nobody can choose a PIN any more.
- **REQ-004-AC12:** Given a player still has a PIN, when the version with this rule is installed, then the PIN is deleted and no longer works, also for someone who signed in with it but has not chosen a password yet. Anyone who tries to sign in with that name is told that its PIN has ended and to ask an admin for a new password. An admin's reset (REQ-012-AC9) lets the player back in, with their history.
- **REQ-004-AC13:** Given an admin's name, when someone at another network address enters wrong passwords for it, then the admin can still sign in with the right password from their own address. The address the wrong passwords came from is refused for a while, as in AC3.
- **REQ-004-AC14:** Given the name "Server computer", which the admin area uses for changes made on the server computer, when a person signs up with it, in any mix of capital letters, then it is refused as a name that cannot be used.

## Non-functional needs

Passwords, and PINs not yet replaced, are stored only as secure hashes and never shown or logged. The one exception is a temporary password, shown once to the admin who made it. The sign-in form works with password managers. No email address or other personal data is collected, except the network address of sign-ups and sign-ins, which only admins see and which is deleted after 90 days (REQ-012-AC18).

## Decisions

- Players use a name and a password. Until 2026-12-28 it was a name and a 6-digit PIN.
- An admin resets a forgotten password in the admin area. Until 2026-12-28 this was the owner, with a command on the server.
- Existing players use their PIN one last time to choose a password, so that nobody needs a new account.
- PINs end when the update is installed, because whoever first uses an old PIN chooses the password and owns the account (SEC-024). Until this change they ended 30 days after the update of 2026-12-28. AC9 and AC10 then apply to nobody any more.
- AC13 is for admins only. Other names stay locked for everyone after repeated wrong passwords, as before (SEC-011). An admin's password is longer, so it is safe to give each address its own tries. Two people on the same network share an address, so one of them can still lock an admin out there.
- Names ignore capital letters, so "Maya" and "maya" are the same player.

## Open questions

- none
