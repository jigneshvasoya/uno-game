package table

import (
	"context"
	"time"

	"github.com/jigneshvasoya/uno-game/code/internal/store"
)

// What the admin area needs from the table (DES-006).

// AdminPlayer is a seated player as admins see them: never with cards.
type AdminPlayer struct {
	Name      string `json:"name"`
	Connected bool   `json:"connected"`
}

// AdminGame is the current game as admins see it.
type AdminGame struct {
	State       string        `json:"state"`
	Players     []AdminPlayer `json:"players"`
	Starter     string        `json:"starter,omitempty"`
	StartedAt   *time.Time    `json:"startedAt,omitempty"`
	PausedAt    *time.Time    `json:"pausedAt,omitempty"`
	PausedBy    string        `json:"pausedBy,omitempty"`
	PauseReason string        `json:"pauseReason,omitempty"`
}

func (s *snapshot) nameOf(id int64) string {
	if i := s.seatOf(id); i >= 0 {
		return s.Seats[i].Name
	}
	return ""
}

// ForAdmin describes the table for the admin area.
func (t *Table) ForAdmin() AdminGame {
	t.mu.Lock()
	defer t.mu.Unlock()
	s := &t.s
	g := AdminGame{State: s.State, Players: []AdminPlayer{}, Starter: s.nameOf(s.Starter)}
	for _, p := range s.Seats {
		g.Players = append(g.Players, AdminPlayer{Name: p.Name, Connected: t.conns[p.ID] > 0})
	}
	if s.State != StateWaiting {
		at := s.StartedAt
		g.StartedAt = &at
	}
	if s.State == StatePaused {
		at := s.PausedAt
		g.PausedAt, g.PausedBy, g.PauseReason = &at, s.nameOf(s.PausedBy), s.PauseReason
	}
	return g
}

// AdminEnd ends the game that started at startedAt without a winner,
// whether it is being played or paused (REQ-012-AC11). The start time keeps
// a page left open from ending a later game.
func (t *Table) AdminEnd(ctx context.Context, admin Player, startedAt time.Time) error {
	t.mu.Lock()
	defer t.mu.Unlock()
	if t.s.State == StateWaiting || !t.s.StartedAt.Equal(startedAt) {
		return refuse(409, "already_changed", "That game is already over.")
	}
	starter := t.s.nameOf(t.s.Starter)
	if err := t.abandonWith(EndAdmin, 0, func() error { return t.store.EndGameByAdmin(ctx, admin.Name, starter) }); err != nil {
		return err
	}
	t.log(ctx, store.EventGameEnded, admin.ID, admin.Name)
	return nil
}

// Remove takes a blocked player off the table: out of the list while
// waiting, and by pausing a game being played, as if they left
// (REQ-012-AC8).
func (t *Table) Remove(ctx context.Context, id int64) error {
	t.mu.Lock()
	defer t.mu.Unlock()
	i := t.s.seatOf(id)
	if i < 0 {
		return nil
	}
	switch t.s.State {
	case StateWaiting:
		return t.removeWaiting(ctx, i)
	case StatePlaying:
		return t.pause(ctx, id, PauseLeft)
	}
	return nil
}
