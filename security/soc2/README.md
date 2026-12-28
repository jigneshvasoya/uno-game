# SOC 2 readiness

- **Status:** Draft, for the project owner to review
- **Checked:** 2026-12-28, by `soc2-agent`'s checklist

SOC 2 is a report in which an independent CPA firm examines how an organization runs its service. A repository cannot be "SOC 2 compliant" on its own, and nothing requires a hobby game to have a report. These records use the criteria as a checklist of good practice, and would be the starting evidence if a report were ever needed.

The criteria are the AICPA's [2017 Trust Services Criteria, with revised points of focus (2022)](https://www.aicpa-cima.com/resources/download/2017-trust-services-criteria-with-revised-points-of-focus-2022).

## Scope

| Category | In scope | Why |
|---|---|---|
| Security (CC1 to CC9) | Yes | Part of every SOC 2 report |
| Availability (A1) | Yes, proposed | One table and one database volume; losing either stops the game |
| Confidentiality (C1) | Yes, proposed | Password hashes, sessions and hidden cards |
| Processing Integrity | No, proposed | Game rules are covered by the requirements and tests |
| Privacy | No, proposed | No contact details are collected. Network addresses are, for 90 days, and only admins see them. |

## Records

| File | Holds |
|---|---|
| [`controls.md`](controls.md) | Each criterion, the control, its evidence and its status |
| [`policies/`](policies/vulnerability-management.md) | Policies, each showing what the owner has approved |

## Data inventory

| Data | Where | Protection | Kept |
|---|---|---|---|
| Player name | `players` | Public by design | As long as the site runs |
| Password | `players.password_hash` | Argon2id hash. PINs from before passwords are deleted; two backups made before then keep their hashes until the clean-up (SEC-012). A temporary password ends after 3 days. | As long as the site runs |
| Account state, and who is an admin | `players` | Shown only to admins and the player | As long as the site runs |
| Mark of a sample user | `players.is_sample` | Shown only to admins | Until someone chooses a password for the account, or the sample users are turned off |
| Admin activity: who changed what, with names | `admin_activity` | Shown only to admins | As long as the site runs, also after an account is declined |
| Security log: who signed up and in, or failed to, with the network address, and games | `security_log` | Shown only to admins. No passwords or cookies. | 90 days |
| Copies of all of this | `var/backups` on the host | Readable by the owner's account only | The newest three |
| Session | `sessions.token_hash`, browser cookie | SHA-256 hash; `HttpOnly` cookie | 90 days |
| Game results and times | `games`, `results` | Public by design | As long as the site runs |
| Game in progress, with all hands | `current_game` | Readable only by the server | Until the game ends |
| Network addresses that the limits count | Server memory | Not stored there | 15 minutes to an hour |
| Database passwords, of the owner and of the app's account | `code/docker/.env` on the host. The owner's is in the settings of the `db`, `backup` and `migrate` containers, the app's in those of `app` and `migrate`. | Ignored by git; plain text. `scripts/stack.sh` makes the file readable by its owner only. | Until changed |
| Admin name and password hash | `code/docker/.env` on the host, settings of the `app` container | Ignored by git, and readable by its owner only. `scripts/stack.sh` replaces a new password with its Argon2id hash. | Until changed |

## Questions for the owner

- Is a formal SOC 2 report ever a goal, or is this a good-practice checklist?
- Do all GitHub accounts with access use two-factor sign-in?
- The [retention policy](policies/data-retention.md) answers how long data is kept and how a player asks to be deleted. Should there be a button for it?
