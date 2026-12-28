package store

import (
	"context"
	"time"
)

// Events of the security log (DES-006, Security log).
const (
	EventSignUp             = "sign-up"
	EventSignIn             = "sign-in"
	EventWrongPassword      = "wrong-password"
	EventLocked             = "locked"
	EventPasswordChanged    = "password-changed"
	EventAdminOpened        = "admin-opened"
	EventAdminWrongPassword = "admin-wrong-password"
	EventGameStarted        = "game-started"
	EventGameFinished       = "game-finished"
	EventGameEnded          = "game-ended"
)

// SecurityLogDays is how long an entry is kept (REQ-012-AC19).
const SecurityLogDays = 90

// SecurityEvent is an entry of the security log (REQ-012-AC18). It never
// holds a password or a cookie.
type SecurityEvent struct {
	ID       int64     `json:"id"`
	At       time.Time `json:"at"`
	Event    string    `json:"event"`
	PlayerID int64     `json:"playerId"` // 0 for nobody
	Name     string    `json:"name"`
	Address  string    `json:"address"` // empty for games
}

// LogTimeout is how long a request or a game waits for an entry to be saved.
const LogTimeout = 3 * time.Second

// LogSecurity adds an entry. The database sets its number and time.
func (s *Store) LogSecurity(ctx context.Context, e SecurityEvent) error {
	_, err := s.pool.Exec(ctx, `INSERT INTO security_log (event, player_id, name, address)
		VALUES ($1, NULLIF($2::bigint, 0), $3, NULLIF($4, ''))`, e.Event, e.PlayerID, e.Name, e.Address)
	return err
}

// SecurityLog lists the entries, newest first, older than before (0 for the
// newest).
func (s *Store) SecurityLog(ctx context.Context, before int64, limit int) (list []SecurityEvent, more bool, err error) {
	if before <= 0 {
		before = 1<<63 - 1
	}
	rows, err := s.pool.Query(ctx, `SELECT id, at, event, COALESCE(player_id, 0), name, COALESCE(address, '')
		FROM security_log WHERE id < $1 ORDER BY id DESC LIMIT $2`, before, limit+1)
	if err != nil {
		return nil, false, err
	}
	defer rows.Close()
	list = []SecurityEvent{}
	for rows.Next() {
		var e SecurityEvent
		if err := rows.Scan(&e.ID, &e.At, &e.Event, &e.PlayerID, &e.Name, &e.Address); err != nil {
			return nil, false, err
		}
		list = append(list, e)
	}
	if err := rows.Err(); err != nil {
		return nil, false, err
	}
	if len(list) > limit {
		return list[:limit], true, nil
	}
	return list, false, nil
}

// TrimSecurityLog deletes the entries that are too old by now.
func (s *Store) TrimSecurityLog(ctx context.Context, now time.Time) error {
	_, err := s.pool.Exec(ctx, `DELETE FROM security_log WHERE at < $1`, now.AddDate(0, 0, -SecurityLogDays))
	return err
}
