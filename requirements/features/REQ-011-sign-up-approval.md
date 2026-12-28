# REQ-011: Approve new sign-ups

- **Status:** Approved by the project owner, [2026-12-28](../inbox/2026-12-28-admin-and-passwords-approval.md); AC8 to AC10 approved [2026-12-28](../inbox/2026-12-28-medium-findings-approval.md)
- **Priority:** Must
- **Source:** [Admin and sign-up approval ask](../inbox/2026-12-28-admin-and-sign-up-approval.md), point 1; closes the open sign-up half of [SEC-003](../../security/risk-register.md); [medium findings](../inbox/2026-12-28-fix-medium-findings.md)
- **Depends on:** REQ-001, REQ-004, REQ-012

## User story

As the administrator, I want anyone to be able to sign up but nobody to play until I accept them, so that strangers cannot take over our only table.

## Scope

**In:** signing up, waiting for approval, accepting and declining, limits on sign-ups, and what happens to players who already exist.

**Out:**

- Invite codes.
- Telling the admin or the new player by email or phone. No contact details are collected (REQ-004).

## Acceptance criteria

- **REQ-011-AC1:** Given a name nobody uses, when a person signs up with it and a password, then the sign-up is saved as waiting and they are told that an admin must accept them before they can play.
- **REQ-011-AC2:** Given a player who is waiting, when they try to join the game or take any other game action, then it is refused with that reason and the game does not change.
- **REQ-011-AC3:** Given a player who is waiting, when they sign in again with the right name and password on any device, then they see that they are still waiting.
- **REQ-011-AC4:** Given a player who is waiting has the site open, when an admin accepts them, then they can join a game without signing in again or refreshing.
- **REQ-011-AC5:** Given a player who is waiting, when an admin declines them, then the sign-up is deleted, its sign-ins end, and the name is free again.
- **REQ-011-AC6:** Given players who signed up before this requirement is released, when it is released, then they are all accepted already, with the same name and history. They move from a PIN to a password as in REQ-004-AC9 and AC10.
- **REQ-011-AC7:** Given a player who is waiting, when anyone opens the ranking, the history or the list of players at the table, then the waiting player's name does not appear.
- **REQ-011-AC8:** Given 10 new players signed up from one network address within an hour, when someone there signs up again, then it is refused, and they are told to try again later. Signing in still works there.
- **REQ-011-AC9:** Given 200 sign-ups are waiting for an admin, when another person signs up, then it is refused, and they are told that too many people are waiting. It works again when an admin has accepted or declined some.
- **REQ-011-AC10:** Given very many sign-ups arrive at once, when a player or an admin signs in, then their sign-in is not held up by the sign-ups.

## Non-functional needs

- Security: the server enforces the wait. Hiding a button is not enough.

## Decisions

- Existing players are accepted automatically (AC6), so nobody is locked out by the update.
- Anyone can still see the history and ranking, as in REQ-003, unless an admin turns that off (REQ-013).
- A declined name can be used to sign up again. To keep a person out for good, accept and then block them (REQ-012-AC7).
- The limits in AC8 and AC9 are for strangers who flood the site (SEC-005, SEC-022). People who share a connection share its 10 an hour. While the game runs on one computer, that is everyone.
- Someone with many addresses can fill the 200 places and so stop new sign-ups until an admin clears the list. Players who exist are not affected.

## Open questions

- none
