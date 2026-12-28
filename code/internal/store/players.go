package store

import (
	"context"
	"errors"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"

	"github.com/jigneshvasoya/uno-game/code/internal/theme"
)

// Errors to match with errors.Is.
var (
	ErrNotFound  = errors.New("store: not found")
	ErrNameTaken = errors.New("store: name taken")
	// ErrChanged means that the row is no longer in the state the change
	// was made for.
	ErrChanged = errors.New("store: already changed")
	// ErrIsAdmin means that the change is not allowed on an admin.
	ErrIsAdmin = errors.New("store: player is an admin")
)

// States of an account (DES-005, Account states).
const (
	StateWaiting  = "waiting"
	StateAccepted = "accepted"
	StateBlocked  = "blocked"
)

// Kinds of secret a player signs in with (DES-005, Account states).
const (
	SecretPin       = "pin"       // from before passwords
	SecretTemporary = "temporary" // made by an admin's reset
	SecretPassword  = "password"
	SecretNone      = "none" // a PIN that ended
)

// Player is a stored account.
type Player struct {
	ID           int64
	Name         string
	PasswordHash string
	SecretKind   string
	// SecretEndsAt is when a PIN or a temporary password stops working, or nil
	// (REQ-004-AC12, AC17).
	SecretEndsAt *time.Time
	State        string
	Admin        bool
	CreatedAt    time.Time
}

// MustChoosePassword reports whether the player signed in with a PIN or a
// temporary password (REQ-004-AC6, AC10).
func (p Player) MustChoosePassword() bool { return p.SecretKind != SecretPassword }

// PinEnded reports whether the player had a PIN that no longer works. It is
// true from the moment the PIN ends, also before EndPins has deleted it.
func (p Player) PinEnded(now time.Time) bool {
	return p.SecretKind == SecretNone || p.SecretKind == SecretPin && p.SecretEndsAt != nil && !now.Before(*p.SecretEndsAt)
}

// TemporaryEnded reports whether the player has a temporary password that no
// longer works (REQ-004-AC17). One without an end came from an older server
// that was still running during an update, and does not work.
func (p Player) TemporaryEnded(now time.Time) bool {
	return p.SecretKind == SecretTemporary && (p.SecretEndsAt == nil || !now.Before(*p.SecretEndsAt))
}

// TemporaryDays is how long a temporary password works. Migration 007 gave
// the same time to those that existed.
const TemporaryDays = 3

const playerColumns = `p.id, p.name, p.password_hash, p.secret_kind, p.secret_ends_at, p.state, p.is_admin, p.created_at`

func (p *Player) fields() []any {
	return []any{&p.ID, &p.Name, &p.PasswordHash, &p.SecretKind, &p.SecretEndsAt, &p.State, &p.Admin, &p.CreatedAt}
}

// CreatePlayer adds a player who waits for an admin (REQ-011-AC1). Names are
// unique ignoring case (REQ-004).
func (s *Store) CreatePlayer(ctx context.Context, name, passwordHash string) (Player, error) {
	var p Player
	err := s.pool.QueryRow(ctx, `INSERT INTO players AS p (name, password_hash, secret_kind, state)
		VALUES ($1, $2, 'password', 'waiting') RETURNING `+playerColumns, name, passwordHash).Scan(p.fields()...)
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
		`SELECT `+playerColumns+` FROM players p WHERE lower(p.name) = lower($1)`, name).Scan(p.fields()...)
	if errors.Is(err, pgx.ErrNoRows) {
		return Player{}, ErrNotFound
	}
	return p, err
}

// Names lists the names of all players, for finding ones that look alike.
func (s *Store) Names(ctx context.Context) ([]string, error) {
	rows, err := s.pool.Query(ctx, `SELECT name FROM players`)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, pgx.RowTo[string])
}

// NewToken replaces the token of a session, by their hashes.
type NewToken struct {
	Old, New string
	Expires  time.Time
}

// SetPassword replaces a player's secret with a password they chose, ends
// their sessions except the one of token, and gives that one its new token
// (REQ-004-AC8, AC10). It fails with ErrChanged when the secret is no longer
// oldHash, such as after an admin's reset at the same moment.
func (s *Store) SetPassword(ctx context.Context, id int64, oldHash, newHash string, token NewToken) error {
	return s.inTx(ctx, func(tx pgx.Tx) error {
		tag, err := tx.Exec(ctx, `UPDATE players SET password_hash = $3, secret_kind = 'password', secret_ends_at = NULL,
			is_sample = false WHERE id = $1 AND password_hash = $2`, id, oldHash, newHash)
		if err != nil {
			return err
		}
		if tag.RowsAffected() == 0 {
			return ErrChanged
		}
		if _, err = tx.Exec(ctx, `DELETE FROM sessions WHERE player_id = $1 AND token_hash <> $2`, id, token.Old); err != nil {
			return err
		}
		_, err = tx.Exec(ctx, `UPDATE sessions SET token_hash = $2, expires_at = $3 WHERE token_hash = $1`,
			token.Old, token.New, token.Expires)
		return err
	})
}

// EndPins deletes the PINs that ended by now, with the sessions they opened,
// and returns how many (REQ-004-AC12). The accounts stay.
func (s *Store) EndPins(ctx context.Context, now time.Time) (int64, error) {
	var ended int64
	err := s.inTx(ctx, func(tx pgx.Tx) error {
		tag, err := tx.Exec(ctx, `UPDATE players SET password_hash = '', secret_kind = 'none', secret_ends_at = NULL
			WHERE secret_kind = 'pin' AND secret_ends_at <= $1`, now)
		if err != nil {
			return err
		}
		ended = tag.RowsAffected()
		_, err = tx.Exec(ctx, `DELETE FROM sessions USING players p WHERE p.id = player_id AND p.secret_kind = 'none'`)
		return err
	})
	return ended, err
}

