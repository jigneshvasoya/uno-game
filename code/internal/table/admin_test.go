package table

import (
	"context"
	"encoding/json"
	"strings"
	"testing"
	"time"

	"github.com/jigneshvasoya/uno-game/code/internal/feature"
	"github.com/jigneshvasoya/uno-game/code/internal/game"
)

// off is a Features with some features turned off.
type off map[string]bool

func (o off) On(id string) bool { return !o[id] }

// REQ-012-AC8: a blocked player goes off the waiting list, and pauses a game
// being played as if they left.
func TestBlockedPlayerLosesTheirPlaceOrPausesTheGame(t *testing.T) {
	tb, _, _ := newTable(t)
	seat(t, tb, maya, arjun, sofia)
	must(t, tb.Remove(ctx, maya.ID))
	if v := tb.ViewFor(arjun.ID); len(v.Players) != 2 || v.Starter != arjun.ID {
		t.Fatalf("after removing Maya: %+v", v)
	}
	must(t, tb.Remove(ctx, maya.ID)) // not at the table: nothing to do
	must(t, tb.Start(ctx, arjun))
	must(t, tb.Remove(ctx, sofia.ID))
	v := tb.ViewFor(arjun.ID)
	if v.State != StatePaused || v.PauseReason != PauseLeft || len(v.Players) != 2 {
		t.Fatalf("after removing Sofia from a game: %+v", v)
	}
	before := *version(tb)
	must(t, tb.Remove(ctx, arjun.ID)) // paused already
	if *version(tb) != before {
		t.Error("removing a player from a paused game changed it")
	}
}

// REQ-012-AC11, REQ-007-AC11
func TestAdminEndsAGameWithoutAWinner(t *testing.T) {
	for name, paused := range map[string]bool{"while it is being played": false, "while it is paused": true} {
		t.Run(name, func(t *testing.T) { adminEnds(t, paused) })
	}
}

func adminEnds(t *testing.T, paused bool) {
	t.Helper()
	tb, st, clock := newTable(t)
	wantCode(t, tb.AdminEnd(ctx, Player{ID: 9, Name: "Admin"}, time.Time{}), "already_changed") // no game
	seat(t, tb, maya, arjun)
	must(t, tb.Start(ctx, maya))
	if paused {
		must(t, tb.Pause(ctx, arjun))
	}
	g := tb.ForAdmin()
	wantCode(t, tb.AdminEnd(ctx, Player{ID: 9, Name: "Admin"}, g.StartedAt.Add(-time.Hour)), "already_changed")
	st.failSave = true
	wantCode(t, tb.AdminEnd(ctx, Player{ID: 9, Name: "Admin"}, *g.StartedAt), "unavailable")
	if tb.ViewFor(maya.ID).State == StateWaiting {
		t.Fatal("the game ended without being saved")
	}
	st.failSave = false
	must(t, tb.AdminEnd(ctx, Player{ID: 9, Name: "Admin"}, *g.StartedAt))
	v := tb.ViewFor(maya.ID)
	if v.State != StateWaiting || v.Ended == nil || v.Ended.Reason != EndAdmin || v.Ended.By != 0 || len(v.Players) != 0 {
		t.Fatalf("after the end: %+v", v)
	}
	if len(st.finished) != 0 || len(st.adminEnds) != 1 || st.adminEnds[0] != "Admin ended Maya's game" {
		t.Errorf("history %v, activity %v", st.finished, st.adminEnds)
	}
	clock.advance(PauseLimit) // the pause timer must be gone
	if v := tb.ViewFor(maya.ID); v.Ended.Reason != EndAdmin {
		t.Errorf("a day later: %+v", v.Ended)
	}
}

// REQ-012-AC11: the admin area sees who plays, never cards.
func TestAdminSeesThePlayersButNoCards(t *testing.T) {
	tb, _, clock := newTable(t)
	if g := tb.ForAdmin(); g.State != StateWaiting || g.StartedAt != nil || len(g.Players) != 0 {
		t.Fatalf("empty table: %+v", g)
	}
	subs := seat(t, tb, maya, arjun)
	must(t, tb.Start(ctx, maya))
	started := clock.Now()
	clock.advance(time.Minute)
	tb.Unsubscribe(subs[arjun.ID])
	must(t, tb.Pause(ctx, maya))
	g := tb.ForAdmin()
	if g.State != StatePaused || g.Starter != "Maya" || !g.StartedAt.Equal(started) || g.PausedBy != "Maya" ||
		g.PauseReason != PausePaused || !g.PausedAt.Equal(clock.Now()) ||
		len(g.Players) != 2 || !g.Players[0].Connected || g.Players[1].Connected {
		t.Fatalf("paused game: %+v", g)
	}
	data, _ := json.Marshal(g)
	for _, word := range []string{"hand", "red-", "blue-", "green-", "yellow-", "wild"} {
		if strings.Contains(string(data), word) {
			t.Errorf("the admin's view holds %q: %s", word, data)
		}
	}
}

