package table

import (
	"context"
	"encoding/json"
	"errors"
	"math/rand/v2"
	"sort"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/jigneshvasoya/uno-game/code/internal/game"
	"github.com/jigneshvasoya/uno-game/code/internal/store"
)

// memStore is an in-memory Store.
type memStore struct {
	mu       sync.Mutex
	version  int64
	state    []byte
	finished []store.FinishedGame
	failSave bool
	// adminEnds is the activity an admin's end of a game leaves.
	adminEnds []string
	themes    map[int64]string
	// security is the security log, as "event name".
	security []string
}

func (m *memStore) LogSecurity(_ context.Context, e store.SecurityEvent) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.security = append(m.security, e.Event+" "+e.Name)
	return nil
}

func (m *memStore) PlayerTheme(_ context.Context, id int64) (string, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	if t, ok := m.themes[id]; ok {
		return t, nil
	}
	return "classic", nil
}

func (m *memStore) SetPlayerTheme(_ context.Context, id int64, t string) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.themes == nil {
		m.themes = map[int64]string{}
	}
	m.themes[id] = t
	return nil
}

func (m *memStore) SaveCurrent(_ context.Context, v int64, s []byte) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.failSave {
		return errors.New("disk full")
	}
	m.version, m.state = v, append([]byte(nil), s...)
	return nil
}

func (m *memStore) LoadCurrent(context.Context) (int64, []byte, bool, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	return m.version, m.state, m.state != nil, nil
}

func (m *memStore) ClearCurrent(context.Context) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.state = nil
	return nil
}

func (m *memStore) EndGameByAdmin(_ context.Context, admin, starter string) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.failSave {
		return errors.New("disk full")
	}
	m.state = nil
	m.adminEnds = append(m.adminEnds, admin+" ended "+starter+"'s game")
	return nil
}

func (m *memStore) FinishGame(_ context.Context, g store.FinishedGame) (int64, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.failSave {
		return 0, errors.New("disk full")
	}
	m.finished = append(m.finished, g)
	m.state = nil
	return int64(len(m.finished)), nil
}

func (m *memStore) LastGameID(context.Context) (int64, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	return int64(len(m.finished)), nil
}

// fakeClock runs timers only when the test advances it.
type fakeClock struct {
	mu     sync.Mutex
	now    time.Time
	timers []*fakeTimer
}

type fakeTimer struct {
	at      time.Time
	f       func()
	stopped bool
}

func (t *fakeTimer) Stop() bool { s := !t.stopped; t.stopped = true; return s }

func (c *fakeClock) Now() time.Time { c.mu.Lock(); defer c.mu.Unlock(); return c.now }

func (c *fakeClock) AfterFunc(d time.Duration, f func()) Timer {
	c.mu.Lock()
	defer c.mu.Unlock()
	t := &fakeTimer{at: c.now.Add(d), f: f}
	c.timers = append(c.timers, t)
	return t
}

// advance moves the clock on and runs the timers that are due, in order.
func (c *fakeClock) advance(d time.Duration) {
	c.mu.Lock()
	c.now = c.now.Add(d)
	var due []*fakeTimer
	rest := c.timers[:0]
	for _, t := range c.timers {
		if !t.stopped && !t.at.After(c.now) {
			due = append(due, t)
		} else if !t.stopped {
			rest = append(rest, t)
		}
	}
	c.timers = rest
	c.mu.Unlock()
	sort.Slice(due, func(i, j int) bool { return due[i].at.Before(due[j].at) })
	for _, t := range due {
		t.stopped = true
		t.f()
	}
}

var (
	maya  = Player{ID: 1, Name: "Maya"}
	arjun = Player{ID: 2, Name: "Arjun"}
	sofia = Player{ID: 3, Name: "Sofia"}
	ctx   = context.Background()
)

func newTable(t *testing.T) (*Table, *memStore, *fakeClock) {
	t.Helper()
	st := &memStore{}
	clock := &fakeClock{now: time.Date(2026, 12, 15, 21, 0, 0, 0, time.UTC)}
	tb, err := New(ctx, st, clock, rand.New(rand.NewPCG(1, 2)), game.DefaultSettings())
	if err != nil {
		t.Fatal(err)
	}
	return tb, st, clock
}

