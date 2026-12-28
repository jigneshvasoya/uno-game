# TM-001: UNO game threat model

- **Status:** Draft, for the project owner to review
- **Checked:** 2026-12-28, at commit [`3805f73`](https://github.com/jigneshvasoya/uno-game/commit/3805f73). It covers the accounts and admin area from [PR 31](https://github.com/jigneshvasoya/uno-game/pull/31) and [PR 32](https://github.com/jigneshvasoya/uno-game/pull/32), and the admin created from `.env` and the sample users from [PR 36](https://github.com/jigneshvasoya/uno-game/pull/36). It also covers the limits, the security log, the daily copies and the password hash from [PR 45](https://github.com/jigneshvasoya/uno-game/pull/45), and the rules for names, the end of temporary passwords, the limited database account and the browser rules from [PR 46](https://github.com/jigneshvasoya/uno-game/pull/46). The OWASP scan can harm a game it is pointed at, so it refuses one that has players.
- **Maintained by:** `threat-model-agent`
- **Design:** [DES-001](../../design/architecture/DES-001-system-architecture.md), [DES-005](../../design/features/DES-005-accounts-and-approval.md), [DES-006](../../design/features/DES-006-admin-area-and-features.md)

## Summary

The game itself is well defended: the server judges every move and never sends one player another's cards. All four High threats are fixed: an admin accepts each new player, and can block a player or end a game, so a stranger can no longer hold the only table (T3). [PR 45](https://github.com/jigneshvasoya/uno-game/pull/45) fixed every Medium threat that the owner has not accepted, and [PR 46](https://github.com/jigneshvasoya/uno-game/pull/46) every Low one that needed code.

What is left was accepted by the owner, except for two old backups that still hold PIN hashes (T12). These matter most:

- **Someone can play with several accounts (T10).** The owner accepted this. The security page shows accounts that share an address.
- **Whoever sees a temporary password can use it for 3 days (T20).**
- **All copies of the database are on the same computer (T9).** The owner accepted that losing it loses everything.

[PR 45](https://github.com/jigneshvasoya/uno-game/pull/45) also added things to protect: a security log with network addresses, and daily copies of the database. Both can be read only by admins or on the server computer, and both are deleted after a while.

## Scope and assumptions

The model covers the Go server, React client, PostgreSQL store and Docker Compose stack. Threats are sorted with STRIDE: spoofing, tampering, repudiation, information disclosure, denial of service and elevation of privilege.

- **Exposure:** ratings assume the game will be reachable from the internet through an HTTPS proxy, as DES-001 describes.
- **Stakes:** the site holds names, password hashes, game results, a list of what admins did, and for 90 days the network addresses of sign-ins. It has no email addresses or payments.
- **Not covered:** the owner's computer, the GitHub account and Docker itself, except the `.env` file and the settings the containers get. The running stack on the owner's computer was not inspected.

Threats marked **Tested** were tried on a throwaway copy of the server. The project's own tests check the fixes of PR 45 and PR 46, on a throwaway stack. The tests for T3, T7, T11, T15, T17, T18, T19, T23, T25 and T26 used one with its own PostgreSQL, on 4 processor cores. The others come from reading the code and settings.

## System and trust boundaries

Data crosses three trust boundaries, drawn as dashed boxes. The app is the only place where rules and access are enforced, so most threats sit at B1 and B2.

```mermaid
%%{init: {"theme": "base", "themeVariables": {"fontFamily": "Segoe UI, Helvetica, Arial, sans-serif", "fontSize": "14px", "primaryColor": "#EEF2FF", "primaryBorderColor": "#4F46E5", "primaryTextColor": "#1E293B", "secondaryColor": "#F1F5F9", "tertiaryColor": "#F8FAFC", "lineColor": "#64748B", "textColor": "#64748B", "clusterBkg": "#F8FAFC", "clusterBorder": "#94A3B8", "edgeLabelBackground": "#FFFFFF", "noteBkgColor": "#FFF7E6", "noteBorderColor": "#F59E0B", "noteTextColor": "#1E293B", "actorBkg": "#EEF2FF", "actorBorder": "#4F46E5", "actorTextColor": "#1E293B", "actorLineColor": "#94A3B8", "signalColor": "#64748B", "signalTextColor": "#64748B", "sequenceNumberColor": "#FFFFFF"}}}%%
flowchart TB
  ENV[.env on the server computer<br>database password, admin name and<br>password hash, sample users on or off]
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
    MIG[migrate<br>before each start]
    DB[(PostgreSQL<br>password and session hashes,<br>current game, results, flags,<br>admin activity, security log)]
    BAK[backup<br>copies once a day]
  end
  BR <-- "HTTPS: password, cookie, moves,<br>admin changes, views" --> PX
  PX <-- "HTTP and forwarded headers" --> SRV
  SRV --> TBL --> STO
  SRV --> STO
  CLI --> STO
  ENV -- "read at each start" --> SRV
  STO <-- "limited account,<br>password, no TLS" --> DB
  ENV -- "owner's password" --> MIG -- "tables and rights" --> DB
  DB --> BAK --> COP[var/backups on the<br>server computer:<br>newest three copies]

  classDef client fill:#EEF2FF,stroke:#4F46E5,stroke-width:1.5px,color:#1E293B
  classDef proxy fill:#F1F5F9,stroke:#64748B,stroke-width:1.5px,color:#334155
  classDef app fill:#E6F8FC,stroke:#00ADD8,stroke-width:1.5px,color:#0B4F5C
  classDef file fill:#FFF7E6,stroke:#F59E0B,stroke-width:1.5px,color:#78350F
  classDef db fill:#EAF0F7,stroke:#336791,stroke-width:1.5px,color:#1E3A5F
  class BR client
  class PX proxy
  class SRV,TBL,STO,CLI,BAK,MIG app
  class DB db
  class ENV,COP file
  style B1 fill:#FEF2F2,stroke:#DC2626,stroke-width:1.5px,stroke-dasharray:6 4,color:#7F1D1D
  style B2 fill:#FFF7E6,stroke:#F59E0B,stroke-width:1.5px,stroke-dasharray:6 4,color:#78350F
  style B3 fill:#F8FAFC,stroke:#94A3B8,stroke-width:1.5px,stroke-dasharray:6 4,color:#334155
```

Visitors can open the live event stream, which names the players at the table but never sends cards. They can also read the ranking and finished games. When an admin turns off the public history, they get neither, only how many players are at the table. Waiting and blocked players get no more than a visitor.

The app signs in to the database with an account that can play the game, but not change tables or rewrite the logs. Only the `migrate` step, the backups and the database itself have the owner's password.

The admin command needs a database password, so it works only for someone who already controls the server computer. The server also creates an admin at each start, from `.env`, before it answers any request.

## How a stranger could keep admins away

No High threat is open. The fix for T3 needs an admin who can sign in, and this shows how a stranger could prevent that. Since [PR 45](https://github.com/jigneshvasoya/uno-game/pull/45), a flood of sign-ups (T17) no longer holds up sign-ins. Wrong passwords (T18) work only from the admin's own network.

```mermaid
%%{init: {"theme": "base", "themeVariables": {"fontFamily": "Segoe UI, Helvetica, Arial, sans-serif", "fontSize": "14px", "primaryColor": "#EEF2FF", "primaryBorderColor": "#4F46E5", "primaryTextColor": "#1E293B", "secondaryColor": "#F1F5F9", "tertiaryColor": "#F8FAFC", "lineColor": "#64748B", "textColor": "#64748B", "clusterBkg": "#F8FAFC", "clusterBorder": "#94A3B8", "edgeLabelBackground": "#FFFFFF", "noteBkgColor": "#FFF7E6", "noteBorderColor": "#F59E0B", "noteTextColor": "#1E293B", "actorBkg": "#EEF2FF", "actorBorder": "#4F46E5", "actorTextColor": "#1E293B", "actorLineColor": "#94A3B8", "signalColor": "#64748B", "signalTextColor": "#64748B", "sequenceNumberColor": "#FFFFFF"}}}%%
flowchart LR
  V[Visitor] --> F[Send sign-ups<br>without stopping]
  V --> L[Send 5 wrong passwords<br>for an admin's name,<br>every 15 minutes]
  F --> OK2[Stopped: 10 an hour from<br>one address, and sign-ins<br>do not wait for them]
  L -- "from another network" --> OK[Stopped: only the<br>sender is refused]
  L -- "from the admin's<br>own network" --> T18{{T18: admin cannot<br>sign in there}}
  T18 --> H[No admin to accept players,<br>end a game or close sign-ups]

  classDef actor fill:#EEF2FF,stroke:#4F46E5,stroke-width:1.5px,color:#1E293B
  classDef step fill:#FFF7E6,stroke:#F59E0B,stroke-width:1.5px,color:#78350F
  classDef harm fill:#FEF2F2,stroke:#DC2626,stroke-width:1.5px,color:#7F1D1D
  classDef good fill:#ECFDF5,stroke:#059669,stroke-width:1.5px,color:#064E3B
  class V actor
  class F,L step
  class T18,H harm
  class OK,OK2 good
```

A flood from many addresses can still fill the 200 places of the waiting list. New players then cannot sign up until an admin clears it, but nobody who has an account is affected.

## Assets and attackers

| Asset | Why it matters |
|---|---|
| Hidden cards and the draw pile | Seeing them ruins the game |
| Passwords and session cookies | They let someone play as another player; a password may be reused elsewhere |
| Admin accounts | They accept, block and reset players, end games and switch features |
| The single table | One game runs at a time, so blocking it stops everyone |
| Admin activity list and security log | The only record of what admins did, and who came in from where |
| Results and ranking | Kept for good, and cannot be rebuilt if lost |
| Database passwords, in `.env` | The owner's gives full control of all stored data, but only from the server computer |
| Admin password, as a hash in `.env` | Opens the admin area from anywhere the site can be reached |

| Attacker | What they can do |
|---|---|
| Visitor | Call every public route, create accounts, open streams |
| Waiting player | Nothing more than a visitor, except change their password and sign out |
| Accepted player | Join, send any move, pause, leave, use several accounts |
| Admin, or someone with an admin's session | Everything in the admin area, but not make another admin |
| Someone on the same network | Nothing today: no port is published to the network |
| Someone with a stolen backup or volume | Guess passwords offline, and read names and the network addresses of 90 days. Copies made before PR 45 also hold PIN hashes |
| Someone with a copy of `.env`, or who can run Docker on the server computer | Guess the admin password from its hash, which is slow. Change the settings, if they can also write |
| Compromised package or base image | Run code inside the app |

## Threats, highest risk first

A rating combines how easy the attack is with how much it harms play or accounts. T1 to T16 are `SEC-001` to `SEC-016` in the [risk register](../risk-register.md), T17 to T23 are `SEC-022` to `SEC-028`, and T24 to T26 are `SEC-029` to `SEC-031`.

**Fix by** follows the [vulnerability management policy](../soc2/policies/vulnerability-management.md): 30 days for High, 90 for Medium and 180 for Low, counted from 2026-12-28. Threats have no CVSS score, so the rating sets the deadline. For packages, the published score sets it.

| ID | Threat | STRIDE | Rating | Fix by | What the code does today |
|---|---|---|---|---|---|
| T1 | Guess a player's password or PIN by sending many sign-ins at once | Spoofing | **High** | fixed | Each attempt is counted before it is checked, since [PR 24](https://github.com/jigneshvasoya/uno-game/pull/24). Changing a password and opening the admin area count the same way. **Tested** in PR 24: 5 of 1,000 parallel sign-ins were checked, against 1,000 of 1,000 before. |
| T2 | Block sign-in for everyone with 20 wrong passwords | Denial of service | **High** | fixed | Since [PR 24](https://github.com/jigneshvasoya/uno-game/pull/24), the app trusts forwarded addresses only from the proxy it is given in `TRUSTED_PROXIES`, which [PR 26](https://github.com/jigneshvasoya/uno-game/pull/26) sets to the stack's own proxy. **Tested** behind nginx: 20 wrong tries block only their own address, and a forged `X-Forwarded-For` does not help. Since [PR 32](https://github.com/jigneshvasoya/uno-game/pull/32), an IPv6 address counts as its first 64 bits, so one connection cannot get new tries by changing address. **Tested.** People who share an address share its 20 tries. |
| T3 | Hold the only table with two throwaway accounts | Denial of service | **High** | fixed | Since [PR 31](https://github.com/jigneshvasoya/uno-game/pull/31), [every game route refuses a player](../../code/internal/server/auth.go) whom no admin has accepted, and an admin can block a player or end any game. A blocked player cannot keep a seat by joining at the same moment. **Tested.** An accepted player can still pause a game for up to 24 hours, until an admin ends it. |
| T4 | Read passwords and cookies on the network | Information disclosure | **High** | fixed | Since [PR 26](https://github.com/jigneshvasoya/uno-game/pull/26), a proxy in the stack adds HTTPS, and every port is published on `127.0.0.1` only. **Tested:** the session cookie is `Secure` over HTTPS, and neither port answers on the network. The certificate is self-signed, so the internet needs a public one first. |
| T5 | Create accounts without limit | Denial of service | Medium | fixed | Since [PR 45](https://github.com/jigneshvasoya/uno-game/pull/45), one address can sign up [10 players an hour](../../code/internal/server/floods.go), and at most 200 can wait for an admin. **Tested.** Someone with many addresses can still fill the waiting list, which stops only new sign-ups. |
| T6 | Exhaust memory or connections | Denial of service | Medium | fixed | Since [PR 45](https://github.com/jigneshvasoya/uno-game/pull/45), one address can have 50 event streams open and the server 1,000, with places kept for accepted players. A slow request body or stream is closed after 15 seconds and an idle connection after 2 minutes, and [the limiter forgets](../../code/internal/server/auth.go) old entries. **Tested.** |
| T7 | Keep using a stolen password or session | Spoofing | Medium | fixed | A new password ends the player's other sessions, an admin can reset a password, and an open stream closes at sign-out, since [PR 31](https://github.com/jigneshvasoya/uno-game/pull/31). Since [PR 45](https://github.com/jigneshvasoya/uno-game/pull/45) it also [replaces the cookie](../../code/internal/server/auth.go), so a copy stops working. **Tested.** A stolen session that nobody notices still lasts up to 90 days. |
| T8 | Attack or cheat without leaving a trace | Repudiation | Medium | fixed | Since [PR 45](https://github.com/jigneshvasoya/uno-game/pull/45), a [security log](../../code/internal/store/security.go) keeps sign-ups, sign-ins, wrong passwords, locks and games for 90 days, with the account's number and the address. **Tested.** Nobody can sign up as "Server computer". Moves are not recorded. A wrong password for a name nobody has is not either, and an entry that cannot be saved goes to the server's own log. |
| T9 | Lose the history | Denial of service | Medium | fixed | Since [PR 45](https://github.com/jigneshvasoya/uno-game/pull/45), the stack [copies the database](../../code/docker/db/backup.sh) once a day and keeps the newest three copies, with those of releases. **Tested.** All are on the same computer: the owner accepted on 2026-12-28 that losing it loses them too. |
| T10 | Play several seats, or farm the ranking | Tampering | Medium | accepted | One person can join with several accounts, see all their hands, and record wins against themselves. Each new account needs an admin to accept it. Since [PR 45](https://github.com/jigneshvasoya/uno-game/pull/45), the security page shows the address of each sign-up and sign-in, so an admin can see accounts that share one. The owner accepted the rest on 2026-12-28. |
| T11 | Lock a named player out for 15 minutes | Denial of service | Medium | accepted | 5 wrong passwords lock a player's name for everyone, for sign-in and for changing its password. **Tested.** [ADR-009](../../design/decisions/ADR-009-name-and-password.md) accepts this for players. Admins no longer have this lock; see T18. |
| T12 | Recover passwords from a stolen database copy | Information disclosure | Low | 2027-06-26 | Passwords are Argon2id hashes, which are slow to guess. PINs were bcrypt hashes with only 1 million possibilities: trying them all takes about 19 processor-hours per player. [PR 45](https://github.com/jigneshvasoya/uno-game/pull/45) deletes those that were left. **Tested.** Backups made before then keep them, and a player may use the same PIN elsewhere. |
| T13 | Exploit an outdated package | Elevation of privilege | Low | fixed | The outdated Go modules were updated in [PR 23](https://github.com/jigneshvasoya/uno-game/pull/23). The Security workflow checks weekly for new flaws; see the [static analysis report](../static-analysis/report.md). |
| T14 | Do more damage after a break-in | Elevation of privilege | Low | fixed | Since [PR 46](https://github.com/jigneshvasoya/uno-game/pull/46), the app signs in with [its own account](../../code/internal/store/account.go), which cannot change tables, accounts, finished games or the logs, and gets no other database password. Every container is read-only, without capabilities and with limits on memory and processes. **Tested.** Whoever breaks into the app can still change players and the current game, and add false entries to the logs. |
| T15 | Pose as another player with a look-alike name | Spoofing | Low | fixed | Since [PR 46](https://github.com/jigneshvasoya/uno-game/pull/46), a new name uses [one alphabet, no invisible letters](../../code/internal/server/names.go) and does not look like a name that exists. **Tested.** The table of look-alikes covers Cyrillic, Greek, Armenian and Latin, not every pair there is, and names from before stay. |
| T16 | Script injection or framing | Tampering | Low | fixed | No injection path was found, also in the admin pages. Since [PR 46](https://github.com/jigneshvasoya/uno-game/pull/46), [every answer tells the browser](../../code/internal/server/headers.go) to use only the game's own scripts and to refuse frames. **Tested** in a browser: nothing of the game is blocked. |
| T17 | Slow or block sign-in for everyone with a flood of sign-ups | Denial of service | Medium | fixed | Since [PR 45](https://github.com/jigneshvasoya/uno-game/pull/45), [sign-ups have one place](../../code/internal/password/password.go) for password work and everything else has three others, so a sign-in never waits for a sign-up. **Tested.** The limits of T5 refuse most of a flood before this work. |
| T18 | Keep an admin from signing in | Denial of service | Medium | fixed | Since [PR 32](https://github.com/jigneshvasoya/uno-game/pull/32), wrong passwords for an admin [count for the name and the network address together](../../code/internal/server/auth.go), so they lock only the address they came from ([ADR-011](../../design/decisions/ADR-011-admin-sign-in-lock.md)). **Tested:** after 5 wrong tries from one address, the admin signed in from another. What is left is listed under [What the fixes leave](#what-the-fixes-leave). |
| T19 | Take over an old account through its unused PIN | Spoofing | Medium | fixed | Since [PR 45](https://github.com/jigneshvasoya/uno-game/pull/45), the update [ends every PIN that is left](../../code/internal/store/migrations/006_security.sql), and the server deletes them at that start. An admin's reset lets the player back in. **Tested.** Until this version is installed, the 30 days of [PR 32](https://github.com/jigneshvasoya/uno-game/pull/32) still run. A player of an old account nobody claims cannot get in without the admin. |
| T20 | Get a player's temporary password | Spoofing | Low | fixed | A reset password has four random words, too many to guess on the site. Since [PR 46](https://github.com/jigneshvasoya/uno-game/pull/46) it [ends after 3 days](../../code/internal/store/admin.go), and only who knows it learns that it ended. **Tested.** Until then, someone who sees the message, or persuades an admin that they are the player, can take the account. Once PINs end, sign-in [tells anyone](../../code/internal/server/auth.go) which names need a reset, so an admin should make sure who is asking. The reset is in the activity list. |
| T21 | Run the site with a stolen admin session or password | Elevation of privilege | Medium | fixed | A copied cookie does not open the admin area without the password. While the area is open it does, but since [PR 45](https://github.com/jigneshvasoya/uno-game/pull/45) [4 hours at most](../../code/internal/server/admin.go), also in use. **Tested.** There is no second sign-in step, which REQ-004 leaves out. Admins cannot be blocked or reset, or made, from the website. |
| T22 | See cards or take over players as a dishonest admin | Elevation of privilege | Low | accepted | The admin area never shows cards. But an admin can reset a player's password, sign in as them and see their hand. The reset is in the activity list and signs the player out. Only the owner makes admins. |
| T23 | Learn player names while the public history is off | Information disclosure | Low | fixed | Since [PR 32](https://github.com/jigneshvasoya/uno-game/pull/32), [only accepted players get the names](../../code/internal/table/view.go) at the table. Others get the number of players, also on a stream that was already open. **Tested** as a visitor and as a waiting player. Sign-in and sign-up still show whether a name is in use. After a game, they learn how it ended, but not who won or ended it. The project's own test checks this for a game that a player ended. |
| T24 | Read the admin password from `.env`, the container or a copy | Information disclosure | Medium | fixed | Since [PR 45](https://github.com/jigneshvasoya/uno-game/pull/45), [`stack.sh`](../../scripts/stack.sh) replaces the password in `.env` with its Argon2id hash before it starts the server, so neither the file nor the [container's settings](../../code/docker/compose.yaml) hold it. **Tested.** The file is readable by its owner only. Left: a new password stays in plain text until the script runs, also with `docker compose up`, and copies of the folder from before still hold the old one. The server never logs it. Docker Compose can print the part after a `$` when the password is not in single quotes. |
| T25 | Return to a leaked admin password, or to a removed admin | Elevation of privilege | Low | accepted | At each start, the [password in `.env` replaces any other](../../code/cmd/server/setup.go), and the account is made an admin again. An admin who changes a leaked password on the site is not told that the old one returns at the next start, which can be a crash or a reboot. **Tested** for both. The activity list shows it as a change by "Server computer". An `ADMIN_PASSWORD` set in the shell that starts the stack wins over the file, so the acceptance tests use other names for theirs. [ADR-012](../../design/decisions/ADR-012-admin-from-env.md) chose this so that a forgotten password is easy to fix. |
| T26 | Get accepted by posing as a sample user | Spoofing | Low | fixed | Anyone can sign up as, say, "Sample Gita". Since [PR 46](https://github.com/jigneshvasoya/uno-game/pull/46), the [users page](../../code/web/src/screens/admin/UsersPage.tsx) marks the real sample users, so an admin sees the difference. **Tested.** The names of the real ones are public, but their passwords are random and thrown away. After an admin resets one, whoever gets the temporary password has an accepted account (T20), and turning the samples off does not delete it once a password is chosen. **Tested.** |

### What the fixes leave

- **Copies of the database (T9, T12):** they hold password hashes and 90 days of network addresses. Only the owner's account on the server computer can read them. Two made before PR 45 also hold PIN hashes. The owner approved deleting them after the backup of 1.0.6.
- **The first limit counts addresses (T5):** people behind one address share its 10 sign-ups an hour. If the game is later put behind another proxy that hides addresses, everyone shares them.
- **The admin's own network (T18):** someone who shares the admin's address can still lock them out there. If the game is later put behind another proxy or tunnel, all visitors may appear to share one address, and the old problem returns. Check this before the game goes on the internet.
- **Guessing from many addresses (T18):** each address now gets its own 5 tries at an admin's password. ADR-011 counts about 480,000 tries a day from 1,000 addresses. One IPv6 customer can have more than that, because some providers give out 65,536 of the 64-bit ranges that count as one address. The 12-character minimum and the list of common passwords must hold, so an admin should not reuse a password from another site.
- **Finding out who is an admin (T18):** a name that is locked from one address but not from another belongs to an admin. With the default name "Admin" there is nothing to find out, so another `ADMIN_NAME` makes guessing a little harder.

## Defenses that hold

- **Hidden cards:** each player's view is built on the server, and [tests check](https://github.com/jigneshvasoya/uno-game/blob/b59d64f/code/internal/table/table_test.go#L424) that it hides other hands.
- **Moves:** the server checks the turn, the card and the table version for each move. Shuffling uses `crypto/rand`.
- **Database access:** every query uses parameters, the app's account has only the rights that playing needs, and the database port is not published.
- **Accounts:** the server checks approval, the block and the must-choose-password step on every game route. Blocking or resetting a player ends their sessions and closes their streams at once.
- **Admin area:** each request checks the session, the admin mark, the 30 minutes and the 4 hours in the database. The website cannot make an admin. Signing up with the name in `ADMIN_NAME` before the admin exists gains nothing: at the next start the password is replaced and the sign-ins end. **Tested.** Each change is saved together with its activity entry.
- **Passwords:** Argon2id, with a list of common passwords refused. A temporary password is shown once and never logged.
- **Sessions:** tokens are 128-bit random values, stored only as hashes, in an `HttpOnly`, `SameSite=Lax` cookie. Requests from other sites are refused.
- **Input and image:** request bodies stop at 4 KB, names are shown only as text, and the container runs without a shell or root.

## Recommended fixes, in order

New rules go into a requirement or design and are approved before they are coded.

| Order | Fix | Covers | Approval needed first |
|---|---|---|---|
| 1 | Count each sign-in attempt before checking the PIN, and give it back if the PIN is right (done in PR 24) | T1 | None: DES-001 already sets the 5-try limit |
| 2 | Pass `TRUSTED_PROXIES` through Compose, and document the value for the chosen proxy (done in PR 24) | T2 | None |
| 3 | Let an administrator accept each new player before they can play, block a player and end the game (done in [PR 31](https://github.com/jigneshvasoya/uno-game/pull/31)) | T3; helps with T5 and T10 | Approved in REQ-011 and REQ-012 |
| 4 | Add an HTTPS proxy, and publish the app's port on `127.0.0.1` by default (done in PR 26) | T4 | Approved in DES-001 |
| 5 | Add an admin's password reset, and end sessions and streams when a password changes (done in [PR 31](https://github.com/jigneshvasoya/uno-game/pull/31)). The new cookie came with [PR 45](https://github.com/jigneshvasoya/uno-game/pull/45) | T7 | Approved in DES-005 |
| 6 | Limit sign-ups and open streams per address, keep password checks free for sign-in, add read and idle timeouts, and clear old limiter entries (done in [PR 45](https://github.com/jigneshvasoya/uno-game/pull/45)) | T5, T6, T17 | Approved in REQ-011 and DES-005 |
| 7 | Log sign-ins, lockouts, new accounts, wrong admin passwords, opening the admin area and game endings, without passwords or tokens. Refuse the name "Server computer" (done in [PR 45](https://github.com/jigneshvasoya/uno-game/pull/45)) | T8 | Approved in REQ-004 and REQ-012 |
| 8 | Schedule `pg_dump` (done in [PR 45](https://github.com/jigneshvasoya/uno-game/pull/45)). Left: test a restore of the owner's copy, and delete copies that still hold PINs | T9, T12 | None |
| 9 | Update the Go modules (done in PR 23) | T13 | None |
| 10 | Use a limited database account, container limits and security headers (done in [PR 46](https://github.com/jigneshvasoya/uno-game/pull/46)) | T14, T16 | Approved in DES-001 and ADR-014 |
| 11 | Count wrong passwords for an admin by name and address together (done in [PR 32](https://github.com/jigneshvasoya/uno-game/pull/32)) | T18 | Approved in REQ-004-AC13 and ADR-011 |
| 12 | Give unused PINs an end date (done in [PR 32](https://github.com/jigneshvasoya/uno-game/pull/32)). [PR 45](https://github.com/jigneshvasoya/uno-game/pull/45) ends them at once | T19; helps with T12 | Approved in REQ-004-AC12 |
| 13 | End the admin area after a fixed time (done in [PR 45](https://github.com/jigneshvasoya/uno-game/pull/45)). Let temporary passwords expire (done in [PR 46](https://github.com/jigneshvasoya/uno-game/pull/46)) | T20, T21 | Approved in REQ-012 and REQ-004-AC17 |
| 14 | Refuse invisible letters, mixed alphabets and look-alike names (done in [PR 46](https://github.com/jigneshvasoya/uno-game/pull/46)) | T15 | Approved in REQ-004-AC15 and AC16 |
| 15 | Hide names at the table from visitors while the public history is off (done in [PR 32](https://github.com/jigneshvasoya/uno-game/pull/32)) | T23 | Approved in REQ-013-AC11 |

| 16 | Make `.env` readable by its owner only (done in `stack.sh`, [PR 36](https://github.com/jigneshvasoya/uno-game/pull/36)). Keep only a hash in it (done in [PR 45](https://github.com/jigneshvasoya/uno-game/pull/45)) | T24 | Approved in ADR-013 |
| 17 | Tell an admin who changes their password on the site to change `.env` too, or use the file only when its password has changed | T25 | Not needed: the owner accepted T25 |
| 18 | Mark the real sample users on the users page (done in [PR 46](https://github.com/jigneshvasoya/uno-game/pull/46)) | T26 | Approved in REQ-014-AC6 |

## Accepted risks and open questions

The owner accepted one risk with [ADR-009](../../design/decisions/ADR-009-name-and-password.md): anyone can lock a named player out for 15 minutes (T11). On 2026-12-28 the owner also accepted that one person can play with several accounts (T10), that the backups are on the same computer as the game (T9), that an admin can take over a player's account with a reset and see their cards (T22), and that the password in `.env` returns at each start (T25).

The owner answered these questions on 2026-12-28:

- **Who can reach the game:** only the owner's computer for now, and the internet later. The ratings keep assuming the internet.
- **Who can sign up:** anyone, but an administrator accepts each new player. That is now built.
- **Locked admin (T18):** fix it before the game goes on the internet. Done in [PR 32](https://github.com/jigneshvasoya/uno-game/pull/32).
- **Unused PINs (T19):** they [stop working](../../requirements/inbox/2026-12-28-medium-findings-approval.md) when the update with PR 45 is installed. The player then asks an admin for a reset.
- **Names at the table (T23):** visitors do not see them while the public history is off.

Those on T18, T19 and T23 are recorded in the [answers](../../requirements/inbox/2026-12-28-threat-model-answers.md).

No question is open for the owner.

Review this model when the site gets a public address, when the sign-in method changes, or when more than one table is allowed.
