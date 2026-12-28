package store

import (
	"context"
	"errors"
	"strconv"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"

	"github.com/jigneshvasoya/uno-game/code/internal/feature"
)

// ServerComputer is the actor of changes made with the admin command or
// from the settings file.
const ServerComputer = "Server computer"

// What admins did, as the action field of the activity (REQ-012-AC12).
const (
	ActionAccept        = "accept"
	ActionDecline       = "decline"
	ActionBlock         = "block"
	ActionUnblock       = "unblock"
	ActionResetPassword = "reset-password"
	ActionEndGame       = "end-game"
	ActionFeatureOn     = "feature-on"
	ActionFeatureOff    = "feature-off"
	ActionSetAdmin      = "set-admin"
	ActionRemoveAdmin   = "remove-admin"
)

// record adds an activity entry in the transaction of the change itself, so
// neither is kept without the other (DES-006, Components).
func record(ctx context.Context, tx pgx.Tx, actor, action, target string) error {
	_, err := tx.Exec(ctx, `INSERT INTO admin_activity (actor, action, target) VALUES ($1, $2, $3)`, actor, action, target)
	return err
}

// User is an account as the admin area lists it (REQ-012-AC6).
type User struct {
	ID        int64     `json:"id"`
	Name      string    `json:"name"`
	State     string    `json:"state"`
	Admin     bool      `json:"admin"`
	Sample    bool      `json:"sample"` // added by the server (REQ-014-AC6)
	CreatedAt time.Time `json:"createdAt"`
}

// ErrCursor means that a page cursor did not come from Users.
var ErrCursor = errors.New("store: bad cursor")

// Users lists the accounts whose name contains search: waiting ones first,
// oldest first, then the others by name. next continues after this page, or
// is empty. It holds the last row's place rather than its ID, so that
// accepting that user in between does not skip others.
func (s *Store) Users(ctx context.Context, search, after string, limit int) (users []User, next string, err error) {
	afterID, afterName, waiting := int64(0), "", true
	switch {
	case strings.HasPrefix(after, "w"):
		if afterID, err = strconv.ParseInt(after[1:], 10, 64); err != nil {
			return nil, "", ErrCursor
		}
	case strings.HasPrefix(after, "n"):
		waiting, afterName = false, after[1:]
	case after != "":
		return nil, "", ErrCursor
	}
	rows, err := s.pool.Query(ctx, `SELECT id, name, state, is_admin, is_sample, created_at FROM players
		WHERE position(lower($1) in lower(name)) > 0
		  AND CASE WHEN $2 THEN state <> 'waiting' OR id > $3
		           ELSE state <> 'waiting' AND lower(name) > lower($4) END
		ORDER BY state <> 'waiting', CASE WHEN state = 'waiting' THEN id END, lower(name)
		LIMIT $5`, search, waiting, afterID, afterName, limit+1)
	if err != nil {
		return nil, "", err
	}
	defer rows.Close()
	users = []User{}
	for rows.Next() {
		var u User
		if err := rows.Scan(&u.ID, &u.Name, &u.State, &u.Admin, &u.Sample, &u.CreatedAt); err != nil {
			return nil, "", err
		}
		users = append(users, u)
	}
	if err := rows.Err(); err != nil {
		return nil, "", err
	}
	if len(users) > limit {
		users = users[:limit]
		if last := users[limit-1]; last.State == StateWaiting {
			next = "w" + strconv.FormatInt(last.ID, 10)
		} else {
			next = "n" + last.Name
		}
	}
	return users, next, nil
}

// WaitingCount returns how many sign-ups wait for an admin.
func (s *Store) WaitingCount(ctx context.Context) (int, error) {
	var n int
	err := s.pool.QueryRow(ctx, `SELECT COUNT(*) FROM players WHERE state = 'waiting'`).Scan(&n)
	return n, err
}

