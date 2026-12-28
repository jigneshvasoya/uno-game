# Risk register

Every open security finding, whatever found it. Reports explain a finding; this list tracks it until it is fixed or accepted.

- **Status:** `Open`, `In progress`, `Fixed` (with the commit or pull request) or `Accepted` (by the owner, with the date). Only the project owner accepts a risk.
- **Source:** `Threat model`, `Static analysis`, `Image scan` or `SOC 2`. The agent for that source keeps the row current.
- **Due:** set by the [vulnerability management policy](soc2/policies/vulnerability-management.md), counted from the day the finding was recorded. All findings below were recorded on 2026-12-28.
- IDs are never reused. `SEC-001` to `SEC-016` are threats T1 to T16 in [TM-001](threat-model/TM-001-uno-game.md), `SEC-022` to `SEC-028` are T17 to T23, and `SEC-029` to `SEC-031` are T24 to T26.

| ID | Finding | Severity | Source | Fix belongs to | Due | Status |
|---|---|---|---|---|---|---|
| SEC-001 | PIN lock bypassed by sign-ins sent at the same moment (T1) | High | Threat model | `development-agent` | 2027-01-27 | Fixed in [PR 24](https://github.com/jigneshvasoya/uno-game/pull/24), 2026-12-28 |
| SEC-002 | 20 wrong PINs block sign-in for everyone behind a proxy (T2) | High | Threat model | `build-agent` | 2027-01-27 | Fixed in [PR 24](https://github.com/jigneshvasoya/uno-game/pull/24), 2026-12-28. The stack's own proxy came with [PR 26](https://github.com/jigneshvasoya/uno-game/pull/26), and `TRUSTED_PROXIES` names it. |
| SEC-003 | A stranger can hold the only table for 24 hours (T3) | High | Threat model | `requirements-agent` | 2027-01-27 | Fixed in [PR 31](https://github.com/jigneshvasoya/uno-game/pull/31), 2026-12-28: an admin accepts each new player, and can block a player or end the game |
| SEC-004 | PINs and cookies travel over plain HTTP; port open to the local network (T4) | High | Threat model | `design-agent`, `build-agent` | 2027-01-27 | Fixed in [PR 26](https://github.com/jigneshvasoya/uno-game/pull/26), 2026-12-28, for play on the owner's computer. The internet needs a public certificate first; see [ADR-008](../design/decisions/ADR-008-https-proxy.md). |
| SEC-005 | Unlimited account creation; new accounts cannot play, but fill the waiting list and take names (T5) | Medium | Threat model | `design-agent` | 2027-03-28 | Open |
| SEC-006 | Unlimited event streams, no read timeout, limiter never forgets names (T6) | Medium | Threat model | `design-agent` | 2027-03-28 | Open |
| SEC-007 | A stolen password or session could not be ended (T7) | Medium | Threat model | `design-agent`, `development-agent` | 2027-03-28 | In progress. [PR 31](https://github.com/jigneshvasoya/uno-game/pull/31) adds the reset, and ends sessions and streams. Left: a copied cookie still works after a password change. |
| SEC-008 | No security log; the admin activity list covers admin changes only (T8) | Medium | Threat model | `design-agent` | 2027-03-28 | Open |
| SEC-009 | No database backup (T9) | Medium | Threat model | `build-agent` | 2027-03-28 | Open |
| SEC-010 | One person can play several seats or farm the ranking (T10) | Medium | Threat model | `requirements-agent` | 2027-03-28 | Open |
| SEC-011 | A named player can be locked out for 15 minutes (T11) | Medium | Threat model | none | none | Accepted in ADR-004, 2026-12-15, and again for passwords in [ADR-009](../design/decisions/ADR-009-name-and-password.md), 2026-12-28. Players only: SEC-023 is fixed for admins. |
| SEC-012 | PINs not yet replaced by a password can be guessed offline from a stolen database copy (T12) | Low | Threat model | `build-agent` | 2027-06-26 | In progress. [PR 32](https://github.com/jigneshvasoya/uno-game/pull/32) deletes these PINs 30 days after it is installed. Left: backups made before then still hold them. |
| SEC-013 | Go modules behind their fixed versions (T13); see the [static analysis report](static-analysis/report.md) | Critical | Static analysis | `development-agent` | 2027-01-12 | Fixed in [PR 23](https://github.com/jigneshvasoya/uno-game/pull/23), 2026-12-28 |
| SEC-014 | App uses the database superuser; the app and database containers have no limits (T14) | Low | Threat model | `design-agent`, `build-agent` | 2027-06-26 | Open |
| SEC-015 | Look-alike names from other alphabets or with invisible letters (T15) | Low | Threat model | `requirements-agent` | 2027-06-26 | Open |
| SEC-016 | No security headers (T16) | Low | Threat model | `design-agent` | 2027-06-26 | Open |
| SEC-017 | busybox flaw in the PostgreSQL and proxy images, and an outdated Go library in the `gosu` tool of the PostgreSQL image; see the [image report](image-scans/report.md) | Critical | Image scan | `build-agent` | 2027-01-12 | Fixed in [PR 28](https://github.com/jigneshvasoya/uno-game/pull/28), 2026-12-28 |
| SEC-018 | Base images pinned by tag, not digest, so a build can change without a commit | Low | Image scan | `build-agent` | 2027-06-26 | Open |
| SEC-019 | GitHub does not enforce reviews or checks on `main`; branch protection needs a paid plan or a public repository | Medium | SOC 2 | project owner | 2027-03-28 | Fixed 2026-12-28 by the `protect-main` rule: 5 checks and 1 approval, no force-push or deletion. Admins can bypass it; the owner uses that for the approval only. |
| SEC-020 | No incident response, access, backup or data retention policy | Medium | SOC 2 | `soc2-agent`, project owner | 2027-03-28 | Open |
| SEC-021 | Test players from UAT runs are stored in the game's own database | Low | SOC 2 | `development-agent`, `build-agent` | 2027-06-26 | In progress. Since [PR 31](https://github.com/jigneshvasoya/uno-game/pull/31) the UAT suite needs an admin account and runs only on a throwaway stack. Left: test players from earlier runs may still be in the owner's game. |
| SEC-022 | A flood of sign-ups slows or blocks sign-in for everyone (T17) | Medium | Threat model | `design-agent` | 2027-03-28 | Open |
| SEC-023 | Anyone can keep an admin's name locked for sign-in (T18) | Medium | Threat model | `design-agent` | 2027-03-28 | Fixed in [PR 32](https://github.com/jigneshvasoya/uno-game/pull/32), 2026-12-28: wrong passwords lock an admin's name only for the address they came from. Someone on the admin's own network can still do it; see [ADR-011](../design/decisions/ADR-011-admin-sign-in-lock.md). |
| SEC-024 | An old account can be taken over with its unused PIN (T19) | Medium | Threat model | `development-agent`, project owner | 2027-03-28 | In progress. [PR 32](https://github.com/jigneshvasoya/uno-game/pull/32) ends unused PINs 30 days after it is installed. Until then they still work. |
| SEC-025 | Temporary passwords never expire (T20) | Low | Threat model | `requirements-agent` | 2027-06-26 | Open |
| SEC-026 | An open admin area has no overall time limit, so a stolen admin session can keep it open (T21) | Medium | Threat model | `requirements-agent` | 2027-03-28 | Open |
| SEC-027 | An admin can reset a player's password and see their cards (T22) | Low | Threat model | none | none | Accepted by the project owner, 2026-12-28: only the owner makes admins, and each reset is in the activity list |
| SEC-028 | Visitors still see names at the table while the public history is off (T23) | Low | Threat model | `requirements-agent` | 2027-06-26 | Fixed in [PR 32](https://github.com/jigneshvasoya/uno-game/pull/32), 2026-12-28 |
| SEC-029 | The admin password is plain text in `.env`, in the container's settings and in copies of the folder (T24) | Medium | Threat model | `build-agent` | 2027-03-28 | In progress. In [PR 36](https://github.com/jigneshvasoya/uno-game/pull/36), `scripts/stack.sh` makes the file readable by its owner only. Left: backups and copies of the folder, the container's settings, and starting with `docker compose up` instead of the script. |
| SEC-030 | An admin password changed on the site, or a removed admin, is undone from `.env` at the next start (T25) | Low | Threat model | none | none | Accepted by the project owner, 2026-12-28, with [ADR-012](../design/decisions/ADR-012-admin-from-env.md): `.env` is the one place for this password |
| SEC-031 | A stranger can sign up with a name like a sample user, and the users page does not show the difference (T26) | Low | Threat model | `requirements-agent` | 2027-06-26 | Open |
