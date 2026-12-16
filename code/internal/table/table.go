// Package table runs the site's one game (DES-001): who has joined,
// starting, pausing, resuming and ending, connections and their timers, and
// the times to UNO and to finish. It applies one change at a time, saves the
// game before anyone is told about a change, and builds each player's view.
// The rules themselves are in internal/game.
package table

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"strings"
	"sync"
	"time"

	"github.com/jigneshvasoya/uno-game/code/internal/game"
	"github.com/jigneshvasoya/uno-game/code/internal/store"
)

// Timings from DES-001 and REQ-007.
const (
	DisconnectWait = 60 * time.Second
	PauseLimit     = 24 * time.Hour
)

// States of the table, as the view's state field.
const (
	StateWaiting = "waiting"
	StatePlaying = "playing"
	StatePaused  = "paused"
)

// Reasons for a pause, as the view's pauseReason field (DES-003).
const (
	PausePaused       = "paused"
	PauseLeft         = "left"
	PauseDisconnected = "disconnected"
)

// Reasons a game ended, as the view's ended.reason field (DES-003).
const (
	EndWon     = "won"
	EndEnded   = "ended"
	EndExpired = "expired"
)

// Store is what the table needs from internal/store.
type Store interface {
	SaveCurrent(ctx context.Context, version int64, state []byte) error
	LoadCurrent(ctx context.Context) (version int64, state []byte, ok bool, err error)
	ClearCurrent(ctx context.Context) error
	FinishGame(ctx context.Context, g store.FinishedGame) (int64, error)
	LastGameID(ctx context.Context) (int64, error)
}

// Clock gives the time and runs functions later. Tests pass a fake.
type Clock interface {
	Now() time.Time
	AfterFunc(d time.Duration, f func()) Timer
}

// Timer is a function scheduled by a Clock.
type Timer interface{ Stop() bool }

// RealClock is the system clock.
type RealClock struct{}

func (RealClock) Now() time.Time { return time.Now() }

func (RealClock) AfterFunc(d time.Duration, f func()) Timer { return time.AfterFunc(d, f) }

// Player identifies a signed-in player.
type Player struct {
	ID   int64  `json:"id"`
	Name string `json:"name"`
}

// Error is a refused request, with the status and code from DES-001,
// Errors, and a message for the player.
type Error struct {
	Status  int
	Code    string
	Message string
}

func (e *Error) Error() string { return e.Code + ": " + e.Message }

func refuse(status int, code, msg string) error {
	return &Error{Status: status, Code: code, Message: msg}
}

// Seat is a player at the table. While waiting, seats are in the order the
// players joined; once a game starts, index i is game seat i.
type Seat struct {
	Player
	UnoMs *int64 `json:"unoMs,omitempty"`
}

// Ended says how the previous game ended (DES-003).
type Ended struct {
	Reason string `json:"reason"`
	By     int64  `json:"by"`
}

// LastAction is the action that made a view (DES-003).
type LastAction struct {
	At     int64      `json:"at"`
	Player int64      `json:"player"`
	Type   string     `json:"type"`
	Card   game.Card  `json:"card,omitempty"`
	Color  game.Color `json:"color,omitempty"`
	Target int64      `json:"target,omitempty"`
	Guilty *bool      `json:"guilty,omitempty"`
}

// snapshot is everything saved about the table.
type snapshot struct {
	Version int64 `json:"version"`
	// MoveVersion is the version of the last change made by a request.
	// Later versions only show connections changing, so an action chosen
	// from any of them is still current.
	MoveVersion int64       `json:"moveVersion"`
	State       string      `json:"state"`
	Seats       []Seat      `json:"seats"`
	Starter     int64       `json:"starter"`
	Game        *game.State `json:"game,omitempty"`
	StartedAt   time.Time   `json:"startedAt"`
	PlayedMs    int64       `json:"playedMs"`
	PausedAt    time.Time   `json:"pausedAt"`
	PausedBy    int64       `json:"pausedBy,omitempty"`
	PauseReason string      `json:"pauseReason,omitempty"`
	LastAction  *LastAction `json:"lastAction,omitempty"`
	LastGame    int64       `json:"lastGame"`
	Ended       *Ended      `json:"ended,omitempty"`
}

func (s snapshot) clone() snapshot {
	c := s
	c.Seats = make([]Seat, len(s.Seats))
	copy(c.Seats, s.Seats)
	if s.Game != nil {
		g := s.Game.Clone()
		c.Game = &g
	}
	return c
}

