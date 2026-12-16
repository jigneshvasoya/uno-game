-- Card themes (DES-004, Data and states): a player's last pick, and the
-- theme each finished game was played with. Older games show Classic.
ALTER TABLE players ADD COLUMN theme TEXT;
ALTER TABLE games ADD COLUMN theme TEXT NOT NULL DEFAULT 'classic';