// seat joins each player with an open event stream.
func seat(t *testing.T, tb *Table, ps ...Player) map[int64]*Subscription {
	t.Helper()
	subs := map[int64]*Subscription{}
	for _, p := range ps {
		subs[p.ID] = tb.Subscribe(p.ID)
		if err := tb.Join(ctx, p); err != nil {
			t.Fatalf("join %s: %v", p.Name, err)
		}
	}
	return subs
}

func wantCode(t *testing.T, err error, code string) {
	t.Helper()
	var e *Error
	if !errors.As(err, &e) || e.Code != code {
		t.Fatalf("error = %v, want %s", err, code)
	}
}

func must(t *testing.T, err error) {
	t.Helper()
	if err != nil {
		t.Fatal(err)
	}
}

// fix replaces the dealt game with a known one: seat 0 to play on red-7.
func fix(tb *Table, hands ...[]game.Card) {
	tb.mu.Lock()
	defer tb.mu.Unlock()
	g := game.State{Settings: game.DefaultSettings(), Direction: 1, Phase: game.PhasePlay,
		Catchable: game.NoPlayer, Winner: game.NoPlayer, Dealer: len(hands) - 1,
		Discard: []game.Card{"red-7"}, Color: game.Red}
	for i := 0; i < 30; i++ {
		g.DrawPile = append(g.DrawPile, "green-9")
	}
	for _, h := range hands {
		g.Players = append(g.Players, game.Player{Hand: h})
	}
	tb.s.Game = &g
}

func version(tb *Table) *int64 {
	tb.mu.Lock()
	defer tb.mu.Unlock()
	v := tb.s.Version
	return &v
}

func act(t *testing.T, tb *Table, p Player, a ActionRequest) error {
	t.Helper()
	if a.Type != game.ActionCallUno && a.Type != game.ActionCatch {
		a.Version = version(tb)
	}
	return tb.Act(ctx, p, a)
}

// REQ-001-AC1, AC6, AC7, AC11
func TestPlayersJoinAndOnlyTheFirstCanStart(t *testing.T) {
	tb, _, _ := newTable(t)
	seat(t, tb, maya)
	wantCode(t, tb.Start(ctx, maya), "not_enough_players")
	seat(t, tb, arjun, sofia)
	if v := tb.ViewFor(0); len(v.Players) != 3 || v.Players[0].Name != "Maya" {
		t.Fatalf("visitor sees %+v", v.Players)
	}
	wantCode(t, tb.Start(ctx, arjun), "not_starter")
	must(t, tb.Leave(ctx, maya))
	if v := tb.ViewFor(arjun.ID); v.Starter != arjun.ID {
		t.Fatalf("starter = %d after Maya left, want Arjun", v.Starter)
	}
	must(t, tb.Start(ctx, arjun))
	if v := tb.ViewFor(arjun.ID); v.State != StatePlaying || len(v.You.Hand) < 7 {
		t.Fatalf("after start: %+v", v)
	}
}

// REQ-001-AC3, AC4, AC8
func TestNobodyJoinsAFullOrStartedGame(t *testing.T) {
	tb, _, _ := newTable(t)
	for i := int64(1); i <= 10; i++ {
		seat(t, tb, Player{ID: i, Name: "P"})
	}
	wantCode(t, tb.Join(ctx, Player{ID: 11, Name: "Late"}), "game_full")
	must(t, tb.Start(ctx, Player{ID: 1}))
	wantCode(t, tb.Join(ctx, Player{ID: 12, Name: "New"}), "game_started")
	must(t, tb.Join(ctx, Player{ID: 3, Name: "P"})) // returning player keeps the seat
}

// REQ-001-AC10, REQ-001-AC11
func TestWaitingPlayerIsRemovedAfter60SecondsOffline(t *testing.T) {
	tb, _, clock := newTable(t)
	subs := seat(t, tb, maya, arjun)
	tb.Unsubscribe(subs[maya.ID])
	clock.advance(59 * time.Second)
	if len(tb.ViewFor(0).Players) != 2 {
		t.Fatal("removed before 60 seconds")
	}
	clock.advance(time.Second)
	v := tb.ViewFor(arjun.ID)
	if len(v.Players) != 1 || v.Starter != arjun.ID {
		t.Fatalf("after 60 s: players %+v, starter %d", v.Players, v.Starter)
	}
	must(t, tb.Join(ctx, maya)) // and can join again
}

