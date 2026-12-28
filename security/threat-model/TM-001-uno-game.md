# TM-001: UNO game threat model

- **Status:** Draft, for the project owner to review
- **Checked:** 2026-12-28, at commit [`b59d64f`](https://github.com/jigneshvasoya/uno-game/commit/b59d64f0706fb5bd807e4b425387852b5d315540)
- **Maintained by:** `threat-model-agent`
- **Design:** [DES-001](../../design/architecture/DES-001-system-architecture.md)

## Summary

The game itself is well defended: the server judges every move and never sends one player another's cards. The weak points are around it, in sign-in, open sign-up and deployment. Fix four things before the site is reachable from the internet:

1. **The 5-try PIN lock can be bypassed (T1).** In a local test, 1,000 sign-in requests sent at once were all checked against the PIN.
2. **Twenty wrong PINs can block sign-in for everyone (T2).** Behind an HTTPS proxy, the shipped Compose file makes all players look like one address.
3. **A stranger can hold the only table for 24 hours at a time (T3).** Anyone can create two accounts, start a game and pause it.
4. **PINs and session cookies travel unencrypted (T4)** unless a proxy is added, and the port is open to the local network by default.

While the game is used only on the owner's computer, none of these is urgent.

## Scope and assumptions

The model covers the Go server, React client, PostgreSQL store and Docker Compose stack. Threats are sorted with STRIDE: spoofing, tampering, repudiation, information disclosure, denial of service and elevation of privilege.

- **Exposure:** ratings assume the game will be reachable from the internet through an HTTPS proxy, as DES-001 describes.
- **Stakes:** the site holds names, PIN hashes and game results. It has no email addresses or payments.
- **Not covered:** the owner's computer, the future proxy, the GitHub account and Docker itself. The running stack on the owner's computer was not inspected.

Threats marked **Tested** were reproduced on a throwaway copy of the server, with an in-memory store in place of PostgreSQL. The others come from reading the code and settings.

## System and trust boundaries

Data crosses three trust boundaries, drawn as dashed boxes. The app is the only place where rules and access are enforced, so most threats sit at B1 and B2.

```mermaid
%%{init: {"theme": "base", "themeVariables": {"fontFamily": "Segoe UI, Helvetica, Arial, sans-serif", "fontSize": "14px", "primaryColor": "#EEF2FF", "primaryBorderColor": "#4F46E5", "primaryTextColor": "#1E293B", "secondaryColor": "#F1F5F9", "tertiaryColor": "#F8FAFC", "lineColor": "#64748B", "textColor": "#64748B", "clusterBkg": "#F8FAFC", "clusterBorder": "#94A3B8", "edgeLabelBackground": "#FFFFFF", "noteBkgColor": "#FFF7E6", "noteBorderColor": "#F59E0B", "noteTextColor": "#1E293B", "actorBkg": "#EEF2FF", "actorBorder": "#4F46E5", "actorTextColor": "#1E293B", "actorLineColor": "#94A3B8", "signalColor": "#64748B", "signalTextColor": "#64748B", "sequenceNumberColor": "#FFFFFF"}}}%%
flowchart TB
  subgraph B1[B1 Internet: untrusted, can send anything]
    BR[Player or visitor<br>browser]
  end
  subgraph B2[B2 Local network: reaches the published port]
    PX[HTTPS proxy<br>planned, not in this repository]
    LAN[Local network<br>device]
  end
  subgraph B3[B3 Compose network: no database port published]
    SRV[server<br>sign-in, limits, streams]
    TBL[table and game<br>rules, per-player views]
    STO[store<br>all database access]
    DB[(PostgreSQL<br>PIN and session hashes,<br>current game, results)]
  end
  BR <-- "HTTPS: PIN, cookie, moves, views" --> PX
  PX <-- "HTTP and forwarded headers" --> SRV
  LAN <-- "plain HTTP on 8080" --> SRV
  SRV --> TBL --> STO
  SRV --> STO
  STO <-- "SQL with a password, no TLS" --> DB

  classDef client fill:#EEF2FF,stroke:#4F46E5,stroke-width:1.5px,color:#1E293B
  classDef external fill:#FFFFFF,stroke:#94A3B8,stroke-width:1.5px,stroke-dasharray:5 4,color:#334155
  classDef app fill:#E6F8FC,stroke:#00ADD8,stroke-width:1.5px,color:#0B4F5C
  classDef db fill:#EAF0F7,stroke:#336791,stroke-width:1.5px,color:#1E3A5F
  class BR,LAN client
  class PX external
  class SRV,TBL,STO app
  class DB db
  style B1 fill:#FEF2F2,stroke:#DC2626,stroke-width:1.5px,stroke-dasharray:6 4,color:#7F1D1D
  style B2 fill:#FFF7E6,stroke:#F59E0B,stroke-width:1.5px,stroke-dasharray:6 4,color:#78350F
  style B3 fill:#F8FAFC,stroke:#94A3B8,stroke-width:1.5px,stroke-dasharray:6 4,color:#334155
```

Visitors who are not signed in can read player names, the ranking and all finished games, and can open the live event stream. They do not receive cards.

## How the High threats work

```mermaid
%%{init: {"theme": "base", "themeVariables": {"fontFamily": "Segoe UI, Helvetica, Arial, sans-serif", "fontSize": "14px", "primaryColor": "#EEF2FF", "primaryBorderColor": "#4F46E5", "primaryTextColor": "#1E293B", "secondaryColor": "#F1F5F9", "tertiaryColor": "#F8FAFC", "lineColor": "#64748B", "textColor": "#64748B", "clusterBkg": "#F8FAFC", "clusterBorder": "#94A3B8", "edgeLabelBackground": "#FFFFFF", "noteBkgColor": "#FFF7E6", "noteBorderColor": "#F59E0B", "noteTextColor": "#1E293B", "actorBkg": "#EEF2FF", "actorBorder": "#4F46E5", "actorTextColor": "#1E293B", "actorLineColor": "#94A3B8", "signalColor": "#64748B", "signalTextColor": "#64748B", "sequenceNumberColor": "#FFFFFF"}}}%%
flowchart LR
  V[Visitor] --> S1[Read a name from<br>the public ranking]
  S1 --> S2[Send many sign-ins<br>at the same moment]
  S2 --> T1{{T1: PIN guessed,<br>play as that player}}
  V --> S3[Send 20 wrong PINs<br>through the proxy]
  S3 --> T2{{T2: nobody<br>can sign in}}
  V --> S4[Create two accounts,<br>start, then pause]
  S4 --> T3{{T3: table held<br>for 24 hours}}
  N[Someone on<br>the network] --> S5[Read plain HTTP<br>on port 8080]
  S5 --> T4{{T4: PIN and cookie<br>stolen}}

  classDef actor fill:#EEF2FF,stroke:#4F46E5,stroke-width:1.5px,color:#1E293B
  classDef step fill:#FFF7E6,stroke:#F59E0B,stroke-width:1.5px,color:#78350F
  classDef harm fill:#FEF2F2,stroke:#DC2626,stroke-width:1.5px,color:#7F1D1D
  class V,N actor
  class S1,S2,S3,S4,S5 step
  class T1,T2,T3,T4 harm
```

## Assets and attackers

| Asset | Why it matters |
|---|---|
| Hidden cards and the draw pile | Seeing them ruins the game |
| PINs and session cookies | They let someone play as another player; a PIN may be reused elsewhere |
| The single table | One game runs at a time, so blocking it stops everyone |
| Results and ranking | Kept for good, and cannot be rebuilt if lost |
| Database password | Gives full control of all stored data |

| Attacker | What they can do |
|---|---|
| Visitor | Call every public route, create accounts, open streams |
| Player in the game | Send any move, pause, leave, use several accounts |
| Someone on the same network | Read plain HTTP traffic and reach port 8080 directly |
| Someone with a stolen backup or volume | Guess PINs offline |
| Compromised package or base image | Run code inside the app |

## Threats, highest risk first

A rating combines how easy the attack is with how much it harms play or accounts. Each threat `Tn` is tracked as `SEC-0nn` in the [risk register](../risk-register.md).

**Fix by** follows the [vulnerability management policy](../soc2/policies/vulnerability-management.md): 30 days for High, 90 for Medium and 180 for Low, counted from 2026-12-28. Threats have no CVSS score, so the rating sets the deadline. For packages, the published score sets it.

| ID | Threat | STRIDE | Rating | Fix by | What the code does today |
|---|---|---|---|---|---|
| T1 | Guess a player's PIN by sending many sign-ins at once | Spoofing | **High** | 2027-01-27 | [The lock is checked before the PIN and counted after it](https://github.com/jigneshvasoya/uno-game/blob/b59d64f/code/internal/server/auth.go#L269-L292), so parallel requests all get through. **Tested:** 1,000 of 1,000 were checked, against a limit of 5. |
| T2 | Block sign-in for everyone with 20 wrong PINs | Denial of service | **High** | 2027-01-27 | [`compose.yaml`](https://github.com/jigneshvasoya/uno-game/blob/b59d64f/code/docker/compose.yaml) does not pass `TRUSTED_PROXIES`, so all players behind a proxy share its address. **Tested:** a right PIN was refused after 20 wrong ones from another client. |
| T3 | Hold the only table with two throwaway accounts | Denial of service | **High** | 2027-01-27 | Anyone can sign up, start and pause. [Only the starter can resume or end](https://github.com/jigneshvasoya/uno-game/blob/b59d64f/code/internal/table/table.go), and a pause lasts 24 hours. The owner has no command to clear the table. |
| T4 | Read PINs and cookies on the network | Information disclosure | **High** | 2027-01-27 | The stack serves plain HTTP and publishes its port on every network interface. The HTTPS proxy is planned but not provided. |
| T5 | Create accounts without limit | Denial of service | Medium | 2027-03-28 | Sign-up has no rate limit, and each one costs about 67 ms of processor time. **Tested:** 60 of 60 accounts created in 4 seconds. Names can be taken in bulk. |
| T6 | Exhaust memory or connections | Denial of service | Medium | 2027-03-28 | Visitors can open unlimited event streams, and a stalled request body never times out. The sign-in limiter never forgets a name: 1 million names kept 82 MB. **Tested.** |
| T7 | Keep using a stolen PIN or session | Spoofing | Medium | 2027-03-28 | Sessions last 90 days, and a new PIN hash does not end them. The [owner's PIN reset command is not built](https://github.com/jigneshvasoya/uno-game/blob/b59d64f/design/traceability.md) (REQ-004-AC6). An open stream keeps showing the player's view after sign-out. **Tested.** |
| T8 | Attack or cheat without leaving a trace | Repudiation | Medium | 2027-03-28 | There is no log of sign-ins, lockouts, new accounts or moves, so T1 would go unnoticed. |
| T9 | Lose the history | Denial of service | Medium | 2027-03-28 | Results sit on one Docker volume, and no backup is set up. |
| T10 | Play several seats, or farm the ranking | Tampering | Medium | 2027-03-28 | One person can join with several accounts, see all their hands, and record wins against themselves. |
| T11 | Lock a named player out for 15 minutes | Denial of service | Medium | accepted | Names are public and 5 wrong PINs lock one. [ADR-004](../../design/decisions/ADR-004-name-and-pin.md) accepts this. |
| T12 | Recover PINs from a stolen database copy | Information disclosure | Low | 2027-06-26 | PINs are bcrypt hashes, but there are only 1 million. Trying them all takes about 19 processor-hours per player. |
| T13 | Exploit an outdated package | Elevation of privilege | Low | fixed | The outdated Go modules were updated in [PR 23](https://github.com/jigneshvasoya/uno-game/pull/23). The Security workflow checks weekly for new flaws; see the [static analysis report](../static-analysis/report.md). |
| T14 | Do more damage after a break-in | Elevation of privilege | Low | 2027-06-26 | The app uses the database's superuser account. The containers have no memory, privilege or read-only limits. |
| T15 | Pose as another player with a look-alike name | Spoofing | Low | 2027-06-26 | Names accept letters from any alphabet, so a Cyrillic "А" passes for a Latin "A". |
| T16 | Script injection or framing | Tampering | Low | 2027-06-26 | No injection path was found. The server sends no security headers as a second line of defense. **Tested.** |

## Defenses that hold

- **Hidden cards:** each player's view is built on the server, and [tests check](https://github.com/jigneshvasoya/uno-game/blob/b59d64f/code/internal/table/table_test.go#L424) that it hides other hands.
- **Moves:** the server checks the turn, the card and the table version for each move. Shuffling uses `crypto/rand`.
- **Database access:** every query uses parameters, and the database port is not published.
- **Sessions:** tokens are 128-bit random values, stored only as hashes, in an `HttpOnly`, `SameSite=Lax` cookie. Requests from other sites are refused.
- **Input and image:** request bodies stop at 4 KB, names are shown only as text, and the container runs without a shell or root.

## Recommended fixes, in order

Fixes 1 to 4 should be done before the site is public, or by 2027-01-27 if that comes first. New rules go into a requirement or design and are approved before they are coded.

| Order | Fix | Covers | Approval needed first |
|---|---|---|---|
| 1 | Count each sign-in attempt before checking the PIN, and give it back if the PIN is right | T1 | None: DES-001 already sets the 5-try limit |
| 2 | Pass `TRUSTED_PROXIES` through Compose, and document the value for the chosen proxy | T2 | None |
| 3 | Require an invite code to create an account, and give the owner a command to clear the table | T3, T5, T10 | New requirement |
| 4 | Add an HTTPS proxy, and publish the app's port on `127.0.0.1` by default | T4 | DES-001 change |
| 5 | Build the owner's PIN reset, and end that player's sessions and streams when it runs or they sign out | T7 | DES-001 change for ending sessions |
| 6 | Limit sign-ups and open streams per address, add read and idle timeouts, and clear old limiter entries | T5, T6 | DES-001 change |
| 7 | Log sign-ins, lockouts, new accounts and game endings, without PINs or tokens | T8 | DES-001 change |
| 8 | Schedule `pg_dump`, store the copies encrypted, and test a restore | T9, T12 | None |
| 9 | Update the Go modules (done in PR 23) | T13 | None |
| 10 | Use a limited database account, container limits and security headers | T14, T16 | DES-001 change |
| 11 | Refuse names that mix alphabets | T15 | REQ-004 change |

## Accepted risks and open questions

The approved design already accepts two risks: a 6-digit PIN is light protection, and anyone can lock a named player out for 15 minutes (T11). Both are reasonable for game results once T1 is fixed.

- Who should be able to reach the game: only this computer, the home network, or the internet? The ratings assume the internet.
- Should new players need an invite code, or should sign-up stay open to anyone?

Review this model when the site gets a public address, when the sign-in method changes, or when more than one table is allowed.
