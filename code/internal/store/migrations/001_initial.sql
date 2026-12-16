-- The tables from DES-001, Data.
CREATE TABLE players (
	id         BIGSERIAL PRIMARY KEY,
	name       TEXT NOT NULL,
	pin_hash   TEXT NOT NULL,
	created_at TIMESTAMPTZ NOT NULL DEFAULT now()
);
CREATE UNIQUE INDEX players_name_lower ON players (lower(name));

CREATE TABLE sessions (
	token_hash TEXT PRIMARY KEY,
	player_id  BIGINT NOT NULL REFERENCES players(id) ON DELETE CASCADE,
	expires_at TIMESTAMPTZ NOT NULL
);
CREATE INDEX sessions_player ON sessions (player_id);

CREATE TABLE games (
	id         BIGSERIAL PRIMARY KEY,
	started_at TIMESTAMPTZ NOT NULL,
	ended_at   TIMESTAMPTZ NOT NULL,
	played_ms  BIGINT NOT NULL
);

CREATE TABLE results (
	game_id    BIGINT NOT NULL REFERENCES games(id),
	player_id  BIGINT NOT NULL REFERENCES players(id),
	won        BOOLEAN NOT NULL,
	score      INTEGER NOT NULL,
	cards_left INTEGER NOT NULL,
	uno_ms     BIGINT,
	finish_ms  BIGINT,
	PRIMARY KEY (game_id, player_id)
);
CREATE INDEX results_player ON results (player_id);

CREATE TABLE current_game (
	id      INTEGER PRIMARY KEY CHECK (id = 1),
	version BIGINT NOT NULL,
	state   JSONB NOT NULL
);