// REQ-008-AC5: a refresh inside 60 seconds goes unnoticed.
func TestQuickRefreshDoesNotPauseTheGame(t *testing.T) {
	tb, _, clock := newTable(t)
	subs := seat(t, tb, maya, arjun)
	must(t, tb.Start(ctx, maya))
	tb.Unsubscribe(subs[arjun.ID])
	clock.advance(30 * time.Second)
	tb.Subscribe(arjun.ID)
	clock.advance(time.Minute)
	if s := tb.ViewFor(maya.ID).State; s != StatePlaying {
		t.Fatalf("state %s, want playing", s)
	}
}

// REQ-002-AC6, REQ-007-AC1, AC2, AC7, AC8
func TestGamePausesForAnOfflinePlayerAndResumesWhenTheyReturn(t *testing.T) {
	tb, _, clock := newTable(t)
	subs := seat(t, tb, maya, arjun, sofia)
	must(t, tb.Start(ctx, maya))
	tb.Unsubscribe(subs[sofia.ID])
	clock.advance(DisconnectWait)
	v := tb.ViewFor(maya.ID)
	if v.State != StatePaused || *v.PausedBy != sofia.ID || v.PauseReason != PauseDisconnected {
		t.Fatalf("view %+v, want paused for Sofia", v)
	}
	wantCode(t, act(t, tb, maya, ActionRequest{Type: game.ActionDraw}), "game_paused")
	err := tb.Resume(ctx, maya)
	wantCode(t, err, "players_missing")
	if !strings.Contains(err.Error(), "Sofia") {
		t.Fatalf("message %q does not name Sofia", err)
	}
	tb.Subscribe(sofia.ID)
	wantCode(t, tb.Resume(ctx, arjun), "not_starter")
	must(t, tb.Resume(ctx, maya))
	if s := tb.ViewFor(maya.ID).State; s != StatePlaying {
		t.Fatalf("state %s after resume", s)
	}
}

// REQ-007-AC3, AC6: a pause keeps everything as it was.
func TestPauseKeepsEveryCardAndTheTurn(t *testing.T) {
	tb, _, _ := newTable(t)
	seat(t, tb, maya, arjun)
	must(t, tb.Start(ctx, maya))
	before := tb.ViewFor(arjun.ID)
	must(t, tb.Pause(ctx, arjun))
	must(t, tb.Resume(ctx, maya))
	after := tb.ViewFor(arjun.ID)
	if strings.Join(cardStrings(before.You.Hand), ",") != strings.Join(cardStrings(after.You.Hand), ",") ||
		before.Turn != after.Turn || before.Color != after.Color || before.Discard != after.Discard ||
		*before.DrawPile != *after.DrawPile || before.Direction != after.Direction {
		t.Fatalf("game changed across pause:\n%+v\n%+v", before, after)
	}
}

func cardStrings(cs []game.Card) []string {
	out := make([]string, len(cs))
	for i, c := range cs {
		out[i] = string(c)
	}
	return out
}

// REQ-002-AC6: leaving during a game pauses it and keeps the seat.
func TestLeavingPausesTheGameAndKeepsTheSeat(t *testing.T) {
	tb, _, _ := newTable(t)
	seat(t, tb, maya, arjun)
	must(t, tb.Start(ctx, maya))
	must(t, tb.Leave(ctx, arjun))
	v := tb.ViewFor(maya.ID)
	if v.State != StatePaused || v.PauseReason != PauseLeft || len(v.Players) != 2 {
		t.Fatalf("view %+v", v)
	}
}