// Table is the site's one table. It is safe for concurrent use.
type Table struct {
	mu       sync.Mutex
	store    Store
	clock    Clock
	rnd      game.Rand
	settings game.Settings

	s snapshot
	// playingSince is when the played time last started counting.
	playingSince time.Time

	conns       map[int64]int
	gone        map[int64]Timer // disconnect timers by player
	pauseTimer  Timer
	subscribers map[*Subscription]struct{}
}

// New loads the saved game, if any. A game that was being played comes back
// paused, with nobody connected (DES-001, Failure handling).
func New(ctx context.Context, st Store, clock Clock, rnd game.Rand, settings game.Settings) (*Table, error) {
	t := &Table{
		store: st, clock: clock, rnd: rnd, settings: settings,
		conns: map[int64]int{}, gone: map[int64]Timer{}, subscribers: map[*Subscription]struct{}{},
	}
	last, err := st.LastGameID(ctx)
	if err != nil {
		return nil, err
	}
	t.s = snapshot{State: StateWaiting, Seats: []Seat{}, LastGame: last}
	version, data, ok, err := st.LoadCurrent(ctx)
	if err != nil {
		return nil, err
	}
	if ok {
		var s snapshot
		if err := json.Unmarshal(data, &s); err != nil {
			return nil, fmt.Errorf("table: saved game: %w", err)
		}
		s.Version = version
		s.LastGame = last
		switch s.State {
		case StatePlaying:
			s.State = StatePaused
			s.PausedAt = clock.Now()
			s.PausedBy = 0
			s.PauseReason = PauseDisconnected
			t.s = s
		case StatePaused:
			t.s = s
		}
		// A waiting table is not restored: its players are disconnected.
	}
	if t.s.State == StatePaused {
		t.armPauseTimer()
	}
	return t, nil
}

// seatOf returns the seat of a player, or -1.
func (s *snapshot) seatOf(id int64) int {
	for i, p := range s.Seats {
		if p.ID == id {
			return i
		}
	}
	return -1
}

// played returns the playing time so far.
func (t *Table) played() int64 {
	ms := t.s.PlayedMs
	if t.s.State == StatePlaying {
		ms += t.clock.Now().Sub(t.playingSince).Milliseconds()
	}
	return ms
}

// commit saves n and makes it the table's state, then sends every view. If
// saving fails, the table stays as it was (DES-001, Failure handling).
func (t *Table) commit(ctx context.Context, n snapshot) error {
	n.Version = t.s.Version + 1
	n.MoveVersion = n.Version
	now := t.clock.Now()
	if n.State == StatePlaying && t.s.State == StatePlaying {
		// Save the time played so far, so that a restart continues from the
		// last saved move (DES-001, Time).
		n.PlayedMs += now.Sub(t.playingSince).Milliseconds()
	}
	if n.State != StateWaiting {
		data, err := json.Marshal(n)
		if err != nil {
			return err
		}
		if err := t.store.SaveCurrent(ctx, n.Version, data); err != nil {
			log.Printf("table: save: %v", err)
			return refuse(503, "unavailable", "The game could not be saved. Try again.")
		}
	}
	if n.State == StatePlaying {
		t.playingSince = now
	}
	t.s = n
	t.broadcast()
	return nil
}

// Join seats a signed-in player while the table is waiting (REQ-001). A
// player who already has a seat keeps it (REQ-001-AC4).
func (t *Table) Join(ctx context.Context, p Player) error {
	t.mu.Lock()
	defer t.mu.Unlock()
	if t.s.seatOf(p.ID) >= 0 {
		return nil
	}
	if t.s.State != StateWaiting {
		return refuse(409, "game_started", "This game has already started. You can join the next one.")
	}
	if len(t.s.Seats) >= game.MaxPlayers {
		return refuse(409, "game_full", "This game already has 10 players. You can join the next one.")
	}
	n := t.s.clone()
	n.Seats = append(n.Seats, Seat{Player: p})
	n.Starter = n.Seats[0].ID
	n.Ended = nil
	if err := t.commit(ctx, n); err != nil {
		return err
	}
	if t.conns[p.ID] == 0 {
		t.armGone(p.ID)
	}
	return nil
}

