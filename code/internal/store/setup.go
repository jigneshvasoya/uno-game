package store

import (
	"context"
	"errors"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
)

// CreateAdmin adds an accepted admin with a password (REQ-012-AC13). It fails
// with ErrNameTaken when a player has the name.
func (s *Store) CreateAdmin(ctx context.Context, name, hash string) error {
	return s.inTx(ctx, func(tx pgx.Tx) error {
		_, err := tx.Exec(ctx, `INSERT INTO players (name, password_hash, secret_kind, state, is_admin)
			VALUES ($1, $2, 'password', 'accepted', true)`, name, hash)
		var pg *pgconn.PgError
		if errors.As(err, &pg) && pg.Code == "23505" {
			return ErrNameTaken
		}
		if err != nil {
			return err
		}
		return record(ctx, tx, ServerComputer, ActionSetAdmin, name)
	})
}

// SampleUser is an account to try the admin area with (REQ-014).
type SampleUser struct {
	Name  string
	Hash  string // of a password nobody knows
	State string
}

// SampleUsers counts the sample users.
func (s *Store) SampleUsers(ctx context.Context) (n int, err error) {
	err = s.pool.QueryRow(ctx, `SELECT count(*) FROM players WHERE is_sample`).Scan(&n)
	return n, err
}

// AddSampleUsers adds sample users and returns how many. It skips a name
// that is taken (REQ-014-AC1).
func (s *Store) AddSampleUsers(ctx context.Context, users []SampleUser) (int64, error) {
	var added int64
	err := s.inTx(ctx, func(tx pgx.Tx) error {
		for _, u := range users {
			tag, err := tx.Exec(ctx, `INSERT INTO players (name, password_hash, secret_kind, state, is_sample)
				VALUES ($1, $2, 'password', $3, true) ON CONFLICT DO NOTHING`, u.Name, u.Hash, u.State)
			if err != nil {
				return err
			}
			added += tag.RowsAffected()
		}
		return nil
	})
	return added, err
}

// DeleteSampleUsers deletes the sample users and returns how many. An account
// for which someone chose a password is no longer one of them, so none has
// played (REQ-014-AC5).
func (s *Store) DeleteSampleUsers(ctx context.Context) (int64, error) {
	tag, err := s.pool.Exec(ctx, `DELETE FROM players WHERE is_sample`)
	return tag.RowsAffected(), err
}
