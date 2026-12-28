package uat

import "testing"

// REQ-001, REQ-002 and REQ-007: three players and a visitor, from joining to
// ending the game early. A game played to its end is in finished_test.go.
func TestGameFromJoiningToEnding(t *testing.T) {
	s := newScenario(t)
	admin := s.admin()
	visitor := s.needEmptyTable()
	maya, arjun, sofia, late := s.signUp(admin, "Maya"), s.signUp(admin, "Arjun"), s.signUp(admin, "Sofia"), s.signUp(admin, "Late")
	newest := func() any {
		if games := visitor.want(200, "GET", "/api/games", nil)["games"].([]any); len(games) > 0 {
			return games[0].(map[string]any)["id"]
		}
		return nil
	}
	lastGame := newest()

	s.step("one player alone cannot start (REQ-001-AC7)", func() {
		maya.want(204, "POST", "/api/game/join", nil)
		maya.wantCode(409, "not_enough_players", "POST", "/api/game/start", nil)
	})
	s.step("a waiting player sees others join without refreshing (REQ-001-AC1, AC2)", func() {
		arjun.want(204, "POST", "/api/game/join", nil)
		sofia.want(204, "POST", "/api/game/join", nil)
		maya.until("three players", func(v map[string]any) bool { return count(v) == 3 })
	})
	var v map[string]any
	s.step("only the player who joined first can start (REQ-001-AC6)", func() {
		arjun.wantCode(403, "not_starter", "POST", "/api/game/start", nil)
		maya.want(204, "POST", "/api/game/start", nil)
		v = arjun.until("the game start", is("state", "playing"))
	})
	s.step("nobody new joins a game that has started (REQ-001-AC3)", func() {
		late.wantCode(409, "game_started", "POST", "/api/game/join", nil)
	})
	s.step("a second game cannot be started beside it (REQ-001-AC5)", func() {
		maya.wantCode(409, "game_started", "POST", "/api/game/start", nil)
	})
	s.step("a returning player keeps their place (REQ-001-AC4)", func() {
		arjun.want(204, "POST", "/api/game/join", nil)
		again := s.player(arjun.name)
		again.c.Jar = arjun.c.Jar
		again.open()
		defer again.close()
		if r := again.until("the game", is("state", "playing")); count(r) != 3 || r["you"] == nil {
			s.t.Fatalf("after coming back: %v", r)
		}
	})
	s.step("a player sees their own cards and nobody else's (REQ-002-AC4)", func() {
		wantOnlyOwnCards(s.t, v)
		if you := v["you"].(map[string]any); len(you["hand"].([]any)) < 7 {
			s.t.Fatalf("Arjun's hand: %v", you["hand"])
		}
	})

	turn := v["turn"].(float64)
	var mover, notTurn *player
	for _, p := range []*player{maya, arjun, sofia} {
		if p.id() == turn {
			mover = p
		} else {
			notTurn = p
		}
	}
	draw := map[string]any{"type": "draw", "version": v["version"]}
	s.step("a player cannot move out of turn (REQ-002-AC2)", func() {
		notTurn.wantCode(409, "not_your_turn", "POST", "/api/game/actions", draw)
	})
	s.step("any player can pause, and everyone sees it (REQ-007-AC1, AC6)", func() {
		sofia.want(204, "POST", "/api/game/pause", nil)
		for _, p := range []*player{maya, arjun, sofia} {
			p.until("the pause", is("state", "paused"))
		}
	})
	s.step("nobody can move while the game is paused (REQ-007-AC2)", func() {
		mover.wantCode(409, "game_paused", "POST", "/api/game/actions", draw)
	})
	s.step("nobody new joins a paused game (REQ-007-AC5)", func() {
		late.wantCode(409, "game_started", "POST", "/api/game/join", nil)
	})
	s.step("the game waits for a missing player, by name (REQ-007-AC8)", func() {
		arjun.close()
		maya.until("Arjun going offline", func(v map[string]any) bool { return !connected(v, arjun.name) })
		if out := maya.want(409, "POST", "/api/game/resume", nil); out["error"] != "players_missing" || out["message"] != "Waiting for "+arjun.name+" to come back." {
			s.t.Fatalf("resuming without Arjun: %v", out)
		}
		arjun.open()
		maya.until("Arjun coming back", func(v map[string]any) bool { return connected(v, arjun.name) })
	})
	s.step("only the player who started the game can resume it (REQ-007-AC7)", func() {
		sofia.wantCode(403, "not_starter", "POST", "/api/game/resume", nil)
		maya.want(204, "POST", "/api/game/resume", nil)
	})
	s.step("a resumed game is exactly as it was (REQ-007-AC3)", func() {
		wantSameGame(s.t, v, arjun.until("the resume", is("state", "playing")))
	})
	s.step("leaving pauses the game and keeps the place (REQ-002-AC6)", func() {
		arjun.want(204, "POST", "/api/game/leave", nil)
		p := maya.until("Arjun leaving", func(v map[string]any) bool { return v["pauseReason"] == "left" })
		if p["state"] != "paused" || count(p) != 3 {
			s.t.Fatalf("after leaving: %v", p)
		}
	})
	s.step("a paused game survives everyone closing their browser (REQ-007-AC4)", func() {
		for _, p := range []*player{maya, arjun, sofia} {
			p.close()
		}
		for _, p := range []*player{maya, arjun, sofia} {
			p.open()
		}
		maya.until("everyone back", func(v map[string]any) bool { return connected(v, arjun.name) && connected(v, sofia.name) })
		maya.want(204, "POST", "/api/game/resume", nil)
		wantSameGame(s.t, v, arjun.until("the resume", is("state", "playing")))
		maya.want(204, "POST", "/api/game/pause", nil)
	})
	s.step("only the player who started the game can end it, without a winner (REQ-007-AC11)", func() {
		sofia.wantCode(403, "not_starter", "POST", "/api/game/end", nil)
		maya.want(204, "POST", "/api/game/end", nil)
		end := visitor.until("the end", func(v map[string]any) bool { return v["state"] == "waiting" && v["ended"] != nil })
		if e, _ := end["ended"].(map[string]any); e == nil || e["reason"] != "ended" {
			s.t.Fatalf("ended: %v", end)
		}
	})
	s.step("a game without a winner is not in the history (REQ-003-AC5)", func() {
		if id := newest(); id != lastGame {
			s.t.Fatalf("game %v was added to the history", id)
		}
	})
	s.step("the next game can be joined (REQ-001-AC9)", func() {
		late.want(204, "POST", "/api/game/join", nil)
		late.want(204, "POST", "/api/game/leave", nil)
	})
}

