-- Marks the sample users the server adds and deletes itself (REQ-014;
-- DES-006, Sample users). Everyone who exists is a real player.
ALTER TABLE players ADD COLUMN is_sample BOOLEAN NOT NULL DEFAULT false;
