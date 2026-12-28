package uat

import "testing"

// REQ-010: card themes, through the HTTP API with three players. The theme of
// a finished game (REQ-010-AC9, AC14) is in finished_test.go.
func TestStarterChoosesTheCardTheme(t *testing.T) {
	s := newScenario(t)
	admin := s.admin()
	visitor := s.needEmptyTable()
	maya, arjun, sofia := s.signUp(admin, "Maya"), s.signUp(admin, "Arjun"), s.signUp(admin, "Sofia")
	mayaID, arjunID := maya.id(), arjun.id()
	pick := func(name string) map[string]string { return map[string]string{"theme": name} }

	s.step("a starter who never chose gets the Classic cards (REQ-010-AC4)", func() {
		for _, p := range []*player{maya, arjun, sofia} {
			p.want(204, "POST", "/api/game/join", nil)
		}
		v := sofia.until("three players", func(v map[string]any) bool { return count(v) == 3 })
		if v["theme"] != "classic" || v["themeHolder"] != mayaID {
			s.t.Fatalf("waiting: theme %v holder %v, want classic and Maya", v["theme"], v["themeHolder"])
		}
	})
	s.step("nobody else can choose the theme while waiting (REQ-010-AC3)", func() {
		arjun.wantCode(403, "not_starter", "POST", "/api/game/theme", pick("neon-night"))
	})
	s.step("a theme that does not exist is refused", func() {
		maya.wantCode(400, "invalid_request", "POST", "/api/game/theme", pick("no-such-theme"))
	})
	s.step("everyone sees the starter's choice, also when it changes again (REQ-010-AC2)", func() {
		maya.want(204, "POST", "/api/game/theme", pick("neon-night"))
		maya.want(204, "POST", "/api/game/theme", pick("bold-pop"))
		arjun.until("Bold Pop while waiting", is("theme", "bold-pop"))
		visitor.until("Bold Pop for a visitor", is("theme", "bold-pop"))
	})
	var before map[string]any
	s.step("the game starts with the chosen theme (REQ-010-AC6)", func() {
		maya.want(204, "POST", "/api/game/start", nil)
		before = sofia.until("the start in Bold Pop", func(v map[string]any) bool {
			return v["state"] == "playing" && v["theme"] == "bold-pop"
		})
	})
	s.step("nobody else can change the theme during the game (REQ-010-AC13)", func() {
		sofia.wantCode(403, "not_starter", "POST", "/api/game/theme", pick("retro-comic"))
	})
	s.step("changing the theme leaves the game as it was (REQ-010-AC8)", func() {
		maya.want(204, "POST", "/api/game/theme", pick("retro-comic"))
		after := sofia.until("Retro Comic mid-game", is("theme", "retro-comic"))
		wantSameGame(s.t, before, after)
		if after["state"] != "playing" {
			s.t.Fatalf("the game is %v", after["state"])
		}
	})
	s.step("a move chosen before the theme changed still counts (REQ-010-AC8)", func() {
		mover := map[any]*player{mayaID: maya, arjunID: arjun, sofia.id(): sofia}[before["turn"]]
		move := map[string]any{"type": "draw", "version": before["version"]}
		if before["waitingFor"] == "color" { // a Wild was turned up to start
			move = map[string]any{"type": "choose-color", "color": "red", "version": before["version"]}
		}
		mover.want(204, "POST", "/api/game/actions", move)
	})
	s.step("a refresh shows the same theme (REQ-010-AC7)", func() {
		again := s.player(sofia.name)
		again.c.Jar = sofia.c.Jar
		again.open()
		defer again.close()
		if r := again.until("a view after refresh", anyView); r["theme"] != "retro-comic" {
			s.t.Fatalf("after a refresh: %v", r["theme"])
		}
	})
	s.step("when the starter is gone, only the next player can change the theme (REQ-010-AC15)", func() {
		maya.close()
		sofia.until("Arjun holding the theme", is("themeHolder", arjunID))
		sofia.wantCode(403, "not_starter", "POST", "/api/game/theme", pick("neon-night"))
		arjun.want(204, "POST", "/api/game/theme", pick("neon-night"))
		sofia.until("Neon Night from Arjun", is("theme", "neon-night"))
	})
	s.step("a player who comes back sees the latest theme (REQ-010-AC7, AC14)", func() {
		arjun.want(204, "POST", "/api/game/pause", nil)
		maya.open()
		if v := maya.until("a view after coming back", anyView); v["theme"] != "neon-night" {
			s.t.Fatalf("Maya came back to %v", v["theme"])
		}
	})
	maya.want(204, "POST", "/api/game/end", nil)
	visitor.until("the end", func(v map[string]any) bool { return v["state"] == "waiting" && count(v) == 0 })
}
