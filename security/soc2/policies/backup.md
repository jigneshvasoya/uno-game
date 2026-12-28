# Backup policy

- **Status:** Draft, for the project owner to approve
- **Criterion:** SOC 2 A1.2 and A1.3

- **When:** once for each final release, before the owner's game is updated to it. The [release skill](../../../.claude/skills/release/SKILL.md) has the steps.
- **What:** the whole game database, in `var/backups/` on the owner's computer. The newest three are kept.
- **Check:** a backup counts only after `pg_restore` has read it.
- **Protection:** only the owner's account can read the files. They hold password hashes, so they must not be sent anywhere unencrypted.
- **Limits:** games played since the last release are lost if the database is. If the computer is lost, so are the backups.
- **Restore:** only when the owner asks for it.
