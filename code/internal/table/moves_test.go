package table

import (
	"sync"
	"testing"
	"time"

	"github.com/jigneshvasoya/uno-game/code/internal/game"
)

// DES-001, Actions: moves chosen from the same view, sent at the same moment.
func TestOnlyOneOfManyMovesAtOnceCounts(t *testing.T) {
	tb, _, _ := newTable(t)
	seat(t, tb, maya, arjun)
	must(t, tb.Start(ctx, maya))
	fix(tb, []game.Card{"red-1", "blue-3"}, []game.Card{"red-4", "red-5"})
	chosen := version(tb)
	const tries = 50
	errs := make([]error, tries)
	var wg sync.WaitGroup
	for i := range tries {
		wg.Add(1)
		go func() {
			defer wg.Done()
			errs[i] = tb.Act(ctx, maya, ActionRequest{Type: game.ActionDraw, Version: chosen})
		}()
	}
	wg.Wait()
	counted := 0
	for _, err := range errs {
		if err == nil {
			counted++
			continue
		}
		wantCode(t, err, "stale_version")
	}
	if n := len(tb.ViewFor(maya.ID).You.Hand); counted != 1 || n != 3 {
		t.Errorf("%d of %d draws counted and Maya holds %d cards, want 1 draw and 3 cards", counted, tries, n)
	}
}

func TestRequestsThatDoNotFitTheGameAreRefused(t *testing.T) {
	tb, _, _ := newTable(t)
	seat(t, tb, maya, arjun)
	draw := ActionRequest{Type: game.ActionDraw}
	t.Run("a move before the game starts", func(t *testing.T) { wantCode(t, act(t, tb, maya, draw), "not_in_game") })
	must(t, tb.Start(ctx, maya))
	for _, tc := range []struct {
		name string
		do   func() error
		code string
	}{
		{"a move by someone who is not in the game", func() error { return act(t, tb, sofia, draw) }, "not_in_game"},
		{"a move that does not say which view it was chosen from", func() error { return tb.Act(ctx, maya, draw) }, "invalid_request"},
		{"catching someone who is not in the game", func() error {
			return act(t, tb, maya, ActionRequest{Type: game.ActionCatch, Player: sofia.ID})
		}, "invalid_request"},
		{"an unknown action", func() error { return act(t, tb, maya, ActionRequest{Type: "shuffle"}) }, "invalid_request"},
		{"a pause by someone who is not in the game", func() error { return tb.Pause(ctx, sofia) }, "not_in_game"},
		{"resuming a game that is not paused", func() error { return tb.Resume(ctx, maya) }, "game_paused"},
		{"starting a game that has started", func() error { return tb.Start(ctx, maya) }, "game_started"},
	} {
		t.Run(tc.name, func(t *testing.T) { wantCode(t, tc.do(), tc.code) })
	}
	t.Run("pausing a paused game", func(t *testing.T) {
		must(t, tb.Pause(ctx, maya))
		wantCode(t, tb.Pause(ctx, arjun), "game_paused")
	})
}

// REQ-008-AC4: a player who has to answer a Wild Draw 4 is asked again after
// a refresh, and after a restart of the server.
func TestUnansweredChallengeIsAskedAgainAfterARefresh(t *testing.T) {
	tb, st, clock := newTable(t)
	subs := seat(t, tb, maya, arjun)
	must(t, tb.Start(ctx, maya))
	fix(tb, []game.Card{"wild-draw-4", "red-2", "blue-9"}, []game.Card{"blue-4", "blue-5"})
	must(t, act(t, tb, maya, ActionRequest{Type: game.ActionPlay, Card: "wild-draw-4", Color: game.Blue}))
	asked := func(tb *Table) {
		t.Helper()
		if v := tb.ViewFor(arjun.ID); v.WaitingFor != game.PhaseChallenge || v.Turn != arjun.ID {
			t.Errorf("waiting for %q from player %d, want Arjun's answer", v.WaitingFor, v.Turn)
		}
	}
	tb.Unsubscribe(subs[arjun.ID])
	tb.Subscribe(arjun.ID)
	asked(tb)

	tb2, err := New(ctx, st, clock, nil, game.DefaultSettings())
	must(t, err)
	tb2.Subscribe(maya.ID)
	tb2.Subscribe(arjun.ID)
	must(t, tb2.Resume(ctx, maya))
	asked(tb2)
}

// REQ-001-AC11: the order of joining counts, so a player who leaves and joins
// again goes to the end.
func TestPlayerWhoRejoinsGoesToTheEndOfTheList(t *testing.T) {
	tb, _, _ := newTable(t)
	seat(t, tb, maya, arjun)
	must(t, tb.Leave(ctx, maya))
	must(t, tb.Join(ctx, maya))
	v := tb.ViewFor(maya.ID)
	if v.Starter != arjun.ID || v.Players[0].ID != arjun.ID || v.Players[1].ID != maya.ID {
		t.Errorf("players %+v with starter %d, want Arjun first", v.Players, v.Starter)
	}
}

// DES-001, Failure handling: a last card whose result cannot be saved is
// refused, and can be played again.
func TestWinThatCannotBeSavedCanBePlayedAgain(t *testing.T) {
	tb, st, _ := newTable(t)
	seat(t, tb, maya, arjun)
	must(t, tb.Start(ctx, maya))
	fix(tb, []game.Card{"red-1"}, []game.Card{"blue-4", "blue-5"})
	win := ActionRequest{Type: game.ActionPlay, Card: "red-1"}
	st.failSave = true
	wantCode(t, act(t, tb, maya, win), "unavailable")
	if v := tb.ViewFor(maya.ID); v.State != StatePlaying || len(v.You.Hand) != 1 {
		t.Fatalf("after the failed save: %+v", v)
	}
	st.failSave = false
	must(t, act(t, tb, maya, win))
	if len(st.finished) != 1 {
		t.Errorf("%d games saved, want 1", len(st.finished))
	}
}

// REQ-006, REQ-007-AC10: the time played so far is saved with each move.
func TestTimePlayedIsKeptAfterAServerRestart(t *testing.T) {
	tb, st, clock := newTable(t)
	seat(t, tb, maya, arjun)
	must(t, tb.Start(ctx, maya))
	fix(tb, []game.Card{"red-1", "blue-3", "blue-4"}, []game.Card{"red-4", "red-5"})
	clock.advance(2 * time.Minute)
	must(t, act(t, tb, maya, ActionRequest{Type: game.ActionPlay, Card: "red-1"}))
	tb2, err := New(ctx, st, clock, nil, game.DefaultSettings())
	must(t, err)
	clock.advance(time.Hour) // nobody is back yet
	if ms := tb2.ViewFor(maya.ID).PlayedMs; ms != 120_000 {
		t.Errorf("played for %d ms, want 120000", ms)
	}
}
