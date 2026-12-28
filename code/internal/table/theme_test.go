package table

import (
	"testing"
	"time"

	"github.com/jigneshvasoya/uno-game/code/internal/game"
)

func holderOf(t *testing.T, tb *Table, viewer int64) int64 {
	t.Helper()
	v := tb.ViewFor(viewer)
	if v.ThemeHolder == nil {
		return 0
	}
	return *v.ThemeHolder
}

// REQ-010-AC2, AC3, AC4
func TestOnlyTheStarterPicksTheThemeWhileWaiting(t *testing.T) {
	tb, st, _ := newTable(t)
	if v := tb.ViewFor(0); v.Theme != "classic" {
		t.Fatalf("empty table theme %q, want classic", v.Theme)
	}
	seat(t, tb, maya, arjun)
	if v := tb.ViewFor(arjun.ID); v.Theme != "classic" || holderOf(t, tb, arjun.ID) != maya.ID {
		t.Fatalf("theme %q holder %d, want classic and Maya", v.Theme, holderOf(t, tb, arjun.ID))
	}
	wantCode(t, tb.SetTheme(ctx, arjun, "neon-night"), "not_starter")
	wantCode(t, tb.SetTheme(ctx, sofia, "neon-night"), "not_in_game")
	wantCode(t, tb.SetTheme(ctx, maya, "../secret"), "invalid_request")
	must(t, tb.SetTheme(ctx, maya, "neon-night"))
	must(t, tb.SetTheme(ctx, maya, "bold-pop")) // any number of times
	if v := tb.ViewFor(arjun.ID); v.Theme != "bold-pop" {
		t.Fatalf("Arjun sees %q, want bold-pop", v.Theme)
	}
	if v := tb.ViewFor(0); v.Theme != "bold-pop" {
		t.Fatalf("a visitor sees %q, want bold-pop", v.Theme)
	}
	if st.themes[maya.ID] != "bold-pop" {
		t.Fatalf("Maya's pick saved as %q", st.themes[maya.ID])
	}
	// The same theme again changes nothing.
	before := *version(tb)
	must(t, tb.SetTheme(ctx, maya, "bold-pop"))
	if *version(tb) != before {
		t.Fatal("picking the theme in use made a new version")
	}
}

// REQ-010-AC5, AC12
func TestStarterGetsTheirLastThemeBack(t *testing.T) {
	tb, st, _ := newTable(t)
	st.themes = map[int64]string{maya.ID: "retro-comic", arjun.ID: "neon-night", sofia.ID: "gone-theme"}
	seat(t, tb, maya, arjun)
	if v := tb.ViewFor(maya.ID); v.Theme != "retro-comic" {
		t.Fatalf("Maya starts with %q, want her last pick retro-comic", v.Theme)
	}
	must(t, tb.Leave(ctx, maya))
	if v := tb.ViewFor(arjun.ID); v.Theme != "neon-night" || holderOf(t, tb, arjun.ID) != arjun.ID {
		t.Fatalf("after Maya left: theme %q holder %d", v.Theme, holderOf(t, tb, arjun.ID))
	}
	must(t, tb.Leave(ctx, arjun))
	seat(t, tb, sofia)
	if v := tb.ViewFor(sofia.ID); v.Theme != "classic" {
		t.Fatalf("an unknown remembered theme gave %q, want classic", v.Theme)
	}
	// A player who joins later does not change the theme.
	must(t, tb.SetTheme(ctx, sofia, "bold-pop"))
	seat(t, tb, maya)
	if v := tb.ViewFor(maya.ID); v.Theme != "bold-pop" {
		t.Fatalf("theme %q after Maya joined second", v.Theme)
	}
}

