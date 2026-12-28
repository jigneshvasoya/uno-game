-- The low findings (REQ-004-AC17; DES-005, The end of a temporary password).
-- A temporary password works for 3 days. Those that exist get them from now.
UPDATE players SET secret_ends_at = now() + interval '3 days' WHERE secret_kind = 'temporary';
