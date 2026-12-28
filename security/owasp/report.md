# OWASP report

- **Scanned:** 2026-12-28, at commit [`3fc5744`](https://github.com/jigneshvasoya/uno-game/commit/3fc5744), on a throwaway stack, by the [Security workflow](https://github.com/jigneshvasoya/uno-game/actions/runs/52367698697)
- **Lists:** [OWASP Top 10:2025](https://owasp.org/projects/top-ten) and [API Security Top 10:2023](https://owasp.org/API-Security/editions/2023/en/0x11-t10/)
- **Kept by:** `static-analysis-agent`, with `scripts/security.sh owasp`

## Result

No Critical or High finding. The findings that are left are all Low, and in the [risk register](../risk-register.md), which has their due dates.

| Category | Our own checks passed | Open findings |
|---|---|---|
| A01 Broken Access Control | 8 of 9 | SEC-032: folders list their files |
| A02 Security Misconfiguration | 6 of 12 | SEC-016: no security headers. SEC-032. Also SEC-014. |
| A03 Software Supply Chain Failures | 3 of 4 | SEC-018: base images pinned by tag |
| A04 Cryptographic Failures | 6 of 6 | SEC-012 |
| A05 Injection | 3 of 3 | none |
| A06 Insecure Design | 3 of 3 | SEC-021 and SEC-031 |
| A07 Authentication Failures | 7 of 7 | SEC-012, SEC-015 and SEC-025 |
| A08 Software or Data Integrity Failures | 5 of 5 | none |
| A09 Security Logging and Alerting Failures | 2 of 2 | none |
| A10 Mishandling of Exceptional Conditions | 2 of 2 | none |

Findings named after "Also", and those in a category whose checks all passed, come from the threat model and other reviews. No scan can find them.

## Tools

| Tool | Checks | Result |
|---|---|---|
| [`owasp.py`](../../scripts/owasp.py) | 39 checks of the running game and its build files | 7 not met, all tracked |
| OWASP ZAP 2.17.1 | Attacks on the routes, signed in as an admin | Missing security headers only (SEC-016) |
| Semgrep 1.190.0, OWASP Top Ten rules | The code | Clean, with one [reviewed exception](known-findings.txt) |
| Trivy 0.77.0 | Go modules and npm packages, every severity | None |

## Limits

- The full report, with every check and address, is kept with each run of the Security workflow for 90 days, and is attached to each release.
- ZAP leaves out five routes that would sign it out, never end or switch features. The other checks cover them.
- ZAP and the checks find known kinds of mistakes. Flaws in the design are in the [threat model](../threat-model/TM-001-uno-game.md).