// REQ-010-AC6, AC7, AC8, AC13, AC14
func TestThemeChangesMidGameWithoutChangingTheGame(t *testing.T) {
	tb, st, clock := newTable(t)
	subs := seat(t, tb, maya, arjun, sofia)
	must(t, tb.SetTheme(ctx, maya, "bold-pop"))
	must(t, tb.Start(ctx, maya))
	fix(tb, []game.Card{"red-1", "red-2", "red-3"}, []game.Card{"blue-4", "blue-5"}, []game.Card{"green-6", "green-7"})
	for _, p := range []Player{maya, arjun, sofia} {
		if v := tb.ViewFor(p.ID); v.Theme != "bold-pop" {
			t.Fatalf("%s sees %q after the start", p.Name, v.Theme)
		}
	}
	clock.advance(time.Minute)
	chosen := version(tb) // Maya chooses her move from this view
	before := tb.ViewFor(maya.ID)
	wantCode(t, tb.SetTheme(ctx, arjun, "neon-night"), "not_starter")
	must(t, tb.SetTheme(ctx, maya, "neon-night"))
	after := tb.ViewFor(maya.ID)
	if after.Theme != "neon-night" || after.Turn != before.Turn || after.Discard != before.Discard ||
		len(after.You.Hand) != len(before.You.Hand) || after.PlayedMs != before.PlayedMs ||
		after.LastAction != before.LastAction {
		t.Fatalf("the game changed with the theme: before %+v after %+v", before, after)
	}
	// The move chosen before the change is still accepted.
	must(t, tb.Act(ctx, maya, ActionRequest{Type: game.ActionPlay, Card: "red-1", Version: chosen}))

	// Saved with the game: a restart shows the latest theme (AC7, AC14).
	tb2, err := New(ctx, st, clock, nil, game.DefaultSettings())
	must(t, err)
	if v := tb2.ViewFor(arjun.ID); v.Theme != "neon-night" {
		t.Fatalf("after a restart the theme is %q", v.Theme)
	}

	// Paused: still the holder's to change.
	must(t, tb.Pause(ctx, arjun))
	must(t, tb.SetTheme(ctx, maya, "retro-comic"))
	must(t, tb.Resume(ctx, maya))
	_ = subs

	// The finished game keeps the latest theme (AC14, AC9).
	fix(tb, []game.Card{"red-2"}, []game.Card{"blue-4", "blue-5"}, []game.Card{"green-6", "green-7"})
	must(t, act(t, tb, maya, ActionRequest{Type: game.ActionCallUno}))
	must(t, act(t, tb, maya, ActionRequest{Type: game.ActionPlay, Card: "red-2"}))
	if len(st.finished) != 1 || st.finished[0].Theme != "retro-comic" {
		t.Fatalf("finished games %+v, want one with retro-comic", st.finished)
	}
	if v := tb.ViewFor(0); v.Theme != "classic" {
		t.Fatalf("the empty table after the game has %q, want classic", v.Theme)
	}
}

// REQ-010-AC15
func TestNextPlayerPicksTheThemeWhenTheStarterIsGone(t *testing.T) {
	tb, _, _ := newTable(t)
	subs := seat(t, tb, maya, arjun, sofia)
	must(t, tb.Start(ctx, maya))
	must(t, tb.Leave(ctx, maya)) // pauses; Maya keeps her seat
	tb.Unsubscribe(subs[maya.ID])
	if h := holderOf(t, tb, sofia.ID); h != arjun.ID {
		t.Fatalf("holder %d with Maya gone, want Arjun", h)
	}
	wantCode(t, tb.SetTheme(ctx, maya, "neon-night"), "not_starter")
	wantCode(t, tb.SetTheme(ctx, sofia, "neon-night"), "not_starter")
	must(t, tb.SetTheme(ctx, arjun, "neon-night"))
	tb.Unsubscribe(subs[arjun.ID])
	if h := holderOf(t, tb, sofia.ID); h != sofia.ID {
		t.Fatalf("holder %d with Maya and Arjun gone, want Sofia", h)
	}
	subs[maya.ID] = tb.Subscribe(maya.ID)
	if h := holderOf(t, tb, sofia.ID); h != maya.ID {
		t.Fatalf("holder %d with Maya back, want Maya", h)
	}
	if v := tb.ViewFor(maya.ID); v.Theme != "neon-night" {
		t.Fatalf("Maya came back to %q", v.Theme)
	}
}

// REQ-010-AC12: an unknown theme in a saved game shows as classic.
func TestRemovedThemeInASavedGameShowsAsClassic(t *testing.T) {
	tb, st, clock := newTable(t)
	seat(t, tb, maya, arjun)
	must(t, tb.Start(ctx, maya))
	tb.mu.Lock()
	n := tb.s.clone()
	n.Theme = "removed-theme"
	must(t, tb.commit(ctx, n))
	tb.mu.Unlock()
	tb2, err := New(ctx, st, clock, nil, game.DefaultSettings())
	must(t, err)
	if v := tb2.ViewFor(maya.ID); v.Theme != "classic" {
		t.Fatalf("theme %q, want classic", v.Theme)
	}
}
