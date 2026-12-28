package store

import (
	"context"
	"errors"
	"testing"
	"time"
)

// openClean opens the test database and empties its tables.
func openClean(t *testing.T) *Store {
	t.Helper()
	s, err := Open(context.Background(), testURL(t))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(s.Close)
	if _, err := s.pool.Exec(context.Background(),
		`TRUNCATE results, games, sessions, players, current_game, feature_flags, admin_activity, security_log RESTART IDENTITY`); err != nil {
		t.Fatal(err)
	}
	return s
}

func ms(v int64) *int64 { return &v }

func TestSignInsLastUntilSignOutOrExpiry(t *testing.T) {
	s := openClean(t)
	ctx := context.Background()
	p, err := s.CreatePlayer(ctx, "Maya", "hash")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := s.CreatePlayer(ctx, "MAYA", "x"); !errors.Is(err, ErrNameTaken) {
		t.Fatalf("duplicate name: %v", err)
	}
	if got, err := s.PlayerByName(ctx, "maya"); err != nil || got.ID != p.ID {
		t.Fatalf("PlayerByName = %+v, %v", got, err)
	}
	if _, err := s.PlayerByName(ctx, "Ben"); !errors.Is(err, ErrNotFound) {
		t.Fatalf("unknown name: %v", err)
	}
	now := time.Now()
	if err := s.CreateSession(ctx, "tok", p, now.Add(time.Hour)); err != nil {
		t.Fatal(err)
	}
	if got, err := s.SessionByToken(ctx, "tok", now); err != nil || got.Player.Name != "Maya" || !got.AdminUntil.IsZero() {
		t.Fatalf("SessionByToken = %+v, %v", got, err)
	}
	if _, err := s.SessionByToken(ctx, "tok", now.Add(2*time.Hour)); !errors.Is(err, ErrNotFound) {
		t.Fatalf("expired session: %v", err)
	}
	if err := s.DeleteSession(ctx, "tok", now); err != nil {
		t.Fatal(err)
	}
	if _, err := s.SessionByToken(ctx, "tok", now); !errors.Is(err, ErrNotFound) {
		t.Fatalf("deleted session: %v", err)
	}
}

func TestRunningGameIsSavedAndCleared(t *testing.T) {
	s := openClean(t)
	ctx := context.Background()
	if _, _, ok, err := s.LoadCurrent(ctx); ok || err != nil {
		t.Fatalf("empty: ok %v, %v", ok, err)
	}
	for v := int64(1); v <= 2; v++ {
		if err := s.SaveCurrent(ctx, v, []byte(`{"state":"playing"}`)); err != nil {
			t.Fatal(err)
		}
	}
	v, data, ok, err := s.LoadCurrent(ctx)
	if !ok || err != nil || v != 2 || string(data) != `{"state": "playing"}` {
		t.Fatalf("LoadCurrent = %d %s %v %v", v, data, ok, err)
	}
	if err := s.ClearCurrent(ctx); err != nil {
		t.Fatal(err)
	}
	if _, _, ok, _ := s.LoadCurrent(ctx); ok {
		t.Fatal("still saved after clear")
	}
}

