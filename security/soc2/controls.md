# SOC 2 control matrix

- **Checked:** 2026-12-28, at commit [`e8edad6`](https://github.com/jigneshvasoya/uno-game/commit/e8edad6)
- **Status:** `Met` has evidence today. `Partial` has some. `Gap` has none. `Outside the repository` needs the owner's answer.

| Status | Criteria |
|---|---|
| Met | 6 |
| Partial | 17 |
| Gap | 7 |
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
| CC3.4 | Changes that affect risk | `threat-model-agent` checked the model again for the proxy ([PR 26](https://github.com/jigneshvasoya/uno-game/pull/26)), the accounts and admin area ([PR 31](https://github.com/jigneshvasoya/uno-game/pull/31)) and the admin from `.env` ([PR 36](https://github.com/jigneshvasoya/uno-game/pull/36)). The later changes up to this commit changed only tests, scans, workflows, the license and guides. They were compared with the model for each release, without a new run of that agent | Met |
| CC4.1 | Ongoing checks of controls | [Security workflow](../../.github/workflows/security.yml), on every pull request and weekly, and [Tests workflow](../../.github/workflows/tests.yml), on every pull request. The [scans](https://github.com/jigneshvasoya/uno-game/actions/runs/52353999583) and the [tests](https://github.com/jigneshvasoya/uno-game/actions/runs/52353999587) passed on this commit | Partial |
| CC4.2 | Weaknesses reported and followed up | Risk register, with owners and due dates; seven findings fixed so far, the last High one (SEC-003) in PR 31 | Partial |
| CC5.1, CC5.2 | Controls chosen, including technical ones | Scans, agents and stages chosen against the threat model | Partial |
| CC5.3 | Policies put into practice | One policy, with deadlines set by the owner and the rest in draft (SEC-020) | Gap |
| CC6.1 | Logical access to data and systems | Name and password, stored as Argon2id hashes; hashed sessions; database not published. Wrong passwords lock a name, and admins enter theirs again for the admin area. The app uses the superuser account (SEC-014), and a copied session outlives a password change (SEC-007). | Partial |
| CC6.2 | Users registered and removed | An admin accepts or declines each new player, and can block one ([PR 31](https://github.com/jigneshvasoya/uno-game/pull/31)). An accepted account cannot be deleted, and sign-ups have no limit (SEC-005). | Partial |
| CC6.3 | Access by role, least privilege | Players and admins are separate, only a command or the `.env` file on the server makes an admin, and admins cannot change each other. The database account has full rights (SEC-014). | Partial |
| CC6.4 | Physical access | The owner's computer | Outside the repository |
| CC6.5 | Data disposal | No retention or deletion rule (SEC-020) | Gap |
| CC6.6 | Protection from outside | `Origin` check, body limit, non-root images. Published on the owner's computer only, behind a proxy. | Partial |
| CC6.7 | Data protected in transit | HTTPS through the [proxy](../../design/decisions/ADR-008-https-proxy.md), with a self-signed certificate. A public one is needed before the internet. | Partial |
| CC6.8 | Unauthorized software prevented | Pinned lock files, image scans, gitleaks; base images pinned by tag only (SEC-018) | Partial |
| CC7.1 | New flaws detected | `scripts/security.sh`, weekly workflow, and [fix deadlines](policies/vulnerability-management.md) that the scans enforce through [known flaws](../known-vulnerabilities.txt). The running game is scanned for the [OWASP Top 10](../owasp/report.md). | Partial |
| CC7.2 | Unusual activity monitored | Admin changes are listed in the admin area. Failed sign-ins and other security events are not logged (SEC-008). | Gap |
| CC7.3 | Events evaluated | No log to evaluate (SEC-008) | Gap |
| CC7.4 | Incident response | No plan (SEC-020) | Gap |
| CC7.5 | Recovery from incidents | No recovery plan (SEC-009, SEC-020) | Gap |
| CC8.1 | Changes authorized, tested and approved | All changes since the first commit reached `main` through [merged pull requests](https://github.com/jigneshvasoya/uno-game/pulls?q=is%3Apr+is%3Amerged) (43), with staged approvals. Since 2026-12-28 the `protect-main` rule requires the tests, the security checks and an approval, and `review-agent` reviews changes to code, scripts and workflows. A release is cut only from a tested candidate, by the [`release` skill](../../.claude/skills/release/SKILL.md). There is one maintainer, so merges use the admin bypass for the approval and no second person reviews. | Partial |
| CC9.1 | Business disruption | [Compose restarts](../../code/docker/compose.yaml) the services | Partial |
| CC9.2 | Vendors | GitHub, Docker Hub, Google's image registry and npm are used; no review on record | Outside the repository |

## Availability

| Criterion | About | Control and evidence | Status |
|---|---|---|---|
| A1.1 | Capacity | One small game by design; no resource limits (SEC-006, SEC-014) | Partial |
| A1.2 | Backups and environment | The [`release` skill](../../.claude/skills/release/SKILL.md) copies the database at each final release and keeps three copies, on the same computer ([PR 37](https://github.com/jigneshvasoya/uno-game/pull/37)). Nothing in between, and no copy elsewhere (SEC-009). | Partial |
| A1.3 | Recovery tested | Restoring a copy was tested on a throwaway database only; the host is the owner's computer | Outside the repository |

## Confidentiality

| Criterion | About | Control and evidence | Status |
|---|---|---|---|
| C1.1 | Confidential data identified and protected | [Data inventory](README.md#data-inventory); [tests](../../code/internal/table/table_test.go) check that hands stay hidden | Met |
| C1.2 | Confidential data disposed of | Expired sessions are deleted at the next sign-out; finished games clear the hands; declined accounts are deleted. | Met |
