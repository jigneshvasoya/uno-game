package store

import (
	"context"
	"testing"
	"time"
)

// REQ-010-AC5, AC9, AC12, AC14: a player's last pick, and each game's theme.
func TestPickedThemesAreRememberedForPlayersAndGames(t *testing.T) {
	s := openClean(t)
	ctx := context.Background()
	maya, err := s.CreatePlayer(ctx, "Maya", "h")
	if err != nil {
		t.Fatal(err)
	}
	arjun, err := s.CreatePlayer(ctx, "Arjun", "h")
	if err != nil {
		t.Fatal(err)
	}
	if th, err := s.PlayerTheme(ctx, maya.ID); err != nil || th != "classic" {
		t.Fatalf("never picked: %q %v, want classic", th, err)
	}
	if err := s.SetPlayerTheme(ctx, maya.ID, "neon-night"); err != nil {
		t.Fatal(err)
	}
	if th, _ := s.PlayerTheme(ctx, maya.ID); th != "neon-night" {
		t.Fatalf("after a pick: %q", th)
	}
	if err := s.SetPlayerTheme(ctx, arjun.ID, "removed-theme"); err != nil {
		t.Fatal(err)
	}
	if th, _ := s.PlayerTheme(ctx, arjun.ID); th != "classic" {
		t.Fatalf("an unknown pick gives %q, want classic", th)
	}
	if th, err := s.PlayerTheme(ctx, 9999); err != nil || th != "classic" {
		t.Fatalf("no such player: %q %v", th, err)
	}

	start := time.Date(2026, 12, 16, 20, 0, 0, 0, time.UTC)
	add := func(theme string) int64 {
		id, err := s.FinishGame(ctx, FinishedGame{StartedAt: start, EndedAt: start.Add(time.Minute), PlayedMs: 60000,
			Theme: theme, Results: []Result{{PlayerID: maya.ID, Won: true, Score: 1}, {PlayerID: arjun.ID, CardsLeft: 1}}})
		if err != nil {
			t.Fatal(err)
		}
		return id
	}
	bold, none := add("bold-pop"), add("")
	if g, err := s.Game(ctx, bold); err != nil || g.Theme != "bold-pop" {
		t.Fatalf("Game(%d) theme %q err %v", bold, g.Theme, err)
	}
	if g, _ := s.Game(ctx, none); g.Theme != "classic" {
		t.Fatalf("a game saved without a theme has %q, want classic", g.Theme)
	}
	// A game stored before the migration has the column default.
	var def string
	if err := s.pool.QueryRow(ctx, `INSERT INTO games (started_at, ended_at, played_ms) VALUES ($1, $1, 0)
		RETURNING theme`, start).Scan(&def); err != nil || def != "classic" {
		t.Fatalf("column default %q err %v", def, err)
	}
	if _, err := s.pool.Exec(ctx, `UPDATE games SET theme = 'removed-theme' WHERE id = $1`, none); err != nil {
		t.Fatal(err)
	}
	games, _, err := s.Games(ctx, 0, 10)
	if err != nil || len(games) != 2 || games[0].Theme != "classic" || games[1].Theme != "bold-pop" {
		t.Fatalf("Games = %+v err %v", games, err)
	}
}
