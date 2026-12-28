# Incident response policy

- **Status:** Approved by the project owner, [2026-12-28](../../../requirements/inbox/2026-12-28-medium-findings-approval.md)
- **Criterion:** SOC 2 CC7.3 to CC7.5

An incident is anything that lets someone in who should not be, changes or loses data, or stops the game: a stolen password, a leaked secret, a player acting as someone else, or a lost database.

The project owner decides and acts. Claude can help, but only on what the owner asks for.

| Step | What to do |
|---|---|
| 1. Stop it | Turn off **New sign-ups**, block the player or end the game in the admin area. If the site itself is not safe, stop it with `scripts/stack.sh down`, which keeps the data. |
| 2. Keep the evidence | Before a rebuild, save the server's log (`docker compose logs app`) and look at the Activity and Security pages. A rebuild deletes the server's log, but not those two. |
| 3. Replace secrets | A new admin password in `code/docker/.env`, then `scripts/stack.sh up`. Reset the password of each player concerned. Replace a leaked secret at its source first. |
| 4. Repair | Fix the cause through a pull request. Restore a backup only if data was lost or changed. |
| 5. Tell people | Tell each player whose account was used by someone else, in person, within 72 hours of finding out. |
| 6. Learn | Add the cause to the [risk register](../../risk-register.md), with what would have stopped it. |
