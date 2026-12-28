# Data retention policy

- **Status:** Approved by the project owner, [2026-12-28](../../../requirements/inbox/2026-12-28-medium-findings-approval.md)
- **Criterion:** SOC 2 C1.1 and C1.2

| Data | Kept |
|---|---|
| Names, password hashes and game results | As long as the site runs, or until the player asks for deletion |
| Sign-ups an admin declined | Deleted at once |
| Sessions | 90 days |
| Security log, with network addresses | 90 days |
| Admin activity | As long as the site runs |
| Backups | The newest three |

A player asks the owner for deletion. The owner then replaces their name with one that says nothing about them and blocks the account, on the server computer. Finished games keep their results for the other players. Copies in backups go when those are replaced.
