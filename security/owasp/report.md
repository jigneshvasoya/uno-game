# OWASP report

- **Scanned:** 2026-12-28, at commit [`3805f73`](https://github.com/jigneshvasoya/uno-game/commit/3805f73), on a throwaway stack, by the [Security workflow](https://github.com/jigneshvasoya/uno-game/actions/runs/52400523503)
- **Lists:** [OWASP Top 10:2025](https://owasp.org/projects/top-ten) and [API Security Top 10:2023](https://owasp.org/API-Security/editions/2023/en/0x11-t10/)
- **Kept by:** `static-analysis-agent`, with `scripts/security.sh owasp`

## Result

No open finding from the scan. Two Low ones from other reviews are left, and in the [risk register](../risk-register.md), which has their due dates.

| Category | Our own checks passed | Open findings |
|---|---|---|
| A01 Broken Access Control | 9 of 9 | none |
| A02 Security Misconfiguration | 12 of 12 | none |
| A03 Software Supply Chain Failures | 4 of 4 | none |
| A04 Cryptographic Failures | 6 of 6 | SEC-012 |
| A05 Injection | 3 of 3 | none |
| A06 Insecure Design | 3 of 3 | SEC-021 |
| A07 Authentication Failures | 7 of 7 | SEC-012 |
| A08 Software or Data Integrity Failures | 5 of 5 | none |
| A09 Security Logging and Alerting Failures | 2 of 2 | none |
| A10 Mishandling of Exceptional Conditions | 2 of 2 | none |

The findings named here come from the threat model and other reviews. No scan can find them.

## Tools

| Tool | Checks | Result |
|---|---|---|
| [`owasp.py`](../../scripts/owasp.py) | 39 checks of the running game and its build files | All met |
| OWASP ZAP 2.17.1 | Attacks on the routes, signed in as an admin | None, with one [reviewed exception](known-findings.txt): no `Strict-Transport-Security` for `localhost`, on purpose |
| Semgrep 1.190.0, OWASP Top Ten rules | The code | Clean, with one [reviewed exception](known-findings.txt) |
| Trivy 0.77.0 | Go modules and npm packages, every severity | None |

## Limits

- The full report, with every check and address, is kept with each run of the Security workflow for 90 days, and is attached to each release.
- ZAP leaves out five routes that would sign it out, never end or switch features. The other checks cover them.
- ZAP and the checks find known kinds of mistakes. Flaws in the design are in the [threat model](../threat-model/TM-001-uno-game.md).