// REQ-001-AC8, with 11 people who join at the same moment.
func TestTableSeatsAtMostTenPlayers(t *testing.T) {
	s := newScenario(t)
	admin := s.admin()
	visitor := s.needEmptyTable()
	var people []*player
	for range 11 {
		people = append(people, s.signUp(admin, "Guest"))
	}
	byID := map[float64]*player{}
	for _, p := range people {
		byID[p.id()] = p
	}

	s.step("the eleventh person is told that the game is full (REQ-001-AC8)", func() {
		codes := atOnce(len(people), func(i int) (int, map[string]any) { return people[i].call("POST", "/api/game/join", nil) })
		if codes[""] != 10 || codes["game_full"] != 1 {
			s.t.Fatalf("answers to 11 people joining: %v, want 10 seats and one game_full", codes)
		}
	})
	var starter *player
	s.step("ten players can start, each with at least 7 cards (REQ-001-AC6, REQ-009-AC1)", func() {
		full := visitor.until("ten players", func(v map[string]any) bool { return count(v) == 10 })
		starter = byID[full["players"].([]any)[0].(map[string]any)["id"].(float64)]
		starter.want(204, "POST", "/api/game/start", nil)
		v := starter.until("the game start", is("state", "playing"))
		for _, p := range v["players"].([]any) {
			if n := p.(map[string]any)["cards"].(float64); n < 7 {
				s.t.Errorf("a player was dealt %v cards", n)
			}
		}
	})
	starter.want(204, "POST", "/api/game/pause", nil)
	starter.want(204, "POST", "/api/game/end", nil)
}
