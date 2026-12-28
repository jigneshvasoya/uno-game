# Static analysis report

- **Scanned:** 2026-12-28, commit `b59d64f`, all 51 commits of its history
- **Kept by:** `static-analysis-agent`, with `scripts/security.sh secrets`, `code` and `deps`

## Result

No secrets and no new code flaws. Ten known flaws in outdated Go modules can be reached by the code; they are tracked as SEC-013 in the [risk register](../risk-register.md), so the scans pass until they fall due: 2027-01-12 for the two Critical ones and 2027-01-27 for the rest.

| Tool | Checks | Result |
|---|---|---|
| gitleaks 8.30.1 | Secrets in history and files | None |
| golangci-lint 2.16.0 with gosec | Go security and quality | Clean, with two reviewed exceptions |
| Semgrep 1.190.0 | Go, TypeScript, React, Docker, Compose and workflows | Clean, with one reviewed exception |
| govulncheck 1.11.0 | Go flaws the code can reach | 10, all in SEC-013 |
| Trivy 0.77.0 | Go modules | 25 High or Critical, all in SEC-013 |
| Trivy 0.77.0 | npm packages, with development ones | None |

## Outdated Go modules (SEC-013)

| Module | Has | Fixes all listed flaws | Reachable flaws | Why the risk is low today |
|---|---|---|---|---|
| `golang.org/x/net` | 0.42.0 | 0.64.0 | 5 | HTTP/2 code. The server speaks only HTTP/1.1. |
| `github.com/quic-go/quic-go` | 0.54.0 | 0.59.1 | 2 | HTTP/3 code, which the server never starts |
| `golang.org/x/text` | 0.27.0 | 0.41.0 | 2 | Reached through the database driver, not through player input |
| `github.com/jackc/pgx/v5` | 5.7.6 | 5.9.2 | 1 | [GO-2026-5004](https://pkg.go.dev/vuln/GO-2026-5004), SQL injection in a query mode the code does not use |
| `golang.org/x/crypto` | 0.40.0 | 0.55.0 | 0 | The flaws are in `ssh`, which is not in the program |
| `golang.org/x/mod` | 0.25.0 | 0.40.0 | 0 | Used only by build tools, and not in the program |

Trivy rates two `pgx` flaws Critical (CVE-2026-33815 and CVE-2026-33816, memory safety). govulncheck finds no path from our code to them. `pgx` is still the first module to update, because it handles every query.

**Fix:** `development-agent` updates the modules and runs the full tests; then the matching lines leave [`known-vulnerabilities.txt`](../known-vulnerabilities.txt).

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
