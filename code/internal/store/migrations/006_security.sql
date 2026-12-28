-- The medium findings of the threat model (REQ-004-AC12, REQ-012-AC17 to AC19;
-- DES-005, Data; DES-006, Security log).

-- PINs end now. The time is a little earlier, so that the clean-up at this
-- start deletes them also when the clocks of the two containers differ.
UPDATE players SET secret_ends_at = now() - interval '5 minutes' WHERE secret_kind = 'pin';

-- When the admin area closes for a session even if it is being used. An area
-- that is open now has no such time, so it closes.
ALTER TABLE sessions ADD COLUMN admin_ends_at TIMESTAMPTZ;
UPDATE sessions SET admin_until = NULL;

-- Who came in, and who failed to. The player is not a reference, so that an
-- entry outlives a declined account.
CREATE TABLE security_log (
	id        BIGSERIAL PRIMARY KEY,
	at        TIMESTAMPTZ NOT NULL DEFAULT now(),
	event     TEXT NOT NULL,
	player_id BIGINT,
	name      TEXT NOT NULL,
	address   TEXT
);
CREATE INDEX security_log_at ON security_log (at);