// changeUser locks a user, checks them and runs change with an activity
// entry, all in one transaction.
func (s *Store) changeUser(ctx context.Context, id int64, actor, action string,
	check func(p Player) error, change func(tx pgx.Tx) error) error {
	return s.inTx(ctx, func(tx pgx.Tx) error {
		var p Player
		err := tx.QueryRow(ctx, `SELECT `+playerColumns+` FROM players p WHERE p.id = $1 FOR UPDATE`, id).Scan(p.fields()...)
		if errors.Is(err, pgx.ErrNoRows) {
			return ErrChanged // declined since the page was opened
		}
		if err != nil {
			return err
		}
		if err := check(p); err != nil {
			return err
		}
		if err := change(tx); err != nil {
			return err
		}
		return record(ctx, tx, actor, action, p.Name)
	})
}

func inState(state string) func(Player) error {
	return func(p Player) error {
		if p.State != state {
			return ErrChanged
		}
		return nil
	}
}

func notAdmin(next func(Player) error) func(Player) error {
	return func(p Player) error {
		if p.Admin {
			return ErrIsAdmin
		}
		return next(p)
	}
}

func execAll(ctx context.Context, id int64, queries ...string) func(tx pgx.Tx) error {
	return func(tx pgx.Tx) error {
		for _, q := range queries {
			if _, err := tx.Exec(ctx, q, id); err != nil {
				return err
			}
		}
		return nil
	}
}

const endSessions = `DELETE FROM sessions WHERE player_id = $1`

// Accept lets a waiting player play (REQ-011-AC4).
func (s *Store) Accept(ctx context.Context, id int64, actor string) error {
	return s.changeUser(ctx, id, actor, ActionAccept, inState(StateWaiting),
		execAll(ctx, id, `UPDATE players SET state = 'accepted' WHERE id = $1`))
}

// Decline deletes a waiting sign-up with its sessions, and frees the name
// (REQ-011-AC5).
func (s *Store) Decline(ctx context.Context, id int64, actor string) error {
	return s.changeUser(ctx, id, actor, ActionDecline, inState(StateWaiting),
		execAll(ctx, id, `DELETE FROM players WHERE id = $1`))
}

// Block keeps an accepted player out and ends their sessions
// (REQ-012-AC7, AC10).
func (s *Store) Block(ctx context.Context, id int64, actor string) error {
	return s.changeUser(ctx, id, actor, ActionBlock, notAdmin(inState(StateAccepted)),
		execAll(ctx, id, `UPDATE players SET state = 'blocked' WHERE id = $1`, endSessions))
}

// Unblock lets a blocked player in again.
func (s *Store) Unblock(ctx context.Context, id int64, actor string) error {
	return s.changeUser(ctx, id, actor, ActionUnblock, inState(StateBlocked),
		execAll(ctx, id, `UPDATE players SET state = 'accepted' WHERE id = $1`))
}

// ResetPassword gives a player a temporary password, which works for
// TemporaryDays, and ends their sessions (REQ-012-AC9, REQ-004-AC17).
func (s *Store) ResetPassword(ctx context.Context, id int64, hash, actor string) error {
	return s.changeUser(ctx, id, actor, ActionResetPassword, notAdmin(func(Player) error { return nil }),
		func(tx pgx.Tx) error {
			if _, err := tx.Exec(ctx, `UPDATE players SET password_hash = $2, secret_kind = 'temporary',
				secret_ends_at = now() + make_interval(days => $3) WHERE id = $1`, id, hash, TemporaryDays); err != nil {
				return err
			}
			_, err := tx.Exec(ctx, endSessions, id)
			return err
		})
}

// SetAdmin makes a player an admin with a new password, accepts or unblocks
// them, and ends their sessions (REQ-012-AC1, AC14). Only the admin command and
// the setup at start call it.
func (s *Store) SetAdmin(ctx context.Context, name, hash string) error {
	p, err := s.PlayerByName(ctx, name)
	if err != nil {
		return err
	}
	return s.changeUser(ctx, p.ID, ServerComputer, ActionSetAdmin, func(Player) error { return nil },
		func(tx pgx.Tx) error {
			if _, err := tx.Exec(ctx, `UPDATE players SET is_admin = true, state = 'accepted',
				password_hash = $2, secret_kind = 'password', secret_ends_at = NULL, is_sample = false WHERE id = $1`, p.ID, hash); err != nil {
				return err
			}
			_, err := tx.Exec(ctx, endSessions, p.ID)
			return err
		})
}

