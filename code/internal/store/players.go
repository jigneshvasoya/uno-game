package store

import (
	"context"
	"errors"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
)

// Errors to match with errors.Is.
var (
	ErrNotFound  = errors.New("store: not found")
	ErrNameTaken = errors.New("store: name taken")
)

// Player is a stored player. PinHash is a bcrypt hash.
type Player struct {
	ID      int64
	Name    string
	PinHash string
}

// CreatePlayer adds a player. Names are unique ignoring case (REQ-004).
func (s *Store) CreatePlayer(ctx context.Context, name, pinHash string) (Player, error) {
	p := Player{Name: name, PinHash: pinHash}
	err := s.pool.QueryRow(ctx,
		`INSERT INTO players (name, pin_hash) VALUES ($1, $2) RETURNING id`, name, pinHash).Scan(&p.ID)
	var pg *pgconn.PgError
	if errors.As(err, &pg) && pg.Code == "23505" {
		return Player{}, ErrNameTaken
	}
	return p, err
}

// PlayerByName finds a player, ignoring case.
func (s *Store) PlayerByName(ctx context.Context, name string) (Player, error) {
	var p Player
	err := s.pool.QueryRow(ctx,
		`SELECT id, name, pin_hash FROM players WHERE lower(name) = lower($1)`, name).Scan(&p.ID, &p.Name, &p.PinHash)
	if errors.Is(err, pgx.ErrNoRows) {
		return Player{}, ErrNotFound
	}
	return p, err
}

// SetPinHash replaces a player's PIN hash, for the owner's reset.
func (s *Store) SetPinHash(ctx context.Context, name, pinHash string) error {
	tag, err := s.pool.Exec(ctx, `UPDATE players SET pin_hash = $2 WHERE lower(name) = lower($1)`, name, pinHash)
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		return ErrNotFound
	}
	return nil
}

// CreateSession stores the hash of a session token.
func (s *Store) CreateSession(ctx context.Context, tokenHash string, playerID int64, expires time.Time) error {
	_, err := s.pool.Exec(ctx,
		`INSERT INTO sessions (token_hash, player_id, expires_at) VALUES ($1, $2, $3)`, tokenHash, playerID, expires)
	return err
}

// SessionPlayer returns the player of an unexpired session.
func (s *Store) SessionPlayer(ctx context.Context, tokenHash string, now time.Time) (Player, error) {
	var p Player
	err := s.pool.QueryRow(ctx, `SELECT p.id, p.name, p.pin_hash FROM sessions s
		JOIN players p ON p.id = s.player_id
		WHERE s.token_hash = $1 AND s.expires_at > $2`, tokenHash, now).Scan(&p.ID, &p.Name, &p.PinHash)
	if errors.Is(err, pgx.ErrNoRows) {
		return Player{}, ErrNotFound
	}
	return p, err
}

// DeleteSession removes a session, and any expired ones.
func (s *Store) DeleteSession(ctx context.Context, tokenHash string, now time.Time) error {
	_, err := s.pool.Exec(ctx, `DELETE FROM sessions WHERE token_hash = $1 OR expires_at <= $2`, tokenHash, now)
	return err
}
