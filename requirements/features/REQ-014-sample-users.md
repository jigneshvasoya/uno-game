# REQ-014: Sample users

- **Status:** Approved by the project owner, [2026-12-28](../inbox/2026-12-28-admin-from-env-approval.md); AC6 approved [2026-12-28](../inbox/2026-12-28-low-findings-approval.md)
- **Priority:** Should
- **Source:** [Admin from .env and sample users](../inbox/2026-12-28-admin-from-env-and-sample-users.md), [low findings](../inbox/2026-12-28-fix-low-findings.md)
- **Depends on:** REQ-011, REQ-012

## User story

As the administrator, I want some sample users, a few accepted and a few waiting, so that I can see and try the admin area without asking people to sign up.

## Scope

**In:** adding the sample users, telling them apart from real players, and removing them.

**Out:** sample games, history or ranking, and sample users who play by themselves.

## Acceptance criteria

- **REQ-014-AC1:** Given the sample users setting on the server computer is on, when the server starts and there are no sample users, then it adds six: three accepted and three waiting to be accepted. Existing players are not changed, and a name that is already taken is skipped.
- **REQ-014-AC2:** Given the setting was never set, when the server starts, then no sample users are added.
- **REQ-014-AC3:** Given sample users exist, when an admin opens the users page, then each has a name that starts with "Sample", and can be accepted, declined, blocked or reset like any other user.
- **REQ-014-AC4:** Given a sample user, when anyone tries to sign in with its name, then it is refused, because its password is random and is not shown or kept anywhere. After an admin resets its password, the temporary password works as for any other user (REQ-012-AC9).
- **REQ-014-AC5:** Given the setting is turned off, when the server next starts, then the sample users are deleted. One for which someone chose a password has become an ordinary account and stays. A real player whose name starts with "Sample" is never deleted.
- **REQ-014-AC6:** Given sample users and a person who signed up with a name like theirs, when an admin opens the users page, then only the real sample users are marked as "Sample user", so that the admin does not accept a stranger by mistake.

## Non-functional needs

- Security: the code is public, so it contains no password for these accounts.

## Open questions

- none
