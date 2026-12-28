# ADR-012: Create the admin from the settings file

- **Status:** Accepted by the project owner, [2026-12-28](../../requirements/inbox/2026-12-28-admin-from-env-approval.md). [ADR-013](ADR-013-admin-password-hash.md) changes how the file keeps the password
- **Date:** 2026-12-28
- **Requirements:** REQ-012-AC13 to AC16

## Context

Until now, someone signs up on the site and is then made an admin with a command. The owner asked for the admin to be created automatically, with a password from the `.env` file that Docker Compose reads.

## Options considered

| Option | For | Against |
|---|---|---|
| The password in `.env` counts at every start | One place to look. A forgotten password is fixed by editing the file. | A password changed any other way is undone at the next start |
| `.env` is used only to create the admin | A later change stays | Editing the file then does nothing, which is confusing |
| Store a password hash in `.env` | The file does not show the password | Needs a tool to make the hash, and the owner asked for a password |

## Decision

The password in `.env` counts at every start. The `admin` command stays, for more admins and for installations without Compose.

## Consequences

- The admin password is readable in `.env` and in the container's settings by whoever controls the server computer. That person can already read the database password and make themselves an admin.
- Git ignores `.env`, but a copy or backup of that folder now holds the admin password too.
- An admin removed with `admin remove` is an admin again at the next start, while their name and password are still in `.env`.
