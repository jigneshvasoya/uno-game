# Static analysis report

- **Scanned:** 2026-12-28, the code of PR 23 and the full git history
- **Kept by:** `static-analysis-agent`, with `scripts/security.sh secrets`, `code` and `deps`

## Result

No secrets, no code flaws, and no known High or Critical flaws with a fix in the packages. Nothing in the code or packages is on the tracked list.

| Tool | Checks | Result |
|---|---|---|
| gitleaks 8.30.1 | Secrets in history and files | None |
| golangci-lint 2.16.0 with gosec | Go security and quality | Clean, with two reviewed exceptions |
| Semgrep 1.190.0 | Go, TypeScript, React, Docker, Compose and workflows | Clean, with one reviewed exception |
| govulncheck 1.11.0 | Go flaws the code can reach | None |
| Trivy 0.77.0 | Go modules | No High or Critical with a fix |
| Trivy 0.77.0 | npm packages, with development ones | None |

## Go modules updated (SEC-013)

[PR 23](https://github.com/jigneshvasoya/uno-game/pull/23) moved these modules to versions without known High or Critical flaws. Ten of the flaws were in code the server could reach.

| Module | From | To | Reachable flaws fixed |
|---|---|---|---|
| `golang.org/x/net` | 0.42.0 | 0.64.0 | 5 |
| `github.com/quic-go/quic-go` | 0.54.0 | 0.59.1 | 2 |
| `golang.org/x/text` | 0.27.0 | 0.44.0 | 2 |
| `github.com/jackc/pgx/v5` | 5.7.6 | 5.9.2 | 1, plus two Critical ones with no path from our code |
| `golang.org/x/crypto` | 0.40.0 | 0.60.0 | 0 |

`golang.org/x/mod` is no longer needed. The new versions need Go 1.26 or later; the image builds with 1.27.

## Reviewed exceptions

| Rule | Place | Reason |
|---|---|---|
| gosec G704, noctx | `cmd/server/main.go`, health check | It only calls `localhost`, with a 3-second timeout |
| gosec G124, Semgrep `cookie-missing-secure` | `internal/server/auth.go`, session cookie | `Secure` is set whenever the request came over HTTPS, so that local play over HTTP works. Plain HTTP itself is SEC-004. |
| gosec, noctx, bodyclose | Go tests | Tests use fixed shuffles, local URLs and fixture files on purpose |

The Go settings are in [`golangci.yaml`](golangci.yaml).

## Limits

- These tools do not find logic flaws such as SEC-001 to SEC-003. The [threat model](../threat-model/TM-001-uno-game.md) covers those.
- Semgrep downloads its current community rules at each run, so a new rule can report old code.