// Leave removes a waiting player. During a game it pauses the game and keeps
// the seat (DES-001, Interfaces).
func (t *Table) Leave(ctx context.Context, p Player) error {
	t.mu.Lock()
	defer t.mu.Unlock()
	i := t.s.seatOf(p.ID)
	if i < 0 {
		return refuse(403, "not_in_game", "You are not in this game.")
	}
	switch t.s.State {
	case StateWaiting:
		return t.removeWaiting(ctx, i)
	case StatePlaying:
		return t.pause(ctx, p.ID, PauseLeft)
	}
	return nil
}

func (t *Table) removeWaiting(ctx context.Context, i int) error {
	n := t.s.clone()
	n.Seats = append(n.Seats[:i], n.Seats[i+1:]...)
	n.Starter = 0
	if len(n.Seats) > 0 {
		n.Starter = n.Seats[0].ID // REQ-001-AC11
	}
	return t.commit(ctx, n)
}

// Start deals the game. Only the starter can, with 2 to 10 players
// (REQ-001-AC6, AC7).
func (t *Table) Start(ctx context.Context, p Player) error {
	t.mu.Lock()
	defer t.mu.Unlock()
	if t.s.seatOf(p.ID) < 0 {
		return refuse(403, "not_in_game", "Join the game first.")
	}
	if t.s.State != StateWaiting {
		return refuse(409, "game_started", "This game has already started.")
	}
	if p.ID != t.s.Starter {
		return refuse(403, "not_starter", "Only the player who joined first can start the game.")
	}
	if len(t.s.Seats) < game.MinPlayers {
		return refuse(409, "not_enough_players", "At least 2 players are needed to start.")
	}
	g, err := game.New(len(t.s.Seats), t.settings, t.rnd)
	if err != nil {
		return err
	}
	n := t.s.clone()
	n.State = StatePlaying
	n.Game = &g
	n.StartedAt = t.clock.Now().UTC()
	n.PlayedMs = 0
	n.Ended = nil
	n.LastAction = &LastAction{At: n.Version + 1, Player: p.ID, Type: "start"}
	return t.commit(ctx, n)
}

// Pause pauses the game. Any player in it can (REQ-007-AC6).
func (t *Table) Pause(ctx context.Context, p Player) error {
	t.mu.Lock()
	defer t.mu.Unlock()
	if t.s.seatOf(p.ID) < 0 {
		return refuse(403, "not_in_game", "You are not in this game.")
	}
	if t.s.State != StatePlaying {
		return refuse(409, "game_paused", "The game is not being played.")
	}
	return t.pause(ctx, p.ID, PausePaused)
}

func (t *Table) pause(ctx context.Context, by int64, reason string) error {
	n := t.s.clone()
	n.PlayedMs = t.played()
	n.State = StatePaused
	n.PausedAt = t.clock.Now()
	n.PausedBy = by
	n.PauseReason = reason
	if reason == PausePaused {
		n.LastAction = &LastAction{At: n.Version + 1, Player: by, Type: "pause"}
	}
	if err := t.commit(ctx, n); err != nil {
		return err
	}
	t.armPauseTimer()
	return nil
}

// Resume continues a paused game. Only the starter can, with every player
// connected (REQ-007-AC7, AC8).
func (t *Table) Resume(ctx context.Context, p Player) error {
	t.mu.Lock()
	defer t.mu.Unlock()
	if t.s.seatOf(p.ID) < 0 {
		return refuse(403, "not_in_game", "You are not in this game.")
	}
	if t.s.State != StatePaused {
		return refuse(409, "game_paused", "The game is not paused.")
	}
	if p.ID != t.s.Starter {
		return refuse(403, "not_starter", "Only the player who started the game can resume it.")
	}
	if missing := t.missing(); len(missing) > 0 {
		return refuse(409, "players_missing", "Waiting for "+joinNames(missing)+" to come back.")
	}
	n := t.s.clone()
	n.State = StatePlaying
	n.PausedBy = 0
	n.PauseReason = ""
	n.PausedAt = time.Time{}
	n.LastAction = &LastAction{At: n.Version + 1, Player: p.ID, Type: "resume"}
	if err := t.commit(ctx, n); err != nil {
		return err
	}
	t.stopPauseTimer()
	return nil
}

// End ends a paused game without a winner. Only the starter can
// (REQ-007-AC11).
func (t *Table) End(ctx context.Context, p Player) error {
	t.mu.Lock()
	defer t.mu.Unlock()
	if t.s.seatOf(p.ID) < 0 {
		return refuse(403, "not_in_game", "You are not in this game.")
	}
	if t.s.State != StatePaused {
		return refuse(409, "game_paused", "Pause the game before ending it.")
	}
	if p.ID != t.s.Starter {
		return refuse(403, "not_starter", "Only the player who started the game can end it.")
	}
	return t.abandon(ctx, EndEnded, p.ID)
}

