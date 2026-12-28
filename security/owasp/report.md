# OWASP report

- **Scanned:** 2026-12-28, at commit [`e8edad6`](https://github.com/jigneshvasoya/uno-game/commit/e8edad6), on a throwaway stack, by the [Security workflow](https://github.com/jigneshvasoya/uno-game/actions/runs/52353999583)
- **Lists:** [OWASP Top 10:2025](https://owasp.org/projects/top-ten) and [API Security Top 10:2023](https://owasp.org/API-Security/editions/2023/en/0x11-t10/)
- **Kept by:** `static-analysis-agent`, with `scripts/security.sh owasp`

## Result

No Critical or High finding. One finding is new, SEC-032 (Low). The other Medium and Low ones were already in the [risk register](../risk-register.md), which has their due dates.

| Category | Our own checks passed | Open findings |
|---|---|---|
| A01 Broken Access Control | 8 of 9 | SEC-032: folders list their files |
| A02 Security Misconfiguration | 6 of 12 | SEC-016: no security headers. SEC-032. Also SEC-014 and SEC-029. |
| A03 Software Supply Chain Failures | 3 of 4 | SEC-018: base images pinned by tag |
| A04 Cryptographic Failures | 6 of 6 | SEC-012 |
| A05 Injection | 3 of 3 | none |
| A06 Insecure Design | 2 of 3 | SEC-005: no limit on sign-ups. Also SEC-006, SEC-010, SEC-021, SEC-022 and SEC-031. |
| A07 Authentication Failures | 7 of 7 | SEC-007, SEC-012, SEC-015, SEC-024, SEC-025 and SEC-026 |
| A08 Software or Data Integrity Failures | 5 of 5 | SEC-009 |
| A09 Security Logging and Alerting Failures | 1 of 2 | SEC-008: no security log. Also SEC-020. |
| A10 Mishandling of Exceptional Conditions | 2 of 2 | none |

Findings named after "Also", and those in a category whose checks all passed, come from the threat model and other reviews. No scan can find them.

## Tools

| Tool | Checks | Result |
|---|---|---|
| [`owasp.py`](../../scripts/owasp.py) | 39 checks of the running game and its build files | 9 not met, all tracked |
| OWASP ZAP 2.17.1 | Attacks on the routes, signed in as an admin | Missing security headers only (SEC-016) |
| Semgrep 1.190.0, OWASP Top Ten rules | The code | Clean, with one [reviewed exception](known-findings.txt) |
| Trivy 0.77.0 | Go modules and npm packages, every severity | None |

## Limits

- The full report, with every check and address, is kept with each run of the Security workflow for 90 days, and is attached to each release.
- ZAP leaves out five routes that would sign it out, never end or switch features. The other checks cover them.
- ZAP and the checks find known kinds of mistakes. Flaws in the design are in the [threat model](../threat-model/TM-001-uno-game.md).
