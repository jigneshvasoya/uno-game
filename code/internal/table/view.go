package table

import (
	"encoding/json"

	"github.com/jigneshvasoya/uno-game/code/internal/feature"
	"github.com/jigneshvasoya/uno-game/code/internal/game"
)

// View is one player's table view (DES-001, Table view, with the fields
// DES-003 adds). It never holds another player's cards, except Revealed,
// which only the challenger gets (REQ-002-AC4, REQ-009-AC11).
type View struct {
	Version int64        `json:"version"`
	State   string       `json:"state"`
	You     *You         `json:"you,omitempty"`
	Players []ViewPlayer `json:"players"`
	// PlayerCount is sent to people without a seat, who may get no names
	// (REQ-013-AC11).
	PlayerCount *int        `json:"playerCount,omitempty"`
	Starter     int64       `json:"starter,omitempty"`
	Turn        int64       `json:"turn,omitempty"`
	Direction   int         `json:"direction,omitempty"`
	Discard     game.Card   `json:"discard,omitempty"`
	Color       game.Color  `json:"color,omitempty"`
	DrawPile    *int        `json:"drawPile,omitempty"`
	WaitingFor  game.Phase  `json:"waitingFor,omitempty"`
	LastCard    bool        `json:"lastCard,omitempty"`
	Catchable   *int64      `json:"catchable"`
	Revealed    *Revealed   `json:"revealed"`
	PausedBy    *int64      `json:"pausedBy"`
	PauseReason string      `json:"pauseReason,omitempty"`
	LastAction  *LastAction `json:"lastAction,omitempty"`
	LastGame    int64       `json:"lastGame"`
	PlayedMs    int64       `json:"playedMs"`
	Ended       *Ended      `json:"ended,omitempty"`
	// Theme is the table's card theme, sent to everyone; ThemeHolder is who
	// can change it, sent to seated players (DES-004, Interfaces).
	Theme       string `json:"theme"`
	ThemeHolder *int64 `json:"themeHolder,omitempty"`
}

// You is the viewer's own part of the view.
type You struct {
	ID             int64       `json:"id"`
	Hand           []game.Card `json:"hand,omitempty"`
	Playable       []game.Card `json:"playable,omitempty"`
	CanCallUno     bool        `json:"canCallUno,omitempty"`
	RisksChallenge bool        `json:"risksChallenge,omitempty"`
}

// ViewPlayer is a player as everyone sees them. Visitors get only the ID
// and name (DES-001, Interfaces).
type ViewPlayer struct {
	ID        int64  `json:"id"`
	Name      string `json:"name"`
	Cards     *int   `json:"cards,omitempty"`
	Connected *bool  `json:"connected,omitempty"`
}

// Revealed is the hand shown to a challenger.
type Revealed struct {
	Player int64       `json:"player"`
	Cards  []game.Card `json:"cards"`
}

// ViewFor builds the view for viewer, the ID of an accepted player, or 0 for
// anyone else.
func (t *Table) ViewFor(viewer int64) View {
	t.mu.Lock()
	defer t.mu.Unlock()
	return t.view(viewer)
}

func (t *Table) view(viewer int64) View {
	s := &t.s
	v := View{Version: s.Version, State: s.State, LastGame: s.LastGame, Ended: s.Ended, Players: []ViewPlayer{},
		Theme: t.shownTheme(s.Theme)}
	seat := s.seatOf(viewer)
	if seat < 0 {
		n := len(s.Seats)
		v.PlayerCount = &n
		if viewer == 0 && !t.features.On(feature.PublicHistory) {
			// REQ-013-AC11: nor who won or ended the last game, by account number.
			if v.Ended != nil {
				v.Ended = &Ended{Reason: v.Ended.Reason}
			}
			return v
		}
		for _, p := range s.Seats {
			v.Players = append(v.Players, ViewPlayer{ID: p.ID, Name: p.Name})
		}
		return v
	}
	v.You = &You{ID: viewer}
	if h := t.themeHolder(); h != 0 && t.features.On(feature.CardThemes) {
		v.ThemeHolder = &h
	}
	v.Starter = s.Starter
	v.LastAction = s.LastAction
	v.PlayedMs = t.played()
	for i, p := range s.Seats {
		connected := t.conns[p.ID] > 0
		vp := ViewPlayer{ID: p.ID, Name: p.Name, Connected: &connected}
		if s.Game != nil {
			n := len(s.Game.Players[i].Hand)
			vp.Cards = &n
		}
		v.Players = append(v.Players, vp)
	}
	if s.State == StatePaused {
		by := s.PausedBy
		v.PausedBy = &by
		v.PauseReason = s.PauseReason
	}
	g := s.Game
	if g == nil {
		return v
	}
	v.Turn = s.Seats[g.Turn].ID
	v.Direction = g.Direction
	v.Discard = g.Top()
	v.Color = g.Color
	pile := len(g.DrawPile)
	v.DrawPile = &pile
	v.WaitingFor = g.Phase
	v.LastCard = g.Pending != nil && g.Pending.LastCard
	if g.Catchable != game.NoPlayer {
		id := s.Seats[g.Catchable].ID
		v.Catchable = &id
	}
	if g.Revealed != nil && g.Revealed.To == seat {
		v.Revealed = &Revealed{Player: s.Seats[g.Revealed.Of].ID, Cards: g.Revealed.Hand}
	}
	v.You.Hand = append([]game.Card{}, g.Players[seat].Hand...)
	if s.State == StatePlaying {
		v.You.Playable = g.Playable(seat)
		v.You.CanCallUno = g.CanCallUno(seat)
	}
	v.You.RisksChallenge = g.HoldsColor(seat)
	return v
}

// Subscription receives a player's views as JSON. Only the latest view is
// kept, so a slow reader skips views it no longer needs.
type Subscription struct {
	viewer int64
	C      chan []byte
}

// Subscribe opens a view stream for viewer (0 for anyone but an accepted player) and counts a
// seated player as connected. The first view is ready on C at once.
func (t *Table) Subscribe(viewer int64) *Subscription {
	t.mu.Lock()
	defer t.mu.Unlock()
	sub := &Subscription{viewer: viewer, C: make(chan []byte, 1)}
	t.subscribers[sub] = struct{}{}
	if viewer != 0 {
		t.connect(viewer)
		if t.s.seatOf(viewer) >= 0 {
			t.s.Version++ // others see the player come back
			t.broadcast()
			return sub
		}
	}
	t.send(sub)
	return sub
}

// Unsubscribe closes a view stream.
func (t *Table) Unsubscribe(sub *Subscription) {
	t.mu.Lock()
	defer t.mu.Unlock()
	if _, ok := t.subscribers[sub]; !ok {
		return
	}
	delete(t.subscribers, sub)
	if sub.viewer != 0 {
		t.disconnect(sub.viewer)
		if t.s.seatOf(sub.viewer) >= 0 && t.conns[sub.viewer] == 0 {
			t.s.Version++
			t.broadcast()
		}
	}
}

// broadcast sends every subscriber its view. Call with t.mu held.
func (t *Table) broadcast() {
	for sub := range t.subscribers {
		t.send(sub)
	}
}

func (t *Table) send(sub *Subscription) {
	data, err := json.Marshal(t.view(sub.viewer))
	if err != nil {
		return
	}
	select {
	case <-sub.C: // drop the view not yet read
	default:
	}
	sub.C <- data
}