// REQ-007-AC9
func TestGamePausedFor24HoursEndsWithoutAWinner(t *testing.T) {
	tb, st, clock := newTable(t)
	seat(t, tb, maya, arjun)
	must(t, tb.Start(ctx, maya))
	must(t, tb.Pause(ctx, arjun))
	clock.advance(PauseLimit)
	v := tb.ViewFor(0)
	if v.State != StateWaiting || v.Ended == nil || v.Ended.Reason != EndExpired {
		t.Fatalf("view %+v, want waiting after expiry", v)
	}
	if st.state != nil || len(st.finished) != 0 {
		t.Fatal("expired game was saved to the history or left as current")
	}
	must(t, tb.Join(ctx, sofia))
}

// REQ-007-AC11
func TestOnlyTheStarterEndsAPausedGame(t *testing.T) {
	tb, st, _ := newTable(t)
	seat(t, tb, maya, arjun)
	must(t, tb.Start(ctx, maya))
	wantCode(t, tb.End(ctx, maya), "game_paused")
	must(t, tb.Pause(ctx, arjun))
	wantCode(t, tb.End(ctx, arjun), "not_starter")
	must(t, tb.End(ctx, maya))
	v := tb.ViewFor(0)
	if v.State != StateWaiting || v.Ended.Reason != EndEnded || v.Ended.By != maya.ID || len(st.finished) != 0 {
		t.Fatalf("view %+v", v)
	}
}

// REQ-007-AC10, REQ-008-AC1: a restart brings the game back paused.
func TestGameComesBackPausedAfterAServerRestart(t *testing.T) {
	tb, st, clock := newTable(t)
	seat(t, tb, maya, arjun)
	must(t, tb.Start(ctx, maya))
	hand := tb.ViewFor(arjun.ID).You.Hand
	tb2, err := New(ctx, st, clock, rand.New(rand.NewPCG(3, 4)), game.DefaultSettings())
	must(t, err)
	tb2.Subscribe(maya.ID)
	tb2.Subscribe(arjun.ID)
	v := tb2.ViewFor(arjun.ID)
	if v.State != StatePaused || strings.Join(cardStrings(v.You.Hand), ",") != strings.Join(cardStrings(hand), ",") {
		t.Fatalf("after restart: %+v", v)
	}
	must(t, tb2.Resume(ctx, maya))
}

// REQ-002-AC2, AC3
func TestRefusedMoveChangesNothing(t *testing.T) {
	tb, _, _ := newTable(t)
	seat(t, tb, maya, arjun)
	must(t, tb.Start(ctx, maya))
	fix(tb, []game.Card{"red-1", "green-2", "blue-3"}, []game.Card{"red-4", "red-5"})
	wantCode(t, act(t, tb, arjun, ActionRequest{Type: game.ActionDraw}), "not_your_turn")
	err := act(t, tb, maya, ActionRequest{Type: game.ActionPlay, Card: "green-2"})
	wantCode(t, err, "illegal_move")
	if v := tb.ViewFor(maya.ID); len(v.You.Hand) != 3 || v.Discard != "red-7" {
		t.Fatalf("refused move changed the game: %+v", v)
	}
	// An action from an old version is refused (double click).
	old := version(tb)
	must(t, tb.Act(ctx, maya, ActionRequest{Type: game.ActionPlay, Card: "red-1", Version: old}))
	wantCode(t, tb.Act(ctx, maya, ActionRequest{Type: game.ActionPlay, Card: "blue-3", Version: old}), "stale_version")
}

// A connection change does not make a chosen move out of date.
func TestMoveStillCountsWhenSomeoneReconnects(t *testing.T) {
	tb, _, _ := newTable(t)
	seat(t, tb, maya, arjun)
	must(t, tb.Start(ctx, maya))
	fix(tb, []game.Card{"red-1", "blue-3"}, []game.Card{"red-4", "red-5"})
	v := version(tb)
	tb.Subscribe(arjun.ID) // a second tab
	must(t, tb.Act(ctx, maya, ActionRequest{Type: game.ActionPlay, Card: "red-1", Version: v}))
}

