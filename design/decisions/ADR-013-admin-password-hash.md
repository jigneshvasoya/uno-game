# ADR-013: Keep only a hash of the admin password in `.env`

- **Status:** Accepted by the project owner, [2026-12-28](../../requirements/inbox/2026-12-28-medium-findings-approval.md)
- **Date:** 2026-12-28
- **Requirements:** REQ-012-AC20. Changes one part of [ADR-012](ADR-012-admin-from-env.md)

## Context

The admin password is plain text in `code/docker/.env` and in the settings of the app container (SEC-029). The file's permissions stop other accounts on the computer, but every copy or backup of the folder holds a password that opens the admin area.

ADR-012 turned down a hash in the file because the owner would need a tool to make it. The start script can be that tool.

## Options considered

| Option | For | Against |
|---|---|---|
| The start script replaces the password with its hash | The owner still just types a password. Copies of the file and the container's settings no longer hold it. | The script changes a file the owner wrote. The admin signs in once more after the change. |
| A Docker Compose secret | Takes the password out of the container's settings | Still a plain text file in the same folder. The app runs as another user and could read it only if everyone can. |
| Leave it, and keep the folder out of backups | No change | Relies on every copy being avoided, for good |

## Decision

`scripts/stack.sh` replaces `ADMIN_PASSWORD` in `.env` with `ADMIN_PASSWORD_HASH`, an Argon2id hash with the settings of [ADR-009](ADR-009-name-and-password.md). The server accepts either. The file still counts at every start, as ADR-012 says.

## Consequences

- Nobody can read the password back from the file. A forgotten one is replaced by writing a new one there.
- Copies made before this change still hold the old password. Set a new one if such a copy may have left the computer.
- Starting with `docker compose up` instead of the script works, but leaves a new password in plain text until the script runs.
- If the hash settings are raised later, the password has to be set again in `.env`. The server says so at start.
