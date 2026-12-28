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

	"github.com/jigneshvasoya/uno-game/code/internal/feature"
	"github.com/jigneshvasoya/uno-game/code/internal/game"
	"github.com/jigneshvasoya/uno-game/code/internal/store"
	"github.com/jigneshvasoya/uno-game/code/internal/theme"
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
	EndAdmin   = "admin" // an admin ended it (DES-006)
)

// Store is what the table needs from internal/store.
type Store interface {
	SaveCurrent(ctx context.Context, version int64, state []byte) error
	LoadCurrent(ctx context.Context) (version int64, state []byte, ok bool, err error)
	ClearCurrent(ctx context.Context) error
	FinishGame(ctx context.Context, g store.FinishedGame) (int64, error)
	LastGameID(ctx context.Context) (int64, error)
	PlayerTheme(ctx context.Context, id int64) (string, error)
	SetPlayerTheme(ctx context.Context, id int64, theme string) error
	// EndGameByAdmin is ClearCurrent with an entry in the admin activity.
	EndGameByAdmin(ctx context.Context, admin, starter string) error
	// LogSecurity adds an entry to the security log (REQ-012-AC18).
	LogSecurity(ctx context.Context, e store.SecurityEvent) error
}

// Features tells the table which features are on (DES-006, Feature flags).
type Features interface{ On(id string) bool }

type allOn struct{}

func (allOn) On(string) bool { return true }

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
	// Theme is the table's card theme (REQ-010, DES-004).
	Theme string `json:"theme,omitempty"`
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
	features Features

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
		store: st, clock: clock, rnd: rnd, settings: settings, features: allOn{},
		conns: map[int64]int{}, gone: map[int64]Timer{}, subscribers: map[*Subscription]struct{}{},
	}
	last, err := st.LastGameID(ctx)
	if err != nil {
		return nil, err
	}
	t.s = snapshot{State: StateWaiting, Seats: []Seat{}, LastGame: last, Theme: theme.Default}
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
		s.Theme = theme.OrDefault(s.Theme) // REQ-010-AC12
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

// UseFeatures sets where the table asks which features are on. Without it,
// every feature is on. Call it before the table is used.
func (t *Table) UseFeatures(f Features) { t.features = f }

// Refresh sends every view again, after a feature was switched. The game and
// its move version stay the same.
func (t *Table) Refresh() {
	t.mu.Lock()
	defer t.mu.Unlock()
	t.s.Version++
	t.broadcast()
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
	return t.save(ctx, n, true)
}

