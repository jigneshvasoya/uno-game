# Backup policy

- **Status:** Approved by the project owner, [2026-12-28](../../../requirements/inbox/2026-12-28-medium-findings-approval.md)
- **Criterion:** SOC 2 A1.2 and A1.3

- **When:** once a day while the game runs, and once for each final release, before the owner's game is updated to it. The `backup` service of the [stack](../../../code/docker/README.md#backups) makes the daily copy, and the [release skill](../../../.claude/skills/release/SKILL.md) the other.
- **What:** the whole game database, in `var/backups/` on the owner's computer. The newest three are kept, daily and release copies together.
- **Check:** a backup counts only after `pg_restore` has read it.
- **If data is lost:** the daily copies stop while the database holds fewer finished games than the last one, so that they cannot push out the good ones.
- **Protection:** only the owner's account can read the files. They hold password hashes, so they must not be sent anywhere unencrypted.
- **Limits:** if the database is lost, up to a day of games is lost with it. If the computer is lost, so are the backups. The owner chose this.
- **Restore:** only when the owner asks for it.
