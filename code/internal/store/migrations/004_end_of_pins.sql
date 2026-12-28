-- PINs that nobody replaced with a password end 30 days after this runs
-- (REQ-004-AC12; DES-005, The end of PINs).
ALTER TABLE players ADD COLUMN secret_ends_at TIMESTAMPTZ;
UPDATE players SET secret_ends_at = now() + interval '30 days' WHERE secret_kind = 'pin';

ALTER TABLE players DROP CONSTRAINT players_secret_kind_check;
ALTER TABLE players ADD CONSTRAINT players_secret_kind_check
	CHECK (secret_kind IN ('pin', 'temporary', 'password', 'none'));
