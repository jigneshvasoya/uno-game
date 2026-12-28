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
| Privacy | No, proposed | No contact details are collected. Review if that changes. |

## Records

| File | Holds |
|---|---|
| [`controls.md`](controls.md) | Each criterion, the control, its evidence and its status |
| [`policies/`](policies/vulnerability-management.md) | Policies, each showing what the owner has approved |

## Data inventory

| Data | Where | Protection | Kept |
|---|---|---|---|
| Player name | `players` | Public by design | No limit set |
| Password | `players.password_hash` | Argon2id hash. A PIN from before passwords stays a bcrypt hash until its player chooses a password, or until it is deleted 30 days after the update (SEC-012). Older backups keep it. | No limit set |
| Account state, and who is an admin | `players` | Shown only to admins and the player | No limit set |
| Mark of a sample user | `players.is_sample` | Not shown to anyone | Until someone chooses a password for the account, or the sample users are turned off |
| Admin activity: who changed what, with names | `admin_activity` | Shown only to admins | No limit set, also after an account is declined |
| Session | `sessions.token_hash`, browser cookie | SHA-256 hash; `HttpOnly` cookie | 90 days |
| Game results and times | `games`, `results` | Public by design | No limit set |
| Game in progress, with all hands | `current_game` | Readable only by the server | Until the game ends |
| Network address of a failed sign-in | Server memory | Not stored | Until restart |
| Database password | `code/docker/.env` on the host, settings of the `app` and `db` containers | Ignored by git; plain text. `scripts/stack.sh` makes the file readable by its owner only. | Until changed |
| Admin name and password | `code/docker/.env` on the host, settings of the `app` container | Ignored by git; plain text. `scripts/stack.sh` makes the file readable by its owner only (SEC-029). The database holds only the hash. | Until changed |

## Questions for the owner

- Is a formal SOC 2 report ever a goal, or is this a good-practice checklist?
- Do all GitHub accounts with access use two-factor sign-in?
- How long should names and results be kept, and how does a player ask to be deleted?
