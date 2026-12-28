# Access policy

- **Status:** Approved by the project owner, [2026-12-28](../../../requirements/inbox/2026-12-28-medium-findings-approval.md)
- **Criterion:** SOC 2 CC6.1 to CC6.3

| Access | Who | Given and taken away |
|---|---|---|
| Play | Players an admin has accepted | On the Users page. Block a player who should not come back. |
| Admin area | The owner, and admins the owner names | On the server computer only |
| Server computer, Docker, database and `.env` | The owner | Not shared |
| GitHub repository | The owner | GitHub, with two-factor sign-in turned on |

- Everyone has their own account. Nobody shares a password.
- When someone no longer helps to run the site, the owner removes the admin role the same day.
- Before each final release, the owner looks at the list of admins (`uno-server admin list`) and removes the ones no longer needed.