// REQ-013-AC7: everyone sees Classic while card themes are off, and the
// table's own theme comes back.
func TestEveryoneSeesClassicCardsWhileThemesAreOff(t *testing.T) {
	tb, st, _ := newTable(t)
	flags := off{}
	tb.UseFeatures(flags)
	seat(t, tb, maya, arjun)
	must(t, tb.SetTheme(ctx, maya, "neon-night"))
	must(t, tb.Start(ctx, maya))
	fix(tb, []game.Card{"red-1", "red-2"}, []game.Card{"blue-4", "blue-5"})
	chosen := version(tb)
	flags[feature.CardThemes] = true
	tb.Refresh()
	if v := tb.ViewFor(arjun.ID); v.Theme != "classic" || v.ThemeHolder != nil {
		t.Fatalf("themes off: %q, holder %v", v.Theme, v.ThemeHolder)
	}
	wantCode(t, tb.SetTheme(ctx, maya, "bold-pop"), "feature_off")
	// A move chosen before the switch still counts.
	must(t, tb.Act(ctx, maya, ActionRequest{Type: game.ActionPlay, Card: "red-1", Version: chosen}))
	flags[feature.CardThemes] = false
	tb.Refresh()
	if v := tb.ViewFor(arjun.ID); v.Theme != "neon-night" || holderOf(t, tb, arjun.ID) != maya.ID {
		t.Fatalf("themes on again: %q", v.Theme)
	}
	flags[feature.CardThemes] = true
	fix(tb, []game.Card{"red-2"}, []game.Card{"blue-4", "blue-5"})
	must(t, act(t, tb, maya, ActionRequest{Type: game.ActionCallUno}))
	must(t, act(t, tb, maya, ActionRequest{Type: game.ActionPlay, Card: "red-2"}))
	if len(st.finished) != 1 || st.finished[0].Theme != "classic" {
		t.Errorf("finished games %+v, want one saved as classic", st.finished)
	}
	if st.themes[maya.ID] != "neon-night" {
		t.Errorf("Maya's remembered theme is %q", st.themes[maya.ID])
	}
}

// REQ-013-AC9: a game keeps the rule it started with, also after a restart.
func TestGameKeepsTheWildRuleItStartedWith(t *testing.T) {
	tb, st, clock := newTable(t)
	flags := off{feature.WildCancel: true}
	tb.UseFeatures(flags)
	seat(t, tb, maya, arjun)
	must(t, tb.Start(ctx, maya))
	flags[feature.WildCancel] = false
	tb2, err := New(ctx, st, clock, nil, game.DefaultSettings())
	must(t, err)
	for name, tb := range map[string]*Table{"changed mid-game": tb, "after a restart": tb2} {
		if !tb.s.Game.Settings.NoWildCancel {
			t.Errorf("%s: the running game took the new rule", name)
		}
	}
	must(t, tb.Pause(ctx, maya))
	must(t, tb.End(ctx, maya))
	must(t, tb.Join(ctx, maya))
	must(t, tb.Join(ctx, arjun))
	must(t, tb.Start(ctx, maya))
	if tb.s.Game.Settings.NoWildCancel {
		t.Error("the next game did not take the new rule")
	}
}

// REQ-013-AC11: while the public history is off, only accepted players learn
// who is at the table.
func TestVisitorsSeeNoNamesWhileTheHistoryIsPrivate(t *testing.T) {
	tb, _, _ := newTable(t)
	flags := off{}
	tb.UseFeatures(flags)
	seat(t, tb, maya, arjun)
	if v := tb.ViewFor(0); len(v.Players) != 2 || *v.PlayerCount != 2 {
		t.Fatalf("public history on: %+v", v)
	}
	visitor := tb.Subscribe(0)
	defer tb.Unsubscribe(visitor)
	<-visitor.C
	flags[feature.PublicHistory] = true
	tb.Refresh()
	for _, step := range []func(context.Context, Player) error{nil, tb.Start, tb.Pause} {
		if step != nil {
			must(t, step(ctx, maya))
		}
		data := string(<-visitor.C)
		if strings.Contains(data, maya.Name) || strings.Contains(data, arjun.Name) || !strings.Contains(data, `"playerCount":2`) {
			t.Errorf("a visitor gets %s", data)
		}
		if v := tb.ViewFor(sofia.ID); len(v.Players) != 2 || v.Players[0].Name != maya.Name {
			t.Errorf("an accepted player gets %+v", v.Players)
		}
	}
	if v := tb.ViewFor(maya.ID); v.PlayerCount != nil || len(v.Players) != 2 {
		t.Errorf("a seated player gets %+v", v)
	}
	must(t, tb.End(ctx, maya))
	if v := tb.ViewFor(0); v.Ended == nil || v.Ended.Reason == "" || v.Ended.By != 0 {
		t.Errorf("a visitor learns who ended the game: %+v", v.Ended)
	}
	if v := tb.ViewFor(sofia.ID); v.Ended == nil || v.Ended.By != maya.ID {
		t.Errorf("an accepted player gets %+v", v.Ended)
	}
}

// REQ-012-AC18: games are in the security log, with who started and ended
// them.
func TestGamesAreInTheSecurityLog(t *testing.T) {
	tb, st, _ := newTable(t)
	seat(t, tb, maya, arjun)
	must(t, tb.Start(ctx, maya))
	must(t, tb.Pause(ctx, arjun))
	must(t, tb.End(ctx, maya))
	seat(t, tb, arjun, maya)
	must(t, tb.Start(ctx, arjun))
	must(t, tb.AdminEnd(ctx, Player{ID: 9, Name: "Admin"}, *tb.ForAdmin().StartedAt))
	want := "game-started Maya, game-ended Maya, game-started Arjun, game-ended Admin"
	if got := strings.Join(st.security, ", "); got != want {
		t.Errorf("log %q, want %q", got, want)
	}
}