// abandon ends the game without a winner. Nothing goes to the history.
func (t *Table) abandon(ctx context.Context, reason string, by int64) error {
	if err := t.store.ClearCurrent(ctx); err != nil {
		log.Printf("table: clear: %v", err)
		return refuse(503, "unavailable", "The game could not be saved. Try again.")
	}
	t.stopPauseTimer()
	n := snapshot{State: StateWaiting, Seats: []Seat{}, LastGame: t.s.LastGame,
		Ended: &Ended{Reason: reason, By: by}, Version: t.s.Version}
	t.resetSeats(n)
	return nil
}

// resetSeats makes n, a waiting table, current, and drops the timers of the
// players who no longer have seats.
func (t *Table) resetSeats(n snapshot) {
	n.Version = t.s.Version + 1
	n.MoveVersion = n.Version
	t.s = n
	for id, tm := range t.gone {
		tm.Stop()
		delete(t.gone, id)
	}
	t.broadcast()
}

// ActionRequest is a game action from a player (DES-001, Actions).
type ActionRequest struct {
	Type    game.ActionType `json:"type"`
	Card    game.Card       `json:"card,omitempty"`
	Color   game.Color      `json:"color,omitempty"`
	Player  int64           `json:"player,omitempty"` // the player to catch
	Version *int64          `json:"version,omitempty"`
}

// Act applies a game action.
func (t *Table) Act(ctx context.Context, p Player, a ActionRequest) error {
	t.mu.Lock()
	defer t.mu.Unlock()
	seat := t.s.seatOf(p.ID)
	if seat < 0 || t.s.State == StateWaiting {
		return refuse(403, "not_in_game", "You are not in this game.")
	}
	if t.s.State == StatePaused {
		return refuse(409, "game_paused", "The game is paused.") // REQ-007-AC2
	}
	if a.Type != game.ActionCallUno && a.Type != game.ActionCatch {
		if a.Version == nil {
			return refuse(400, "invalid_request", "The version is missing.")
		}
		if *a.Version < t.s.MoveVersion || *a.Version > t.s.Version {
			return refuse(409, "stale_version", "The table changed. Check it and try again.")
		}
	}
	act := game.Action{Type: a.Type, Player: seat, Card: a.Card, Color: a.Color}
	if a.Type == game.ActionCatch {
		act.Target = t.s.seatOf(a.Player)
		if act.Target < 0 {
			return refuse(400, "invalid_request", "That player is not in this game.")
		}
	}
	before := *t.s.Game
	g, err := game.Apply(before, act, t.rnd)
	if err != nil {
		return gameError(err)
	}

	n := t.s.clone()
	n.Game = &g
	played := t.played()
	la := &LastAction{At: n.Version + 1, Player: p.ID, Type: string(a.Type), Card: a.Card, Color: a.Color}
	switch a.Type {
	case game.ActionCatch:
		la.Target = a.Player
	case game.ActionChallenge:
		by := before.Pending.Player
		la.Target = n.Seats[by].ID
		guilty := len(g.Players[by].Hand) > len(before.Players[by].Hand)
		la.Guilty = &guilty
	case game.ActionPlay:
		if !a.Card.IsWild() {
			la.Color = ""
		}
	}
	n.LastAction = la
	// REQ-006-AC1, AC6: the first time a player holds one card.
	for i := range n.Seats {
		if n.Seats[i].UnoMs == nil && len(g.Players[i].Hand) == 1 {
			ms := played
			n.Seats[i].UnoMs = &ms
		}
	}
	if g.Phase == game.PhaseFinished {
		return t.finish(ctx, n, played)
	}
	return t.commit(ctx, n)
}