// REQ-003-AC1, AC2, REQ-005-AC1 to AC4, REQ-006-AC3, AC4
func TestFinishedGamesFillTheHistoryAndRanking(t *testing.T) {
	s := openClean(t)
	ctx := context.Background()
	ids := map[string]int64{}
	for _, n := range []string{"Maya", "Arjun", "Sofia", "Ben"} {
		p, err := s.CreatePlayer(ctx, n, "h")
		if err != nil {
			t.Fatal(err)
		}
		if err := s.Accept(ctx, p.ID, "Admin"); err != nil {
			t.Fatal(err)
		}
		ids[n] = p.ID
	}
	start := time.Date(2026, 12, 15, 20, 0, 0, 0, time.UTC)
	add := func(winner string, losers ...string) int64 {
		g := FinishedGame{StartedAt: start, EndedAt: start.Add(10 * time.Minute), PlayedMs: 600000}
		g.Results = append(g.Results, Result{PlayerID: ids[winner], Won: true, Score: 50, UnoMs: ms(500000), FinishMs: ms(600000)})
		for i, l := range losers {
			g.Results = append(g.Results, Result{PlayerID: ids[l], CardsLeft: i + 2})
		}
		if err := s.SaveCurrent(ctx, 9, []byte(`{}`)); err != nil {
			t.Fatal(err)
		}
		id, err := s.FinishGame(ctx, g)
		if err != nil {
			t.Fatal(err)
		}
		if _, _, ok, _ := s.LoadCurrent(ctx); ok {
			t.Fatal("current game not cleared by FinishGame")
		}
		return id
	}
	// Maya 2 of 2, Arjun 2 of 3, Sofia 0 of 3, Ben 0 of 1.
	add("Maya", "Arjun", "Sofia")
	add("Arjun", "Sofia")
	add("Maya", "Ben")
	last := add("Arjun", "Sofia")

	games, more, err := s.Games(ctx, 0, 3)
	if err != nil || !more || len(games) != 3 || games[0].ID != last || games[0].Winner.Name != "Arjun" || games[0].Players != 2 {
		t.Fatalf("Games = %+v more %v err %v", games, more, err)
	}
	older, more, _ := s.Games(ctx, games[2].ID, 3)
	if more || len(older) != 1 {
		t.Fatalf("older games %+v more %v", older, more)
	}

	g, err := s.Game(ctx, 1)
	if err != nil || len(g.Results) != 3 || g.Results[0].Player.Name != "Maya" || g.Results[1].Player.Name != "Arjun" {
		t.Fatalf("Game = %+v, %v", g, err)
	}
	if g.Results[2].UnoMs != nil || g.Results[2].FinishMs != nil {
		t.Fatal("unreached times are not null")
	}
	if _, err := s.Game(ctx, 99); !errors.Is(err, ErrNotFound) {
		t.Fatalf("missing game: %v", err)
	}

	r, err := s.Ranking(ctx)
	if err != nil {
		t.Fatal(err)
	}
	want := []struct {
		name string
		rank int
	}{{"Maya", 1}, {"Arjun", 2}, {"Ben", 3}, {"Sofia", 3}}
	for i, w := range want {
		if r[i].Name != w.name || r[i].Rank != w.rank {
			t.Fatalf("ranking %+v, want %v", r, want)
		}
	}

	p, err := s.PlayerSummary(ctx, ids["Arjun"])
	if err != nil || p.Played != 3 || p.Won != 2 || p.TotalScore != 100 || *p.Rank != 2 || len(p.Games) != 3 || *p.BestFinishMs != 600000 {
		t.Fatalf("PlayerSummary = %+v, %v", p, err)
	}
	newbie, _ := s.CreatePlayer(ctx, "New", "h")
	// REQ-011-AC7: a waiting player's name is private.
	if _, err := s.PlayerSummary(ctx, newbie.ID); !errors.Is(err, ErrNotFound) {
		t.Fatalf("waiting player's page: %v", err)
	}
	if err := s.Accept(ctx, newbie.ID, "Maya"); err != nil {
		t.Fatal(err)
	}
	if p, err := s.PlayerSummary(ctx, newbie.ID); err != nil || p.Rank != nil || p.Played != 0 {
		t.Fatalf("new player summary %+v, %v", p, err)
	}
}

// REQ-005-AC4: equal wins are ordered by share, then share the rank.
func TestEqualWinsAreRankedByShareOfGamesWon(t *testing.T) {
	got := Rank([]RankedPlayer{
		{Name: "d", Won: 1, Played: 4},
		{Name: "b", Won: 2, Played: 4},
		{Name: "c", Won: 1, Played: 2},
		{Name: "a", Won: 2, Played: 4},
		{Name: "e", Won: 0, Played: 3},
	})
	want := []struct {
		name string
		rank int
	}{{"a", 1}, {"b", 1}, {"c", 3}, {"d", 4}, {"e", 5}}
	for i, w := range want {
		if got[i].Name != w.name || got[i].Rank != w.rank {
			t.Fatalf("Rank = %+v", got)
		}
	}
}

// REQ-003-AC4
func TestHistoryIsStillThereAfterAServerRestart(t *testing.T) {
	s := openClean(t)
	ctx := context.Background()
	if id, err := s.LastGameID(ctx); id != 0 || err != nil {
		t.Fatalf("before the first game: %d, %v", id, err)
	}
	maya, arjun := signUp(t, s, "Maya"), signUp(t, s, "Arjun")
	end := time.Now()
	id, err := s.FinishGame(ctx, FinishedGame{StartedAt: end.Add(-time.Minute), EndedAt: end, PlayedMs: 60000,
		Results: []Result{{PlayerID: maya.ID, Won: true, Score: 7}, {PlayerID: arjun.ID, CardsLeft: 1}}})
	mustDo(t, err)
	s.Close()

	s, err = Open(ctx, testURL(t))
	mustDo(t, err)
	defer s.Close()
	if last, err := s.LastGameID(ctx); last != id || err != nil {
		t.Errorf("newest game %d, %v, want %d", last, err, id)
	}
	if g, err := s.Game(ctx, id); err != nil || len(g.Results) != 2 || g.Results[0].Player.Name != "Maya" || g.Results[0].Score != 7 {
		t.Errorf("the game after the restart: %+v, %v", g, err)
	}
}
