-- Accounts, passwords and the admin area (DES-005, Data; DES-006).

-- Players from before this change are accepted already and still have a PIN
-- (REQ-011-AC6, REQ-004-AC9). New rows must say otherwise.
ALTER TABLE players RENAME COLUMN pin_hash TO password_hash;
ALTER TABLE players ADD COLUMN secret_kind TEXT NOT NULL DEFAULT 'pin'
	CHECK (secret_kind IN ('pin', 'temporary', 'password'));
ALTER TABLE players ADD COLUMN state TEXT NOT NULL DEFAULT 'accepted'
	CHECK (state IN ('waiting', 'accepted', 'blocked'));
ALTER TABLE players ADD COLUMN is_admin BOOLEAN NOT NULL DEFAULT false;
ALTER TABLE players ALTER COLUMN secret_kind SET DEFAULT 'password';
ALTER TABLE players ALTER COLUMN state SET DEFAULT 'waiting';

-- Everyone signs in once more, to replace their PIN (REQ-004-AC9).
DELETE FROM sessions;
ALTER TABLE sessions ADD COLUMN admin_until TIMESTAMPTZ;

-- Only the flags an admin has changed (ADR-010).
CREATE TABLE feature_flags (
	id         TEXT PRIMARY KEY,
	is_on      BOOLEAN NOT NULL,
	changed_by TEXT NOT NULL,
	changed_at TIMESTAMPTZ NOT NULL
);

-- Names are kept as text, so an entry outlives a declined account.
CREATE TABLE admin_activity (
	id     BIGSERIAL PRIMARY KEY,
	at     TIMESTAMPTZ NOT NULL DEFAULT now(),
	actor  TEXT NOT NULL,
	action TEXT NOT NULL,
	target TEXT
);
