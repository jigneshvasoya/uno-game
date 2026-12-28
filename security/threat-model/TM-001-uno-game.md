# TM-001: UNO game threat model

- **Status:** Draft, for the project owner to review
- **Checked:** 2026-12-28, at commit [`ae3866e`](https://github.com/jigneshvasoya/uno-game/commit/ae3866ed2b909803b0ab9d2c3f7d4baed58736e3). It covers passwords, sign-up approval and the admin area from [PR 31](https://github.com/jigneshvasoya/uno-game/pull/31). The version numbers and release scripts from [PR 30](https://github.com/jigneshvasoya/uno-game/pull/30) run only on the owner's computer and add no route, port or stored data, so they bring no new threat.
- **Maintained by:** `threat-model-agent`
- **Design:** [DES-001](../../design/architecture/DES-001-system-architecture.md), [DES-005](../../design/features/DES-005-accounts-and-approval.md), [DES-006](../../design/features/DES-006-admin-area-and-features.md)

## Summary

The game itself is well defended: the server judges every move and never sends one player another's cards. All four High threats are fixed. The last one was that a stranger could hold the only table (T3): now an admin must accept each new player, and can block a player or end a game.

The admin area brings new threats, all Medium or Low. Two matter most, because they can keep an admin away just when they are needed:

- **A flood of sign-ups slows or refuses everyone's sign-in (T17).** Sign-ups and sign-ins share four places for checking passwords.
- **Anyone who knows an admin's name can keep that name locked (T18).** An admin who is already signed in is not affected.

One more needs action at the update: an old account that nobody has moved to a password still opens with its PIN (T19).

## Scope and assumptions

The model covers the Go server, React client, PostgreSQL store and Docker Compose stack. Threats are sorted with STRIDE: spoofing, tampering, repudiation, information disclosure, denial of service and elevation of privilege.

- **Exposure:** ratings assume the game will be reachable from the internet through an HTTPS proxy, as DES-001 describes.
- **Stakes:** the site holds names, password hashes, PIN hashes not yet replaced, game results and a list of what admins did. It has no email addresses or payments.
- **Not covered:** the owner's computer, the GitHub account and Docker itself. The running stack on the owner's computer was not inspected.

Threats marked **Tested** were tried on a throwaway copy of the server. The tests for T3, T7, T11, T15, T17, T18 and T23 used one with its own PostgreSQL, on 4 processor cores. The others come from reading the code and settings.

## System and trust boundaries

Data crosses three trust boundaries, drawn as dashed boxes. The app is the only place where rules and access are enforced, so most threats sit at B1 and B2.

```mermaid
%%{init: {"theme": "base", "themeVariables": {"fontFamily": "Segoe UI, Helvetica, Arial, sans-serif", "fontSize": "14px", "primaryColor": "#EEF2FF", "primaryBorderColor": "#4F46E5", "primaryTextColor": "#1E293B", "secondaryColor": "#F1F5F9", "tertiaryColor": "#F8FAFC", "lineColor": "#64748B", "textColor": "#64748B", "clusterBkg": "#F8FAFC", "clusterBorder": "#94A3B8", "edgeLabelBackground": "#FFFFFF", "noteBkgColor": "#FFF7E6", "noteBorderColor": "#F59E0B", "noteTextColor": "#1E293B", "actorBkg": "#EEF2FF", "actorBorder": "#4F46E5", "actorTextColor": "#1E293B", "actorLineColor": "#94A3B8", "signalColor": "#64748B", "signalTextColor": "#64748B", "sequenceNumberColor": "#FFFFFF"}}}%%
flowchart TB
  subgraph B1[B1 Browsers: untrusted, can send anything.<br>On the owner's computer now, the internet later]
    BR[Visitor, player<br>or admin browser]
  end
  subgraph B2[B2 Proxy network: cannot reach the database]
    PX[proxy<br>Traefik, ends HTTPS]
  end
  subgraph B3[B3 Compose network: no database port published]
    SRV[server<br>sign-in, approval, limits,<br>admin area, streams]
    TBL[table and game<br>rules, per-player views]
    STO[store<br>all database access]
    CLI[admin command<br>run on the server computer]
    DB[(PostgreSQL<br>password, PIN and session hashes,<br>current game, results,<br>flags, admin activity)]
  end
  BR <-- "HTTPS: password, cookie, moves,<br>admin changes, views" --> PX
  PX <-- "HTTP and forwarded headers" --> SRV
  SRV --> TBL --> STO
  SRV --> STO
  CLI --> STO
  STO <-- "SQL with a password, no TLS" --> DB

  classDef client fill:#EEF2FF,stroke:#4F46E5,stroke-width:1.5px,color:#1E293B
  classDef proxy fill:#F1F5F9,stroke:#64748B,stroke-width:1.5px,color:#334155
  classDef app fill:#E6F8FC,stroke:#00ADD8,stroke-width:1.5px,color:#0B4F5C
  classDef db fill:#EAF0F7,stroke:#336791,stroke-width:1.5px,color:#1E3A5F
  class BR client
  class PX proxy
  class SRV,TBL,STO,CLI app
  class DB db
  style B1 fill:#FEF2F2,stroke:#DC2626,stroke-width:1.5px,stroke-dasharray:6 4,color:#7F1D1D
  style B2 fill:#FFF7E6,stroke:#F59E0B,stroke-width:1.5px,stroke-dasharray:6 4,color:#78350F
  style B3 fill:#F8FAFC,stroke:#94A3B8,stroke-width:1.5px,stroke-dasharray:6 4,color:#334155
```

Visitors can open the live event stream, which names the players at the table but never sends cards. They can read the ranking and finished games unless an admin turns off the public history. Waiting and blocked players get no more than a visitor.

The admin command needs the database password, so it works only for someone who already controls the server computer.

## How a stranger could keep admins away

No High threat is open. This shows how two Medium ones could work around the fix for T3, which needs an admin who can sign in.

```mermaid
%%{init: {"theme": "base", "themeVariables": {"fontFamily": "Segoe UI, Helvetica, Arial, sans-serif", "fontSize": "14px", "primaryColor": "#EEF2FF", "primaryBorderColor": "#4F46E5", "primaryTextColor": "#1E293B", "secondaryColor": "#F1F5F9", "tertiaryColor": "#F8FAFC", "lineColor": "#64748B", "textColor": "#64748B", "clusterBkg": "#F8FAFC", "clusterBorder": "#94A3B8", "edgeLabelBackground": "#FFFFFF", "noteBkgColor": "#FFF7E6", "noteBorderColor": "#F59E0B", "noteTextColor": "#1E293B", "actorBkg": "#EEF2FF", "actorBorder": "#4F46E5", "actorTextColor": "#1E293B", "actorLineColor": "#94A3B8", "signalColor": "#64748B", "signalTextColor": "#64748B", "sequenceNumberColor": "#FFFFFF"}}}%%
flowchart LR
  V[Visitor] --> F[Send sign-ups<br>without stopping]
  V --> L[Send 5 wrong passwords<br>for an admin's name,<br>every 15 minutes]
  F --> T17{{T17: sign-in slow<br>or refused for all}}
  L --> T18{{T18: admin cannot<br>sign in}}
  T17 --> H[No admin to accept players,<br>end a game or close sign-ups]
  T18 --> H

  classDef actor fill:#EEF2FF,stroke:#4F46E5,stroke-width:1.5px,color:#1E293B
  classDef step fill:#FFF7E6,stroke:#F59E0B,stroke-width:1.5px,color:#78350F
  classDef harm fill:#FEF2F2,stroke:#DC2626,stroke-width:1.5px,color:#7F1D1D
  class V actor
  class F,L step
  class T17,T18,H harm
```

An admin whose admin area is already open can still close sign-ups, which stops the password work of the flood. **Tested** only that the admin area still answers during a flood.

## Assets and attackers

| Asset | Why it matters |
|---|---|
| Hidden cards and the draw pile | Seeing them ruins the game |
| Passwords, unused PINs and session cookies | They let someone play as another player; a password may be reused elsewhere |
| Admin accounts | They accept, block and reset players, end games and switch features |
| The single table | One game runs at a time, so blocking it stops everyone |
| Admin activity list | The only record of what admins did |
| Results and ranking | Kept for good, and cannot be rebuilt if lost |
| Database password | Gives full control of all stored data |

| Attacker | What they can do |
|---|---|
| Visitor | Call every public route, create accounts, open streams |
| Waiting player | Nothing more than a visitor, except change their password and sign out |
| Accepted player | Join, send any move, pause, leave, use several accounts |
| Admin, or someone with an admin's session | Everything in the admin area, but not make another admin |
| Someone on the same network | Nothing today: no port is published to the network |
| Someone with a stolen backup or volume | Guess passwords and unused PINs offline |
| Compromised package or base image | Run code inside the app |

## Threats, highest risk first

A rating combines how easy the attack is with how much it harms play or accounts. T1 to T16 are `SEC-001` to `SEC-016` in the [risk register](../risk-register.md), and T17 to T23 are `SEC-022` to `SEC-028`.

**Fix by** follows the [vulnerability management policy](../soc2/policies/vulnerability-management.md): 30 days for High, 90 for Medium and 180 for Low, counted from 2026-12-28. Threats have no CVSS score, so the rating sets the deadline. For packages, the published score sets it.

| ID | Threat | STRIDE | Rating | Fix by | What the code does today |
|---|---|---|---|---|---|
| T1 | Guess a player's password or PIN by sending many sign-ins at once | Spoofing | **High** | fixed | Each attempt is counted before it is checked, since [PR 24](https://github.com/jigneshvasoya/uno-game/pull/24). Changing a password and opening the admin area count the same way. **Tested** in PR 24: 5 of 1,000 parallel sign-ins were checked, against 1,000 of 1,000 before. |
| T2 | Block sign-in for everyone with 20 wrong passwords | Denial of service | **High** | fixed | Since [PR 24](https://github.com/jigneshvasoya/uno-game/pull/24), the app trusts forwarded addresses only from the proxy it is given in `TRUSTED_PROXIES`, which [PR 26](https://github.com/jigneshvasoya/uno-game/pull/26) sets to the stack's own proxy. **Tested** behind nginx: 20 wrong tries block only their own address, and a forged `X-Forwarded-For` does not help. |
| T3 | Hold the only table with two throwaway accounts | Denial of service | **High** | fixed | Since [PR 31](https://github.com/jigneshvasoya/uno-game/pull/31), [every game route refuses a player](../../code/internal/server/auth.go) whom no admin has accepted, and an admin can block a player or end any game. A blocked player cannot keep a seat by joining at the same moment. **Tested.** An accepted player can still pause a game for up to 24 hours, until an admin ends it. |
| T4 | Read passwords and cookies on the network | Information disclosure | **High** | fixed | Since [PR 26](https://github.com/jigneshvasoya/uno-game/pull/26), a proxy in the stack adds HTTPS, and every port is published on `127.0.0.1` only. **Tested:** the session cookie is `Secure` over HTTPS, and neither port answers on the network. The certificate is self-signed, so the internet needs a public one first. |
| T5 | Create accounts without limit | Denial of service | Medium | 2027-03-28 | Sign-up still has no rate limit. New accounts can no longer play, but they take names in bulk and bury real sign-ups in the waiting list, where an admin declines them one at a time. An admin can close sign-ups. **Tested** before passwords: 60 of 60 accounts created in 4 seconds. |
| T6 | Exhaust memory or connections | Denial of service | Medium | 2027-03-28 | Visitors can open unlimited event streams, and a stalled request body never times out. The sign-in limiter keeps names with wrong passwords and names it refused, and never clears them: 1 million names kept 82 MB. **Tested** before passwords. |
| T7 | Keep using a stolen password or session | Spoofing | Medium | 2027-03-28 | Partly fixed in [PR 31](https://github.com/jigneshvasoya/uno-game/pull/31): a new password ends the player's other sessions, an admin can reset a password, and an open stream closes at sign-out. A sign-in under way when the password changes gets no session. **Tested.** Left: sessions last 90 days, and changing the password [keeps the same cookie](../../code/internal/server/auth.go), so a copy of that cookie works until its owner signs out. **Tested.** |
| T8 | Attack or cheat without leaving a trace | Repudiation | Medium | 2027-03-28 | The new activity list records each admin change. Still not recorded: sign-ins, lockouts, new accounts, moves, wrong admin passwords and opening the admin area. The list keeps names, not account numbers, and a player can sign up as "Server computer", the name it uses for the admin command. |
| T9 | Lose the history | Denial of service | Medium | 2027-03-28 | Results sit on one Docker volume, and no backup is set up. |
| T10 | Play several seats, or farm the ranking | Tampering | Medium | 2027-03-28 | One person can join with several accounts, see all their hands, and record wins against themselves. Each new account now needs an admin to accept it, but nothing shows the admin that two belong to one person. Accounts from before the update are accepted already. |
| T11 | Lock a named player out for 15 minutes | Denial of service | Medium | accepted | 5 wrong passwords lock a name, for sign-in and for changing its password. **Tested.** [ADR-009](../../design/decisions/ADR-009-name-and-password.md) accepts this for players. For admins, see T18. |
| T12 | Recover passwords from a stolen database copy | Information disclosure | Low | 2027-06-26 | Passwords are now Argon2id hashes, which are slow to guess. PINs not yet replaced are still bcrypt hashes with only 1 million possibilities: trying them all takes about 19 processor-hours per player. |
| T13 | Exploit an outdated package | Elevation of privilege | Low | fixed | The outdated Go modules were updated in [PR 23](https://github.com/jigneshvasoya/uno-game/pull/23). The Security workflow checks weekly for new flaws; see the [static analysis report](../static-analysis/report.md). |
| T14 | Do more damage after a break-in | Elevation of privilege | Low | 2027-06-26 | The app uses the database's superuser account, so it could also rewrite the admin activity. Since [PR 28](https://github.com/jigneshvasoya/uno-game/pull/28) the database container no longer runs as root. The proxy is read-only and without extra rights; the app and database containers are not, and none has a memory limit. |
| T15 | Pose as another player with a look-alike name | Spoofing | Low | 2027-06-26 | Names accept letters from any alphabet, so a Cyrillic "о" passes for a Latin "o", and an invisible letter (U+3164) can be added to a taken name. **Tested.** An admin could accept the wrong person, as the users page shows only the name. |
| T16 | Script injection or framing | Tampering | Low | 2027-06-26 | No injection path was found, also in the admin pages. The server sends no security headers as a second line of defense. **Tested.** |
| T17 | Slow or block sign-in for everyone with a flood of sign-ups | Denial of service | Medium | 2027-03-28 | [Four password checks run at once](../../code/internal/password/password.go), shared by sign-up, sign-in and opening the admin area. The rest wait up to 5 seconds, then get an error. Sign-up is not limited, though a taken name is refused before this work. **Tested** with new names: with 1,500 sign-ups waiting at all times, others took about 5 seconds and 24 of 40 were refused. With 100 waiting, sign-in took about 1 second. Signed-in players are not affected. |
| T18 | Keep an admin from signing in | Denial of service | Medium | 2027-03-28 | 5 wrong passwords for an admin's name lock their sign-in, and can be repeated every 15 minutes. **Tested.** The admin command cannot clear the lock, which is in the server's memory; a restart does. The admin area counts wrong passwords separately, so an admin who is already signed in can still open it. **Tested.** |
| T19 | Take over an old account through its unused PIN | Spoofing | Medium | 2027-03-28 | Players from before the update are accepted already, and their [PIN works until someone uses it](../../code/internal/store/migrations/003_accounts_and_admin.sql). Whoever does so first chooses the password and owns the account. The 5-try lock slows guessing, but a common PIN can be found by trying it on many names. Test players (SEC-021) share one PIN that is in the git history. |
| T20 | Get a player's temporary password | Spoofing | Low | 2027-06-26 | A reset password has four random words, too many to guess on the site, but it [never expires](../../code/internal/store/admin.go). Someone who sees the message, or persuades an admin that they are the player, can take the account. The reset is in the activity list. |
| T21 | Run the site with a stolen admin session or password | Elevation of privilege | Medium | 2027-03-28 | A copied cookie does not open the admin area without the password. While the area is open it does, and [each request adds 30 minutes](../../code/internal/server/admin.go) with no overall limit. There is no second sign-in step, which REQ-004 leaves out. Admins cannot be blocked or reset, or made, from the website. |
| T22 | See cards or take over players as a dishonest admin | Elevation of privilege | Low | 2027-06-26 | The admin area never shows cards. But an admin can reset a player's password, sign in as them and see their hand. The reset is in the activity list and signs the player out. Only the owner makes admins. |
| T23 | Learn player names while the public history is off | Information disclosure | Low | 2027-06-26 | The [event stream still names the players at the table](../../code/internal/table/view.go) to visitors. **Tested.** Sign-in and sign-up also show whether a name is in use. REQ-013-AC10 covers only the history, player and ranking routes, so this is as designed. |

## Defenses that hold

- **Hidden cards:** each player's view is built on the server, and [tests check](https://github.com/jigneshvasoya/uno-game/blob/b59d64f/code/internal/table/table_test.go#L424) that it hides other hands.
- **Moves:** the server checks the turn, the card and the table version for each move. Shuffling uses `crypto/rand`.
- **Database access:** every query uses parameters, and the database port is not published.
- **Accounts:** the server checks approval, the block and the must-choose-password step on every game route. Blocking or resetting a player ends their sessions and closes their streams at once.
- **Admin area:** each request checks the session, the admin mark and the 30 minutes in the database. The website cannot make an admin. Each change is saved together with its activity entry.
- **Passwords:** Argon2id, with a list of common passwords refused. A temporary password is shown once and never logged.
- **Sessions:** tokens are 128-bit random values, stored only as hashes, in an `HttpOnly`, `SameSite=Lax` cookie. Requests from other sites are refused.
- **Input and image:** request bodies stop at 4 KB, names are shown only as text, and the container runs without a shell or root.

## Recommended fixes, in order

Fixes 6 and 11 should be done before the site is public, and fix 12 when this update is installed. New rules go into a requirement or design and are approved before they are coded.

| Order | Fix | Covers | Approval needed first |
|---|---|---|---|
| 1 | Count each sign-in attempt before checking the PIN, and give it back if the PIN is right (done in PR 24) | T1 | None: DES-001 already sets the 5-try limit |
| 2 | Pass `TRUSTED_PROXIES` through Compose, and document the value for the chosen proxy (done in PR 24) | T2 | None |
| 3 | Let an administrator accept each new player before they can play, block a player and end the game (done in [PR 31](https://github.com/jigneshvasoya/uno-game/pull/31)) | T3; helps with T5 and T10 | Approved in REQ-011 and REQ-012 |
| 4 | Add an HTTPS proxy, and publish the app's port on `127.0.0.1` by default (done in PR 26) | T4 | Approved in DES-001 |
| 5 | Add an admin's password reset, and end sessions and streams when a password changes (done in [PR 31](https://github.com/jigneshvasoya/uno-game/pull/31)). Left: give a new cookie when the password changes | T7 | DES-005 change for the new cookie |
| 6 | Limit sign-ups and open streams per address, keep password checks free for sign-in, add read and idle timeouts, and clear old limiter entries | T5, T6, T17 | DES-001 and DES-005 change |
| 7 | Log sign-ins, lockouts, new accounts, wrong admin passwords, opening the admin area and game endings, without passwords or tokens. Refuse the name "Server computer" | T8 | DES-001 and REQ-004 change |
| 8 | Schedule `pg_dump`, store the copies encrypted, and test a restore | T9, T12 | None |
| 9 | Update the Go modules (done in PR 23) | T13 | None |
| 10 | Use a limited database account, container limits and security headers | T14, T16 | DES-001 change |
| 11 | Keep an admin able to sign in while their name is under attack, for example by counting wrong passwords for each name and address together | T18 | ADR-009 change |
| 12 | Block test players and old accounts nobody claims, and give unused PINs an end date | T19 | None to block; REQ-004 change for the end date |
| 13 | End the admin area after a fixed time, and let temporary passwords expire | T20, T21 | REQ-012 and DES-006 change |
| 14 | Refuse invisible letters and names that mix alphabets | T15 | REQ-004 change |
| 15 | Hide names at the table from visitors while the public history is off | T23 | REQ-013 change, if the owner wants it |

## Accepted risks and open questions

The owner accepted one risk with [ADR-009](../../design/decisions/ADR-009-name-and-password.md): anyone can lock a named player out for 15 minutes (T11). It also says that a PIN nobody replaces stays weak in a stolen database copy (T12).

The owner answered two questions on 2026-12-28:

- **Who can reach the game:** only the owner's computer for now, and the internet later. The ratings keep assuming the internet.
- **Who can sign up:** anyone, but an administrator accepts each new player. That is now built.

Open for the owner:

- **Locked admin (T18):** ADR-009 speaks of players. Is the same lock acceptable for an admin's name, or should fix 11 be done?
- **Unused PINs (T19):** should they stop working after a date? The player would then ask an admin for a reset.
- **Names at the table (T23):** should visitors still see them while the public history is off?

T22 needs no fix if the owner trusts every admin; only the owner can accept it.

Review this model when the site gets a public address, when the sign-in method changes, or when more than one table is allowed.
