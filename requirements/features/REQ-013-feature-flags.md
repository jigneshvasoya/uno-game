# REQ-013: Feature flags

- **Status:** Approved by the project owner, [2026-12-28](../inbox/2026-12-28-admin-and-passwords-approval.md); AC11 and the Off text of Public history approved [2026-12-28](../inbox/2026-12-28-pin-end-approval.md)
- **Priority:** Must
- **Source:** [Admin and sign-up approval ask](../inbox/2026-12-28-admin-and-sign-up-approval.md), [threat model answers](../inbox/2026-12-28-threat-model-answers.md)
- **Depends on:** REQ-003, REQ-009, REQ-010, REQ-011, REQ-012

## User story

As the administrator, I want to turn features on and off in the admin area, so that I can control the site without a new release or a restart.

## Scope

**In:** a set of on/off flags built into the app, stored in the database and changed in the admin area.

**Out:**

- Creating or deleting flags in the admin area. A flag controls code, so each one arrives with a release.
- Different settings for different players, percentages or schedules.
- A flag that turns off sign-up approval (REQ-011), because that would reopen SEC-003.

## Acceptance criteria

- **REQ-013-AC1:** Given an admin in the admin area, when they open the features page, then they see every flag with its name, what it does, whether it is on, and who last changed it and when.
- **REQ-013-AC2:** Given an admin changes a flag, when the change is saved, then the site follows it at once, without a restart. Flags marked "next game" in the table below apply from the next game that starts.
- **REQ-013-AC3:** Given a flag was changed, when the server restarts or a new version is installed, then the flag keeps its value.
- **REQ-013-AC4:** Given a flag nobody has changed, when the site runs, then it has the default in the table below.
- **REQ-013-AC5:** Given a feature is off, when anyone tries to use it, including by sending the request directly, then the server refuses it, and the site does not offer it.
- **REQ-013-AC6:** Given **New sign-ups** is off, when a person tries to sign up, then they are told that sign-ups are closed. Existing players can still sign in, and waiting ones can still be accepted.
- **REQ-013-AC7:** Given **Card themes** is off, when anyone looks at a game, then its cards show in the Classic theme and nobody can choose another. A game that finishes meanwhile is recorded as Classic. Each player's remembered theme is kept for when it is turned on again.
- **REQ-013-AC8:** Given **Wild cancels Wild Draw 4** is off when a game starts, when a Wild Draw 4 waits for an answer in that game, then it can only be challenged or accepted, not cancelled with a Wild. A Wild Draw 4 played as a last card still cannot be challenged, so the next player draws 4 before scoring (REQ-009-AC20).
- **REQ-013-AC9:** Given a game has started, when **Wild cancels Wild Draw 4** is changed, then that game keeps the rule it started with, also after a pause or restart.
- **REQ-013-AC10:** Given **Public history** is off, when someone who is not signed in as an accepted player opens the history, a player's summary or the ranking, then they are asked to sign in and see no names or results.
- **REQ-013-AC11:** Given **Public history** is off, when someone who is not signed in as an accepted player looks at the site or asks the server directly, then they learn how many players are at the table and whether a game is waiting, being played or paused, but not who they are.

## First flags

All start on, so that nothing changes until an admin changes it.

| Flag | On | Off | Applies |
|---|---|---|---|
| New sign-ups | Anyone can sign up and wait for approval | Sign-ups are closed | At once |
| Card themes | The starter chooses a theme (REQ-010) | Every card is Classic | At once |
| Wild cancels Wild Draw 4 | The house rule (REQ-009-AC29 to AC31) | No cancelling: challenge or accept, as on the Mattel 42001pr sheet | Next game |
| Public history | Anyone can see history and ranking (REQ-003) | Accepted players only, and others see no names at the table | At once |

## Non-functional needs

- Reliability: if a flag cannot be read, the request that needs it is refused. The site never guesses a value.

## Decisions

- The four flags above are the first set. A later requirement can add its own flag.
- While a flag is off, its criteria above take the place of the ones they switch off: REQ-010 for card themes, REQ-009-AC29 to AC31 for the Wild, and REQ-003-AC1 to AC3 and REQ-005-AC1 for public history. Those requirements stay as approved for when the flag is on.

## Open questions

- none