// DES-001, Failure handling: a move that cannot be saved is refused.
func TestMoveThatCannotBeSavedIsRefused(t *testing.T) {
	tb, st, _ := newTable(t)
	seat(t, tb, maya, arjun)
	must(t, tb.Start(ctx, maya))
	fix(tb, []game.Card{"red-1", "blue-3"}, []game.Card{"red-4", "red-5"})
	st.failSave = true
	wantCode(t, act(t, tb, maya, ActionRequest{Type: game.ActionPlay, Card: "red-1"}), "unavailable")
	if v := tb.ViewFor(maya.ID); len(v.You.Hand) != 2 {
		t.Fatalf("hand %v after failed save", v.You.Hand)
	}
}

// REQ-002-AC4: no view holds another player's cards.
func TestNobodySeesTheHandOfAnotherPlayer(t *testing.T) {
	tb, _, _ := newTable(t)
	subs := seat(t, tb, maya, arjun, sofia)
	must(t, tb.Start(ctx, maya))
	players := []Player{maya, arjun, sofia}
	for step := 0; step < 200; step++ {
		v := tb.ViewFor(0)
		if v.State != StatePlaying {
			break
		}
		for _, p := range players {
			checkHidden(t, tb, subs[p.ID], p.ID)
		}
		playSomething(t, tb, players)
	}
}

// checkHidden reads the latest view sent to a player and checks that its
// only cards are their own hand, the discard and a revealed hand.
func checkHidden(t *testing.T, tb *Table, sub *Subscription, id int64) {
	t.Helper()
	var data []byte
	select {
	case data = <-sub.C:
	default:
		return
	}
	var raw map[string]any
	must(t, json.Unmarshal(data, &raw))
	if _, ok := raw["game"]; ok {
		t.Fatal("view holds the whole game")
	}
	for _, p := range raw["players"].([]any) {
		pm := p.(map[string]any)
		if _, ok := pm["hand"]; ok {
			t.Fatalf("player %v's hand sent to %d", pm["id"], id)
		}
	}
	if r, ok := raw["revealed"].(map[string]any); ok && r != nil {
		la := raw["lastAction"].(map[string]any)
		if la["type"] != "challenge" || int64(la["player"].(float64)) != id {
			t.Fatalf("revealed hand sent to %d, who did not challenge", id)
		}
	}
	tb.mu.Lock()
	defer tb.mu.Unlock()
	if strings.Contains(string(data), "drawPile\":[") {
		t.Fatal("draw pile contents sent")
	}
}

// playSomething makes the player whose turn it is take a legal action.
func playSomething(t *testing.T, tb *Table, players []Player) {
	t.Helper()
	v := tb.ViewFor(players[0].ID)
	var p Player
	for _, q := range players {
		if q.ID == v.Turn {
			p = q
		}
	}
	pv := tb.ViewFor(p.ID)
	var a ActionRequest
	switch pv.WaitingFor {
	case game.PhaseColor:
		a = ActionRequest{Type: game.ActionChooseColor, Color: game.Green}
	case game.PhaseChallenge:
		a = ActionRequest{Type: game.ActionChallenge}
		if pv.LastCard {
			a = ActionRequest{Type: game.ActionAccept}
		}
	case game.PhaseDrawn:
		a = ActionRequest{Type: game.ActionPass}
	default:
		if len(pv.You.Playable) > 0 {
			c := pv.You.Playable[0]
			a = ActionRequest{Type: game.ActionPlay, Card: c}
			if c.IsWild() {
				a.Color = game.Blue
			}
		} else {
			a = ActionRequest{Type: game.ActionDraw}
		}
	}
	must(t, act(t, tb, p, a))
}