// save is commit; move false keeps the move version, for a change that does
// not alter the game, so an action chosen just before it is still current.
func (t *Table) save(ctx context.Context, n snapshot, move bool) error {
	n.Version = t.s.Version + 1
	if move {
		n.MoveVersion = n.Version
	}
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
	if len(n.Seats) == 1 {
		n.Theme = t.rememberedTheme(ctx, p.ID) // REQ-010-AC4, AC5
	}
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
	n.Theme = theme.Default
	if len(n.Seats) > 0 {
		n.Starter = n.Seats[0].ID // REQ-001-AC11
		if n.Starter == t.s.Starter {
			n.Theme = t.s.Theme
		} else {
			n.Theme = t.rememberedTheme(ctx, n.Starter) // REQ-010-AC5
		}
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
	settings := t.settings
	settings.NoWildCancel = !t.features.On(feature.WildCancel) // kept for the whole game (REQ-013-AC9)
	g, err := game.New(len(t.s.Seats), settings, t.rnd)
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
	if err := t.commit(ctx, n); err != nil {
		return err
	}
	t.log(ctx, store.EventGameStarted, p.ID, p.Name)
	return nil
}

// log adds a game to the security log. The game goes on when that fails. The
// caller holds the table's lock, so it waits only a short time.
func (t *Table) log(ctx context.Context, event string, player int64, name string) {
	ctx, cancel := context.WithTimeout(context.WithoutCancel(ctx), store.LogTimeout)
	defer cancel()
	if err := t.store.LogSecurity(ctx, store.SecurityEvent{Event: event, PlayerID: player, Name: name}); err != nil {
		log.Printf("table: security log: %s: %v", event, err)
	}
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
	name := t.s.nameOf(by)
	if err := t.abandonWith(reason, by, func() error { return t.store.ClearCurrent(ctx) }); err != nil {
		return err
	}
	t.log(ctx, store.EventGameEnded, by, name)
	return nil
}

func (t *Table) abandonWith(reason string, by int64, clear func() error) error {
	if err := clear(); err != nil {
		log.Printf("table: clear: %v", err)
		return refuse(503, "unavailable", "The game could not be saved. Try again.")
	}
	t.stopPauseTimer()
	n := snapshot{State: StateWaiting, Seats: []Seat{}, LastGame: t.s.LastGame,
		Ended: &Ended{Reason: reason, By: by}, Version: t.s.Version, Theme: theme.Default}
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
	fg := store.FinishedGame{StartedAt: n.StartedAt, EndedAt: t.clock.Now().UTC(), PlayedMs: played,
		Theme: t.shownTheme(n.Theme)} // REQ-010-AC14, REQ-013-AC7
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
	winner := n.Seats[g.Winner]
	la := n.LastAction
	t.resetSeats(snapshot{State: StateWaiting, Seats: []Seat{}, LastGame: id,
		Ended: &Ended{Reason: EndWon, By: winner.ID}, LastAction: la, Theme: theme.Default})
	t.log(ctx, store.EventGameFinished, winner.ID, winner.Name)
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

// rememberedTheme returns the theme a player last picked, or the default.
// A failed lookup is logged and gives the default.
func (t *Table) rememberedTheme(ctx context.Context, id int64) string {
	th, err := t.store.PlayerTheme(ctx, id)
	if err != nil {
		log.Printf("table: theme of player %d: %v", id, err)
	}
	return theme.OrDefault(th)
}

// themeHolder returns the player who can change the theme, or 0 (DES-004,
// Who can change the theme). While waiting it is the starter. During a game
// it is the starter while connected, otherwise the first connected player in
// join order (REQ-010-AC15).
func (t *Table) themeHolder() int64 {
	s := &t.s
	if s.State == StateWaiting {
		return s.Starter
	}
	if t.conns[s.Starter] > 0 {
		return s.Starter
	}
	for _, seat := range s.Seats {
		if t.conns[seat.ID] > 0 {
			return seat.ID
		}
	}
	return 0
}

// shownTheme is the theme players see for a table's own theme: Classic while
// card themes are turned off (REQ-013-AC7). The table keeps its own.
func (t *Table) shownTheme(id string) string {
	if !t.features.On(feature.CardThemes) {
		return theme.Default
	}
	return theme.OrDefault(id)
}

// SetTheme changes the table's card theme. Only the theme holder can, at
// any time (REQ-010-AC2, AC3, AC8, AC13, AC15). The game itself is not
// changed, and the change keeps the move version, so a pending action is
// not refused as stale. The pick is also remembered for the player
// (REQ-010-AC5).
func (t *Table) SetTheme(ctx context.Context, p Player, id string) error {
	t.mu.Lock()
	defer t.mu.Unlock()
	if !theme.Valid(id) {
		return refuse(400, "invalid_request", "That card theme does not exist.")
	}
	if !t.features.On(feature.CardThemes) {
		return refuse(403, "feature_off", "Card themes are turned off.")
	}
	if t.s.seatOf(p.ID) < 0 {
		return refuse(403, "not_in_game", "You are not in this game.")
	}
	holder := t.themeHolder()
	if p.ID != holder {
		msg := "Only the player who started the game can change the cards."
		if i := t.s.seatOf(holder); i >= 0 {
			msg = "Only " + t.s.Seats[i].Name + " can change the cards now."
		}
		return refuse(403, "not_starter", msg)
	}
	if id == t.s.Theme {
		return nil
	}
	n := t.s.clone()
	n.Theme = id
	if err := t.save(ctx, n, false); err != nil {
		return err
	}
	if err := t.store.SetPlayerTheme(ctx, p.ID, id); err != nil {
		log.Printf("table: remember theme of player %d: %v", p.ID, err)
	}
	return nil
}