// RemoveAdmin makes an admin an ordinary player and ends their sessions. It
// fails with ErrChanged when the player is not an admin.
func (s *Store) RemoveAdmin(ctx context.Context, name string) error {
	p, err := s.PlayerByName(ctx, name)
	if err != nil {
		return err
	}
	return s.changeUser(ctx, p.ID, ServerComputer, ActionRemoveAdmin, func(p Player) error {
		if !p.Admin {
			return ErrChanged
		}
		return nil
	}, execAll(ctx, p.ID, `UPDATE players SET is_admin = false WHERE id = $1`, endSessions))
}

// Admins lists the names of the admins.
func (s *Store) Admins(ctx context.Context) ([]string, error) {
	rows, err := s.pool.Query(ctx, `SELECT name FROM players WHERE is_admin ORDER BY lower(name)`)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, pgx.RowTo[string])
}

// EndGameByAdmin clears the game in progress and records who ended it
// (REQ-012-AC11, AC12).
func (s *Store) EndGameByAdmin(ctx context.Context, admin, starter string) error {
	return s.inTx(ctx, func(tx pgx.Tx) error {
		if _, err := tx.Exec(ctx, `DELETE FROM current_game`); err != nil {
			return err
		}
		return record(ctx, tx, admin, ActionEndGame, starter)
	})
}

// FeatureFlags returns the flags that an admin has changed (ADR-010).
func (s *Store) FeatureFlags(ctx context.Context) (map[string]feature.Change, error) {
	rows, err := s.pool.Query(ctx, `SELECT id, is_on, changed_by, changed_at FROM feature_flags`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := map[string]feature.Change{}
	for rows.Next() {
		var id string
		var c feature.Change
		if err := rows.Scan(&id, &c.On, &c.By, &c.At); err != nil {
			return nil, err
		}
		out[id] = c
	}
	return out, rows.Err()
}

// SetFeatureFlag saves a changed flag with an activity entry that names it.
func (s *Store) SetFeatureFlag(ctx context.Context, id, name string, c feature.Change) error {
	return s.inTx(ctx, func(tx pgx.Tx) error {
		if _, err := tx.Exec(ctx, `INSERT INTO feature_flags (id, is_on, changed_by, changed_at) VALUES ($1, $2, $3, $4)
			ON CONFLICT (id) DO UPDATE SET is_on = EXCLUDED.is_on, changed_by = EXCLUDED.changed_by,
				changed_at = EXCLUDED.changed_at`, id, c.On, c.By, c.At); err != nil {
			return err
		}
		action := ActionFeatureOff
		if c.On {
			action = ActionFeatureOn
		}
		return record(ctx, tx, c.By, action, name)
	})
}

// Activity is one thing an admin did (REQ-012-AC12).
type Activity struct {
	ID     int64     `json:"id"`
	At     time.Time `json:"at"`
	Actor  string    `json:"actor"`
	Action string    `json:"action"`
	Target string    `json:"target"`
}

// AdminActivity lists what admins did, newest first, older than before (0
// for the newest).
func (s *Store) AdminActivity(ctx context.Context, before int64, limit int) (list []Activity, more bool, err error) {
	if before <= 0 {
		before = 1<<63 - 1
	}
	rows, err := s.pool.Query(ctx, `SELECT id, at, actor, action, COALESCE(target, '') FROM admin_activity
		WHERE id < $1 ORDER BY id DESC LIMIT $2`, before, limit+1)
	if err != nil {
		return nil, false, err
	}
	defer rows.Close()
	list = []Activity{}
	for rows.Next() {
		var a Activity
		if err := rows.Scan(&a.ID, &a.At, &a.Actor, &a.Action, &a.Target); err != nil {
			return nil, false, err
		}
		list = append(list, a)
	}
	if err := rows.Err(); err != nil {
		return nil, false, err
	}
	if len(list) > limit {
		return list[:limit], true, nil
	}
	return list, false, nil
}
