package uat

import (
	"context"
	"testing"
)

// REQ-010: card themes, through the HTTP API with three players. Finishing a
// game is left to the unit and store tests (REQ-010-AC9, AC14), because the
// UAT ends its games before they finish.
func TestThemesAcceptance(t *testing.T) {
	base := baseURL(t)
	admin := newAdmin(t, base)
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	visitor := newPlayer(t, base, "visitor")
	visitor.open(ctx)
	first := visitor.until("a view", func(map[string]any) bool { return true })
	if first["state"] != "waiting" || count(first) != 0 {
		t.Skip("the table is in use; UAT needs an empty table")
	}
	// The starter gets a stream of their own, to drop it later.
	mayaCtx, mayaGone := context.WithCancel(ctx)
	defer mayaGone()
	maya := signUp(t, mayaCtx, admin, "Maya")
	arjun := signUp(t, ctx, admin, "Arjun")
	sofia := signUp(t, ctx, admin, "Sofia")
	id := func(p *player) float64 { return p.want(200, "GET", "/api/session", nil)["id"].(float64) }
	mayaID, arjunID := id(maya), id(arjun)
	theme := func(name string) func(map[string]any) bool {
		return func(v map[string]any) bool { return v["theme"] == name }
	}

	// REQ-010-AC4: a starter who never chose sees the default theme.
	maya.want(204, "POST", "/api/game/join", nil)
	arjun.want(204, "POST", "/api/game/join", nil)
	sofia.want(204, "POST", "/api/game/join", nil)
	v := sofia.until("three players", func(v map[string]any) bool { return count(v) == 3 })
	if v["theme"] != "classic" || v["themeHolder"] != mayaID {
		t.Fatalf("waiting: theme %v holder %v, want classic and Maya", v["theme"], v["themeHolder"])
	}

	// REQ-010-AC3: only the starter chooses while waiting.
	arjun.wantCode(403, "not_starter", "POST", "/api/game/theme", map[string]string{"theme": "neon-night"})
	maya.wantCode(400, "invalid_request", "POST", "/api/game/theme", map[string]string{"theme": "no-such-theme"})

	// REQ-010-AC2: the starter picks, and changes it again; everyone sees it.
	maya.want(204, "POST", "/api/game/theme", map[string]string{"theme": "neon-night"})
	maya.want(204, "POST", "/api/game/theme", map[string]string{"theme": "bold-pop"})
	arjun.until("Bold Pop while waiting", theme("bold-pop"))
	visitor.until("Bold Pop for a visitor", theme("bold-pop"))

	// REQ-010-AC6: the game starts with the chosen theme for everyone.
	maya.want(204, "POST", "/api/game/start", nil)
	v = sofia.until("the start in Bold Pop", func(v map[string]any) bool {
		return v["state"] == "playing" && v["theme"] == "bold-pop"
	})

	// REQ-010-AC8, AC13: the starter changes it mid-game; the game is unchanged.
	sofia.wantCode(403, "not_starter", "POST", "/api/game/theme", map[string]string{"theme": "retro-comic"})
	before := v
	maya.want(204, "POST", "/api/game/theme", map[string]string{"theme": "retro-comic"})
	after := sofia.until("Retro Comic mid-game", theme("retro-comic"))
	if after["turn"] != before["turn"] || after["discard"] != before["discard"] || after["state"] != "playing" {
		t.Fatalf("the game changed with the theme: before %v after %v", before, after)
	}
	// The move version is kept: an action chosen from the earlier view still counts.
	turn := before["turn"].(float64)
	mover := map[float64]*player{mayaID: maya, arjunID: arjun}[turn]
	if mover == nil {
		mover = sofia
	}
	if before["waitingFor"] == "play" {
		mover.want(204, "POST", "/api/game/actions", map[string]any{"type": "draw", "version": before["version"]})
	}

	// REQ-010-AC7: a refresh shows the same theme.
	again := newPlayer(t, base, sofia.name)
	again.c.Jar = sofia.c.Jar
	again.open(ctx)
	if r := again.until("a view after refresh", func(map[string]any) bool { return true }); r["theme"] != "retro-comic" {
		t.Fatalf("after a refresh: %v", r["theme"])
	}

	// REQ-010-AC15: with the starter gone, the next player in join order changes it.
	mayaGone()
	sofia.until("Arjun holding the theme", func(v map[string]any) bool { return v["themeHolder"] == arjunID })
	sofia.wantCode(403, "not_starter", "POST", "/api/game/theme", map[string]string{"theme": "neon-night"})
	arjun.want(204, "POST", "/api/game/theme", map[string]string{"theme": "neon-night"})
	sofia.until("Neon Night from Arjun", theme("neon-night"))

	// Clean up: pause and let Maya come back to end the game.
	arjun.want(204, "POST", "/api/game/pause", nil)
	maya.open(ctx)
	// REQ-010-AC7: resuming shows the latest theme.
	maya.until("Neon Night for Maya", theme("neon-night"))
	maya.want(204, "POST", "/api/game/end", nil)
	visitor.until("the end", func(v map[string]any) bool { return v["state"] == "waiting" && count(v) == 0 })
}