// REQ-002-AC5, REQ-006-AC1 to AC3: the game ends, results and times saved.
func TestFinishedGameSavesScoresAndTimes(t *testing.T) {
	tb, st, clock := newTable(t)
	seat(t, tb, maya, arjun)
	must(t, tb.Start(ctx, maya))
	fix(tb, []game.Card{"red-1", "red-2"}, []game.Card{"blue-4", "blue-5", "green-6"})
	clock.advance(2 * time.Minute)
	must(t, act(t, tb, maya, ActionRequest{Type: game.ActionCallUno}))
	must(t, act(t, tb, maya, ActionRequest{Type: game.ActionPlay, Card: "red-1"}))
	must(t, tb.Pause(ctx, arjun))
	clock.advance(time.Hour) // paused time does not count (REQ-006-AC5)
	must(t, tb.Resume(ctx, maya))
	must(t, act(t, tb, arjun, ActionRequest{Type: game.ActionDraw}))
	clock.advance(time.Minute)
	must(t, act(t, tb, maya, ActionRequest{Type: game.ActionPlay, Card: "red-2"}))

	if len(st.finished) != 1 {
		t.Fatalf("%d games saved", len(st.finished))
	}
	g := st.finished[0]
	if g.PlayedMs != 180000 {
		t.Errorf("played %d ms, want 180000", g.PlayedMs)
	}
	w, l := g.Results[0], g.Results[1]
	if !w.Won || *w.UnoMs != 120000 || *w.FinishMs != 180000 || w.Score != 4+5+6+9 {
		t.Errorf("winner %+v (uno %v, finish %v)", w, *w.UnoMs, *w.FinishMs)
	}
	if l.Won || l.UnoMs != nil || l.FinishMs != nil || l.CardsLeft != 4 || l.Score != 0 {
		t.Errorf("loser %+v", l)
	}
	if last := st.security[len(st.security)-1]; last != "game-finished "+maya.Name { // REQ-012-AC18
		t.Errorf("security log ends with %q", last)
	}
	v := tb.ViewFor(0)
	if v.State != StateWaiting || v.LastGame != 1 || v.Ended.Reason != EndWon || v.Ended.By != maya.ID {
		t.Fatalf("after the game: %+v", v)
	}
}

// REQ-006-AC6: the first time to UNO is kept.
func TestFirstTimeToUnoIsKept(t *testing.T) {
	tb, _, clock := newTable(t)
	seat(t, tb, maya, arjun)
	must(t, tb.Start(ctx, maya))
	fix(tb, []game.Card{"red-1", "red-2"}, []game.Card{"blue-4", "blue-5", "green-6"})
	clock.advance(time.Minute)
	must(t, act(t, tb, maya, ActionRequest{Type: game.ActionPlay, Card: "red-1"})) // forgets UNO
	must(t, act(t, tb, arjun, ActionRequest{Type: game.ActionCatch, Player: maya.ID}))
	clock.advance(time.Minute)
	tb.mu.Lock()
	defer tb.mu.Unlock()
	if u := tb.s.Seats[0].UnoMs; u == nil || *u != 60000 {
		t.Fatalf("uno time %v, want 60000", u)
	}
	if tb.s.LastAction.Type != "catch" || tb.s.LastAction.Target != maya.ID {
		t.Fatalf("last action %+v", tb.s.LastAction)
	}
}

// REQ-009-AC11: only the challenger sees the revealed hand; everyone sees
// the outcome.
func TestOnlyTheChallengerSeesTheRevealedHand(t *testing.T) {
	tb, _, _ := newTable(t)
	seat(t, tb, maya, arjun, sofia)
	must(t, tb.Start(ctx, maya))
	fix(tb, []game.Card{"wild-draw-4", "red-2", "blue-9"}, []game.Card{"blue-4", "blue-5"}, []game.Card{"green-1", "green-2"})
	must(t, act(t, tb, maya, ActionRequest{Type: game.ActionPlay, Card: "wild-draw-4", Color: game.Blue}))
	must(t, act(t, tb, arjun, ActionRequest{Type: game.ActionChallenge}))
	if v := tb.ViewFor(arjun.ID); v.Revealed == nil || v.Revealed.Player != maya.ID {
		t.Fatalf("challenger view: %+v", v.Revealed)
	}
	v := tb.ViewFor(sofia.ID)
	if v.Revealed != nil {
		t.Fatal("revealed hand sent to another player")
	}
	if la := v.LastAction; la.Type != "challenge" || la.Target != maya.ID || la.Guilty == nil || !*la.Guilty {
		t.Fatalf("last action %+v", la)
	}
}

func TestNamesAreListedInWords(t *testing.T) {
	for in, want := range map[string]string{"Ben": "Ben", "Ben,Sofia": "Ben and Sofia", "A,B,C": "A, B and C"} {
		if got := joinNames(strings.Split(in, ",")); got != want {
			t.Errorf("joinNames(%s) = %q, want %q", in, got, want)
		}
	}
}
