# SOC 2 control matrix

- **Checked:** 2026-12-28, at commit [`3805f73`](https://github.com/jigneshvasoya/uno-game/commit/3805f73)
- **Status:** `Met` has evidence today. `Partial` has some. `Gap` has none. `Outside the repository` needs the owner's answer.

| Status | Criteria |
|---|---|
| Met | 7 |
| Partial | 22 |
| Gap | 1 |
| Outside the repository | 8 |

## Security: common criteria

| Criterion | About | Control and evidence | Status |
|---|---|---|---|
| CC1.1 to CC1.5 | Integrity, oversight, structure, competence and accountability of the organization | One owner; roles of the agents are written in [`.claude/agents/`](../../.claude/agents/). Nothing on staff, as there are none. | Outside the repository |
| CC2.1 | Quality information for controls | [Traceability](../../design/traceability.md), [test reports](../../code/tests/README.md#reports) kept with each run, and with each release from 1.0.2 on, scan reports, [risk register](../risk-register.md) | Met |
| CC2.2 | Internal communication | Rules in [`CLAUDE.md`](../../CLAUDE.md) and the PR skill | Met |
| CC2.3 | External communication | No way published to report a security problem | Gap |
| CC3.1 | Clear objectives | Approved [requirements](../../requirements/README.md) | Met |
| CC3.2 | Risks identified and analyzed | [TM-001](../threat-model/TM-001-uno-game.md) and the risk register; the owner has not reviewed them yet | Partial |
| CC3.3 | Fraud considered | Cheating covered by T3, T10 and T15 | Partial |
| CC3.4 | Changes that affect risk | `threat-model-agent` checked the model again for the proxy ([PR 26](https://github.com/jigneshvasoya/uno-game/pull/26)), the accounts and admin area ([PR 31](https://github.com/jigneshvasoya/uno-game/pull/31)) and the admin from `.env` ([PR 36](https://github.com/jigneshvasoya/uno-game/pull/36)). [PR 45](https://github.com/jigneshvasoya/uno-game/pull/45) and [PR 46](https://github.com/jigneshvasoya/uno-game/pull/46) updated it together with the fixes. No separate run of that agent was made for those | Met |
| CC4.1 | Ongoing checks of controls | [Security workflow](../../.github/workflows/security.yml), on every pull request and weekly, and [Tests workflow](../../.github/workflows/tests.yml), on every pull request. The [scans](https://github.com/jigneshvasoya/uno-game/actions/runs/52400523503) and the [tests](https://github.com/jigneshvasoya/uno-game/actions/runs/52400523508) passed on this commit | Partial |
| CC4.2 | Weaknesses reported and followed up | Risk register, with owners and due dates; every finding fixed or accepted by the owner, except two Low ones that wait for a clean-up of the owner's computer | Partial |
| CC5.1, CC5.2 | Controls chosen, including technical ones | Scans, agents and stages chosen against the threat model | Partial |
| CC5.3 | Policies put into practice | Four approved [policies](policies/), and the deadlines of the fifth. Their first use is still to come. | Partial |
| CC6.1 | Logical access to data and systems | Name and password, stored as Argon2id hashes; hashed sessions; database not published. Wrong passwords lock a name, and admins enter theirs again for the admin area. A new password ends every other session. Who gets access is in the [access policy](policies/access.md). The app has [its own database account](../../code/internal/store/account.go) with only the rights it needs. | Partial |
| CC6.2 | Users registered and removed | An admin accepts or declines each new player, and can block one ([PR 31](https://github.com/jigneshvasoya/uno-game/pull/31)). Sign-ups are limited. An accepted account is deleted by hand only. | Partial |
| CC6.3 | Access by role, least privilege | Players and admins are separate, only a command or the `.env` file on the server makes an admin, and admins cannot change each other. The app's database account cannot change tables, finished games or the logs. | Partial |
| CC6.4 | Physical access | The owner's computer | Outside the repository |
| CC6.5 | Data disposal | The [data retention policy](policies/data-retention.md). Sessions, the security log and old backups are deleted without anyone asking; a player's account only by hand | Partial |
| CC6.6 | Protection from outside | `Origin` check, body limit, [browser rules](../../code/internal/server/headers.go) and non-root images. Published on the owner's computer only, behind a proxy. | Partial |
| CC6.7 | Data protected in transit | HTTPS through the [proxy](../../design/decisions/ADR-008-https-proxy.md), with a self-signed certificate. A public one is needed before the internet. | Partial |
| CC6.8 | Unauthorized software prevented | Pinned lock files, image scans, gitleaks; base images pinned by digest | Partial |
| CC7.1 | New flaws detected | `scripts/security.sh`, weekly workflow, and [fix deadlines](policies/vulnerability-management.md) that the scans enforce through [known flaws](../known-vulnerabilities.txt). The running game is scanned for the [OWASP Top 10](../owasp/report.md). | Partial |
| CC7.2 | Unusual activity monitored | Admin changes are listed in the admin area, and a [security log](../../code/internal/store/security.go) keeps sign-ins, wrong passwords and locks for 90 days. Nobody is alerted; an admin has to look. | Partial |
| CC7.3 | Events evaluated | The security log shows the events, and the [incident response policy](policies/incident-response.md) says what counts as an incident. No review is on record yet. | Partial |
| CC7.4 | Incident response | The [incident response policy](policies/incident-response.md). Not used or practiced yet | Partial |
| CC7.5 | Recovery from incidents | The [backup policy](policies/backup.md), daily copies and the repair step of the incident response policy. A restore of the owner's own copy was not tried. | Partial |
| CC8.1 | Changes authorized, tested and approved | All changes since the first commit reached `main` through [merged pull requests](https://github.com/jigneshvasoya/uno-game/pulls?q=is%3Apr+is%3Amerged) (45), with staged approvals. Since 2026-12-28 the `protect-main` rule requires the tests, the security checks and an approval, and `review-agent` reviews changes to code, scripts and workflows. A release is cut only from a tested candidate, by the [`release` skill](../../.claude/skills/release/SKILL.md). There is one maintainer, so merges use the admin bypass for the approval and no second person reviews. | Partial |
| CC9.1 | Business disruption | [Compose restarts](../../code/docker/compose.yaml) the services | Partial |
| CC9.2 | Vendors | GitHub, Docker Hub, Google's image registry and npm are used; no review on record | Outside the repository |

## Availability

| Criterion | About | Control and evidence | Status |
|---|---|---|---|
| A1.1 | Capacity | One small game by design; sign-ups, streams and slow connections are limited, and so are the memory and processes of each container | Partial |
| A1.2 | Backups and environment | The stack [copies the database](../../code/docker/db/backup.sh) once a day, and the [`release` skill](../../.claude/skills/release/SKILL.md) at each final release. The newest three copies are kept, on the same computer, which the owner accepted ([policy](policies/backup.md)). | Met |
| A1.3 | Recovery tested | Restoring a copy was tested on a throwaway database only; the host is the owner's computer | Outside the repository |

## Confidentiality

| Criterion | About | Control and evidence | Status |
|---|---|---|---|
| C1.1 | Confidential data identified and protected | [Data inventory](README.md#data-inventory); [tests](../../code/internal/table/table_test.go) check that hands stay hidden | Met |
| C1.2 | Confidential data disposed of | Expired sessions are deleted at the next sign-out; finished games clear the hands; declined accounts are deleted. | Met |
