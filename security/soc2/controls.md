# SOC 2 control matrix

- **Checked:** 2026-12-28, at commit `b59d64f` plus the security tooling added with this file
- **Status:** `Met` has evidence today. `Partial` has some. `Gap` has none. `Outside the repository` needs the owner's answer.

| Status | Criteria |
|---|---|
| Met | 5 |
| Partial | 15 |
| Gap | 10 |
| Outside the repository | 8 |

## Security: common criteria

| Criterion | About | Control and evidence | Status |
|---|---|---|---|
| CC1.1 to CC1.5 | Integrity, oversight, structure, competence and accountability of the organization | One owner; roles of the agents are written in [`.claude/agents/`](../../.claude/agents/). Nothing on staff, as there are none. | Outside the repository |
| CC2.1 | Quality information for controls | [Traceability](../../design/traceability.md), scan reports, [risk register](../risk-register.md) | Met |
| CC2.2 | Internal communication | Rules in [`CLAUDE.md`](../../CLAUDE.md) and the PR skill | Met |
| CC2.3 | External communication | No way published to report a security problem | Gap |
| CC3.1 | Clear objectives | Approved [requirements](../../requirements/README.md) | Met |
| CC3.2 | Risks identified and analyzed | [TM-001](../threat-model/TM-001-uno-game.md) and the risk register; the owner has not reviewed them yet | Partial |
| CC3.3 | Fraud considered | Cheating covered by T3, T10 and T15 | Partial |
| CC3.4 | Changes that affect risk | `threat-model-agent` runs on such changes; no run on record yet | Partial |
| CC4.1 | Ongoing checks of controls | [Security workflow](../../.github/workflows/security.yml), on every pull request and weekly; [first full run passed](https://github.com/jigneshvasoya/uno-game/actions/runs/52218289088) on 2026-12-28 | Partial |
| CC4.2 | Weaknesses reported and followed up | Risk register, with owners and due dates; five findings fixed so far | Partial |
| CC5.1, CC5.2 | Controls chosen, including technical ones | Scans, agents and stages chosen against the threat model | Partial |
| CC5.3 | Policies put into practice | One policy, with deadlines set by the owner and the rest in draft (SEC-020) | Gap |
| CC6.1 | Logical access to data and systems | Name and PIN, hashed sessions, database not published. Wrong PINs lock a name. The app uses the superuser account (SEC-014). | Partial |
| CC6.2 | Users registered and removed | Open sign-up, no removal (SEC-005) | Gap |
| CC6.3 | Access by role, least privilege | No owner role in the game; PIN reset not built (SEC-007) | Gap |
| CC6.4 | Physical access | The owner's computer | Outside the repository |
| CC6.5 | Data disposal | No retention or deletion rule (SEC-020) | Gap |
| CC6.6 | Protection from outside | `Origin` check, body limit, non-root images. Published on the owner's computer only, behind a proxy. | Partial |
| CC6.7 | Data protected in transit | HTTPS through the [proxy](../../design/decisions/ADR-008-https-proxy.md), with a self-signed certificate. A public one is needed before the internet. | Partial |
| CC6.8 | Unauthorized software prevented | Pinned lock files, image scans, gitleaks; base images pinned by tag only (SEC-018) | Partial |
| CC7.1 | New flaws detected | `scripts/security.sh`, weekly workflow, and [fix deadlines](policies/vulnerability-management.md) that the scans enforce through [known flaws](../known-vulnerabilities.txt) | Partial |
| CC7.2 | Unusual activity monitored | No security log (SEC-008) | Gap |
| CC7.3 | Events evaluated | No log to evaluate (SEC-008) | Gap |
| CC7.4 | Incident response | No plan (SEC-020) | Gap |
| CC7.5 | Recovery from incidents | No tested recovery (SEC-009, SEC-020) | Gap |
| CC8.1 | Changes authorized, tested and approved | All changes since the first commit reached `main` through [merged pull requests](https://github.com/jigneshvasoya/uno-game/pulls?q=is%3Apr+is%3Amerged) (21), with staged approvals. Since 2026-12-28 the `protect-main` rule requires the checks and an approval. There is one maintainer, so merges use the admin bypass for the approval and no second person reviews. Test players share the game's database (SEC-021). | Partial |
| CC9.1 | Business disruption | [Compose restarts](../../code/docker/compose.yaml) the services | Partial |
| CC9.2 | Vendors | GitHub, Docker Hub, Google's image registry and npm are used; no review on record | Outside the repository |

## Availability

| Criterion | About | Control and evidence | Status |
|---|---|---|---|
| A1.1 | Capacity | One small game by design; no resource limits (SEC-006, SEC-014) | Partial |
| A1.2 | Backups and environment | None (SEC-009) | Gap |
| A1.3 | Recovery tested | Not possible without backups; the host is the owner's computer | Outside the repository |

## Confidentiality

| Criterion | About | Control and evidence | Status |
|---|---|---|---|
| C1.1 | Confidential data identified and protected | [Data inventory](README.md#data-inventory); [tests](../../code/internal/table/table_test.go) check that hands stay hidden | Met |
| C1.2 | Confidential data disposed of | Expired sessions are deleted at the next sign-out; finished games clear the hands. | Met |
