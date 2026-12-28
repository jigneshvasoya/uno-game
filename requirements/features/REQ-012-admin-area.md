# REQ-012: Admin area and user management

- **Status:** Approved by the project owner, [2026-12-28](../inbox/2026-12-28-admin-and-passwords-approval.md); REQ-012-AC13 to AC16 approved [2026-12-28](../inbox/2026-12-28-admin-from-env-approval.md); AC17 to AC20 approved [2026-12-28](../inbox/2026-12-28-medium-findings-approval.md); the 3 days in AC9 approved [2026-12-28](../inbox/2026-12-28-low-findings-approval.md)
- **Priority:** Must
- **Source:** [Admin and sign-up approval ask](../inbox/2026-12-28-admin-and-sign-up-approval.md); [passwords](../inbox/2026-12-28-passwords.md); the owner's PIN reset from REQ-004-AC6; clearing the table from [SEC-003](../../security/risk-register.md); [the admin from .env](../inbox/2026-12-28-admin-from-env-and-sample-users.md); [medium findings](../inbox/2026-12-28-fix-medium-findings.md)
- **Depends on:** REQ-004, REQ-007

## User story

As the administrator, I want pages where I can manage the site's users and the current game, so that I can run the site without typing commands on the server.

## Scope

**In:** who is an admin, signing in to the admin area, the list of users, accepting, declining, blocking and unblocking, resetting a password, ending the current game, a record of what admins did, and a security log of sign-ins.

**Out:**

- Turning features on and off, which is REQ-013.
- Making someone an admin from the admin area. It is done on the server computer only (AC1).
- Renaming or deleting a player who has been accepted, and changing scores or history.
- Seeing any player's cards or chosen password. Admins get no such view.

## Acceptance criteria

### Becoming an admin and signing in

- **REQ-012-AC1:** Given a player who has signed up, when someone with access to the server computer names them as an admin and sets a new password for them there, then that player is an admin and is accepted if they were waiting. The same way can change the password or remove the role. There is no way to do this from the website.
- **REQ-012-AC13:** Given the settings file on the server computer has an admin password, when the server starts, then the admin named in that file exists, is accepted, and can sign in with that password. The account is created if nobody has that name. If a player has it, that player becomes the admin and keeps their history. Without a name in the file, the name is "Admin".
- **REQ-012-AC14:** Given the admin password in the file is not the admin's current password, when the server starts, then the one in the file replaces it and that admin's sign-ins end. If it is the same, nothing changes and they stay signed in.
- **REQ-012-AC15:** Given the password in the file is shorter than 12 characters, too common or contains the admin's name, or the name is not allowed, when the server starts, then the game still runs, no account is created or changed, and the server computer shows what is wrong without showing the password.
- **REQ-012-AC16:** Given the file has no admin password, when the server starts, then no account is created or changed, and AC1 still works.
- **REQ-012-AC20:** Given the settings file has an admin password, when the game is started with the project's script, then the script replaces the password in the file with a secure hash of it, and AC13 to AC15 work the same with the hash. To change the password, the owner writes a new one in the file and starts the game again.
- **REQ-012-AC2:** Given a visitor, or a signed-in player who is not an admin, when they open an admin page or send an admin request, then it is refused, no admin data is shown, and nothing changes.
- **REQ-012-AC3:** Given a signed-in admin, when they open the admin area, then they are asked to enter their password again. It is the one they sign in with, and an admin's has at least 12 characters.
- **REQ-012-AC4:** Given repeated wrong passwords there, when another attempt is made, then it is refused for a while, even with the right password.
- **REQ-012-AC5:** Given an admin has not used the admin area for 30 minutes, when they next use it, then they are asked for their password again. Their place in a game is not affected.
- **REQ-012-AC17:** Given an admin opened the admin area 4 hours ago, when they next use it, then they are asked for their password again, even if they used it all the time.

### Users

- **REQ-012-AC6:** Given an admin in the admin area, when they open the users page, then they see every user with name, sign-up date and state (waiting, accepted or blocked), waiting users first, can search by name, and can accept or decline each waiting user (REQ-011).
- **REQ-012-AC7:** Given an accepted player who is not an admin, when an admin blocks them, then all their sign-ins end at once and they cannot sign in until an admin unblocks them. With the right password they are told that they are blocked. Their finished games stay in the history and ranking.
- **REQ-012-AC8:** Given a player is waiting for a game to start, when an admin blocks them, then they are removed from the table. Given they are in a started game, then the game pauses as if they had left (REQ-002-AC6), and the player who started it or an admin can end it.
- **REQ-012-AC9:** Given a player who is not an admin forgot their password, when an admin resets it, then the admin is shown a random temporary password once, and that it works for 3 days (REQ-004-AC17), the old password or PIN stops working, and all that player's sign-ins end. The player keeps their history (REQ-004-AC6). An admin's own forgotten password is reset on the server computer (AC1).
- **REQ-012-AC10:** Given an admin, when anyone tries to block them from the admin area, then it is refused, so that the site cannot lose its last admin by mistake.

### The current game

- **REQ-012-AC11:** Given a game in progress or paused, when an admin ends it and confirms, then it ends without a winner, every player is told that an admin ended it, and a new game can begin.

### Record

- **REQ-012-AC12:** Given an admin accepts, declines, blocks, unblocks, resets a password, ends a game or changes a feature, when an admin opens the activity page, then it lists who did it, what, to whom and when, newest first, and never shows a password. Nobody can edit it from the site.
- **REQ-012-AC18:** Given someone signs up, signs in, is refused with a wrong password, gets locked out, changes their password, opens the admin area or enters a wrong password for it, or a game is started, finished or ended, when an admin opens the security page, then it lists what happened, when, the player's name and, except for games, the network address it came from, newest first. It never shows a password, PIN or cookie, and nobody can edit it from the site.
- **REQ-012-AC19:** Given an entry of the security log is 90 days old, when a day more has passed, then it is deleted.

## Non-functional needs

- Security: the site will be on the internet later, so every admin request is checked on the server. Passwords are stored as REQ-004 says.
- Accessibility: every admin action works with a keyboard and has a text label.
- Works on a phone and on a computer.

## Decisions

- The first admin, and any later one, is made on the server computer, so that nobody can become an admin over the internet. The first normally comes from the settings file; others are named with the command (AC1).
- An admin has one password, for playing and for the admin area. It is longer than a player's and asked for again at the admin area, so that a browser left signed in does not open it.
- An admin is also an ordinary player and can play, with no extra powers at the table except AC11.
- The security log shows which players use the same address, which can be a sign that one person plays with several accounts (SEC-010). The site draws no conclusion from it, because people in one home share an address.
- A wrong password for a name nobody uses is not in the log, because nothing was at risk.

## Open questions

- none