// finish saves the results and opens the table for the next game.
func (t *Table) finish(ctx context.Context, n snapshot, played int64) error {
	g := n.Game
	fg := store.FinishedGame{StartedAt: n.StartedAt, EndedAt: t.clock.Now().UTC(), PlayedMs: played}
	for i, seat := range n.Seats {
		r := store.Result{PlayerID: seat.ID, Won: i == g.Winner, CardsLeft: len(g.Players[i].Hand), UnoMs: seat.UnoMs}
		if i == g.Winner {
			r.Score = g.Scores[i]
			ms := played
			r.FinishMs = &ms // REQ-006-AC2
			if r.UnoMs == nil {
				// A Wild Draw 4 cancel can end the game for a player who
				// never held one card alone; their finish is their UNO too.
				r.UnoMs = &ms
			}
		}
		fg.Results = append(fg.Results, r)
	}
	id, err := t.store.FinishGame(ctx, fg)
	if err != nil {
		log.Printf("table: finish: %v", err)
		return refuse(503, "unavailable", "The game could not be saved. Try again.")
	}
	winner := n.Seats[g.Winner].ID
	la := n.LastAction
	t.resetSeats(snapshot{State: StateWaiting, Seats: []Seat{}, LastGame: id,
		Ended: &Ended{Reason: EndWon, By: winner}, LastAction: la})
	return nil
}

func gameError(err error) error {
	switch {
	case errors.Is(err, game.ErrNotYourTurn):
		return refuse(409, "not_your_turn", "It is not your turn.")
	case errors.Is(err, game.ErrIllegalMove):
		msg := strings.TrimPrefix(err.Error(), game.ErrIllegalMove.Error()+": ")
		if msg != "" {
			msg = strings.ToUpper(msg[:1]) + msg[1:] + "."
		}
		return refuse(409, "illegal_move", msg)
	case errors.Is(err, game.ErrGameOver):
		return refuse(409, "illegal_move", "The game is over.")
	default:
		return refuse(400, "invalid_request", "That action is not valid.")
	}
}

// missing returns the seated players who are not connected.
func (t *Table) missing() []string {
	var out []string
	for _, s := range t.s.Seats {
		if t.conns[s.ID] == 0 {
			out = append(out, s.Name)
		}
	}
	return out
}

func joinNames(names []string) string {
	switch len(names) {
	case 0:
		return ""
	case 1:
		return names[0]
	}
	return strings.Join(names[:len(names)-1], ", ") + " and " + names[len(names)-1]
}

// connect counts an open event stream for a player.
func (t *Table) connect(id int64) {
	t.conns[id]++
	if tm, ok := t.gone[id]; ok {
		tm.Stop()
		delete(t.gone, id)
	}
}

// disconnect counts a closed event stream. A seated player with no streams
// left has 60 seconds to come back (REQ-001-AC10, REQ-002-AC6).
func (t *Table) disconnect(id int64) {
	t.conns[id]--
	if t.conns[id] > 0 {
		return
	}
	delete(t.conns, id)
	if t.s.seatOf(id) >= 0 {
		t.armGone(id)
	}
}

func (t *Table) armGone(id int64) {
	if tm, ok := t.gone[id]; ok {
		tm.Stop()
	}
	var tm Timer
	tm = t.clock.AfterFunc(DisconnectWait, func() {
		t.mu.Lock()
		defer t.mu.Unlock()
		if t.gone[id] != tm || t.conns[id] > 0 {
			return
		}
		delete(t.gone, id)
		t.goneTooLong(id)
	})
	t.gone[id] = tm
}

// goneTooLong handles a player gone for 60 seconds.
func (t *Table) goneTooLong(id int64) {
	ctx := context.Background()
	i := t.s.seatOf(id)
	if i < 0 {
		return
	}
	var err error
	switch t.s.State {
	case StateWaiting:
		err = t.removeWaiting(ctx, i)
	case StatePlaying:
		err = t.pause(ctx, id, PauseDisconnected)
	}
	if err != nil {
		log.Printf("table: player %d gone: %v", id, err)
	}
}

func (t *Table) armPauseTimer() {
	t.stopPauseTimer()
	wait := PauseLimit - t.clock.Now().Sub(t.s.PausedAt)
	if wait < 0 {
		wait = 0
	}
	var tm Timer
	tm = t.clock.AfterFunc(wait, func() {
		t.mu.Lock()
		defer t.mu.Unlock()
		if t.pauseTimer != tm || t.s.State != StatePaused {
			return
		}
		t.pauseTimer = nil
		if err := t.abandon(context.Background(), EndExpired, 0); err != nil {
			log.Printf("table: end after 24 hours: %v", err)
		}
	})
	t.pauseTimer = tm
}

func (t *Table) stopPauseTimer() {
	if t.pauseTimer != nil {
		t.pauseTimer.Stop()
		t.pauseTimer = nil
	}
}