// RehashPassword stores the same password under newer settings (ADR-009).
func (s *Store) RehashPassword(ctx context.Context, id int64, oldHash, newHash string) error {
	_, err := s.pool.Exec(ctx, `UPDATE players SET password_hash = $3 WHERE id = $1 AND password_hash = $2`,
		id, oldHash, newHash)
	return err
}

// inTx runs f in a transaction, and undoes it when f fails.
func (s *Store) inTx(ctx context.Context, f func(tx pgx.Tx) error) error {
	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx) //nolint:errcheck
	if err := f(tx); err != nil {
		return err
	}
	return tx.Commit(ctx)
}

// CreateSession stores the hash of a session token for p, whose password was
// checked. It fails with ErrChanged when p was blocked or declined, or got
// another password, since p was read. The lock makes it wait for such a
// change, which ends only the sessions that exist by then.
func (s *Store) CreateSession(ctx context.Context, tokenHash string, p Player, expires time.Time) error {
	return s.inTx(ctx, func(tx pgx.Tx) error {
		var hash, state string
		err := tx.QueryRow(ctx, `SELECT password_hash, state FROM players WHERE id = $1 FOR SHARE`, p.ID).Scan(&hash, &state)
		if errors.Is(err, pgx.ErrNoRows) {
			return ErrChanged
		}
		if err != nil {
			return err
		}
		if hash != p.PasswordHash || state == StateBlocked {
			return ErrChanged
		}
		_, err = tx.Exec(ctx,
			`INSERT INTO sessions (token_hash, player_id, expires_at) VALUES ($1, $2, $3)`, tokenHash, p.ID, expires)
		return err
	})
}

// Session is a signed-in browser.
type Session struct {
	Player Player
	// AdminUntil is when the admin area closes for this session, or zero
	// (REQ-012-AC5).
	AdminUntil time.Time
	// AdminEnds is when it closes even while it is used, or zero
	// (REQ-012-AC17).
	AdminEnds time.Time
}

// SessionByToken returns an unexpired session and its player.
func (s *Store) SessionByToken(ctx context.Context, tokenHash string, now time.Time) (Session, error) {
	var out Session
	var until, ends *time.Time
	err := s.pool.QueryRow(ctx, `SELECT `+playerColumns+`, s.admin_until, s.admin_ends_at FROM sessions s
		JOIN players p ON p.id = s.player_id
		WHERE s.token_hash = $1 AND s.expires_at > $2`, tokenHash, now).Scan(append(out.Player.fields(), &until, &ends)...)
	if errors.Is(err, pgx.ErrNoRows) {
		return Session{}, ErrNotFound
	}
	if until != nil {
		out.AdminUntil = *until
	}
	if ends != nil {
		out.AdminEnds = *ends
	}
	return out, err
}

// OpenAdmin opens the admin area for a session until a time, which KeepAdmin
// moves on, but never past ends.
func (s *Store) OpenAdmin(ctx context.Context, tokenHash string, until, ends time.Time) error {
	_, err := s.pool.Exec(ctx, `UPDATE sessions SET admin_until = $2, admin_ends_at = $3 WHERE token_hash = $1`,
		tokenHash, until, ends)
	return err
}

// KeepAdmin keeps an open admin area open until a time. It never opens one
// that was closed at the same moment.
func (s *Store) KeepAdmin(ctx context.Context, tokenHash string, until time.Time) error {
	_, err := s.pool.Exec(ctx, `UPDATE sessions SET admin_until = LEAST($2, admin_ends_at)
		WHERE token_hash = $1 AND admin_until IS NOT NULL AND admin_ends_at IS NOT NULL`, tokenHash, until)
	return err
}

// CloseAdmin closes the admin area for a session.
func (s *Store) CloseAdmin(ctx context.Context, tokenHash string) error {
	_, err := s.pool.Exec(ctx, `UPDATE sessions SET admin_until = NULL, admin_ends_at = NULL WHERE token_hash = $1`, tokenHash)
	return err
}

// DeleteSession removes a session, and any expired ones.
func (s *Store) DeleteSession(ctx context.Context, tokenHash string, now time.Time) error {
	_, err := s.pool.Exec(ctx, `DELETE FROM sessions WHERE token_hash = $1 OR expires_at <= $2`, tokenHash, now)
	return err
}

// PlayerTheme returns the card theme a player last picked, or theme.Default
// when they never picked one or it is no longer offered (REQ-010-AC4, AC5,
// AC12).
func (s *Store) PlayerTheme(ctx context.Context, id int64) (string, error) {
	var t *string
	err := s.pool.QueryRow(ctx, `SELECT theme FROM players WHERE id = $1`, id).Scan(&t)
	if errors.Is(err, pgx.ErrNoRows) {
		return theme.Default, nil
	}
	if err != nil || t == nil {
		return theme.Default, err
	}
	return theme.OrDefault(*t), nil
}

// SetPlayerTheme remembers a player's pick (REQ-010-AC5).
func (s *Store) SetPlayerTheme(ctx context.Context, id int64, t string) error {
	_, err := s.pool.Exec(ctx, `UPDATE players SET theme = $2 WHERE id = $1`, id, t)
	return err
}
