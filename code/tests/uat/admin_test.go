package uat

import (
	"encoding/json"
	"net/url"
	"os"
	"strings"
	"testing"
)

// REQ-012: the admin area, through the HTTP API. The 30 minutes without use
// (AC5), the 4 hours (AC17), the 90 days of the security log (AC19) and the
// admin lock (AC4) are left to the server tests, because they
// need a clock and would lock the admin out. REQ-012-AC1 is how the admin of
// these tests was made.
func TestAdminManagesUsersAndTheGame(t *testing.T) {
	s := newScenario(t)
	admin := s.admin()
	visitor := s.needEmptyTable()
	maya, arjun := s.signUp(admin, "Maya"), s.signUp(admin, "Arjun")

	s.step("visitors and players get nothing from the admin area (REQ-012-AC2)", func() {
		for _, path := range []string{"/users", "/game", "/features", "/activity", "/security"} {
			visitor.wantCode(401, "no_session", "GET", "/api/admin"+path, nil)
			maya.wantCode(403, "not_admin", "GET", "/api/admin"+path, nil)
		}
		maya.wantCode(403, "not_admin", "POST", arjun.user("block"), nil)
	})
	s.step("an admin enters their password again on each device (REQ-012-AC3)", func() {
		tablet := s.player(admin.name)
		tablet.want(200, "POST", "/api/session", login(admin.name, os.Getenv("UAT_ADMIN_PASSWORD")))
		tablet.wantCode(401, "admin_password_needed", "GET", "/api/admin/users", nil)
	})
	s.step("an admin finds a user by name (REQ-012-AC6)", func() {
		users := admin.want(200, "GET", "/api/admin/users?search="+url.QueryEscape(strings.ToLower(arjun.name)), nil)["users"].([]any)
		if len(users) != 1 || users[0].(map[string]any)["name"] != arjun.name || users[0].(map[string]any)["createdAt"] == nil {
			s.t.Fatalf("search: %v", users)
		}
	})
	s.step("an admin cannot be blocked or reset (REQ-012-AC10)", func() {
		admin.wantCode(403, "is_admin", "POST", admin.user("block"), nil)
		admin.wantCode(403, "is_admin", "POST", admin.user("reset-password"), nil)
	})
	s.step("a player blocked while waiting is taken off the table (REQ-012-AC8)", func() {
		maya.want(204, "POST", "/api/game/join", nil)
		arjun.want(204, "POST", "/api/game/join", nil)
		maya.until("Arjun at the table", func(v map[string]any) bool { return count(v) == 2 })
		unblock := arjun.user("unblock")
		admin.want(204, "POST", arjun.user("block"), nil)
		maya.until("Arjun gone", func(v map[string]any) bool { return count(v) == 1 })
		admin.want(204, "POST", unblock, nil)
		arjun.want(200, "POST", "/api/session", login(arjun.name, password))
		arjun.open()
		arjun.want(204, "POST", "/api/game/join", nil)
	})
	unblock := arjun.user("unblock")
	s.step("a blocked player is signed out at once and cannot sign in (REQ-012-AC7)", func() {
		maya.want(204, "POST", "/api/game/start", nil)
		admin.want(204, "POST", arjun.user("block"), nil)
		arjun.ended()
		arjun.wantCode(401, "no_session", "POST", "/api/game/join", nil)
		arjun.wantCode(403, "blocked", "POST", "/api/session", login(arjun.name, password))
	})
	s.step("blocking a player pauses their game as if they had left (REQ-012-AC8)", func() {
		if v := maya.until("the pause", is("state", "paused")); v["pauseReason"] != "left" {
			s.t.Fatalf("after blocking: %v", v)
		}
	})
	s.step("an unblocked player can sign in again (REQ-012-AC7)", func() {
		admin.want(204, "POST", unblock, nil)
		arjun.want(200, "POST", "/api/session", login(arjun.name, password))
	})
	var startedAt any
	s.step("an admin sees who is playing, but no cards (REQ-012-AC11)", func() {
		g := admin.want(200, "GET", "/api/admin/game", nil)
		data, _ := json.Marshal(g)
		if g["state"] != "paused" || g["starter"] != maya.name || g["pausedBy"] != arjun.name || strings.Contains(string(data), "hand") {
			s.t.Fatalf("current game: %s", data)
		}
		startedAt = g["startedAt"]
	})
	s.step("an admin ends the game, and the players are told (REQ-012-AC11)", func() {
		end := map[string]any{"startedAt": startedAt}
		admin.want(204, "POST", "/api/admin/game/end", end)
		v := maya.until("the end", func(v map[string]any) bool { return v["ended"] != nil })
		if e := v["ended"].(map[string]any); e["reason"] != "admin" {
			s.t.Fatalf("ended: %v", e)
		}
		admin.wantCode(409, "already_changed", "POST", "/api/admin/game/end", end)
	})
	s.step("the activity page lists all of it, newest first (REQ-012-AC12)", func() {
		want := []string{"end-game " + maya.name, "unblock " + arjun.name, "block " + arjun.name}
		for i, a := range admin.want(200, "GET", "/api/admin/activity", nil)["activity"].([]any)[:len(want)] {
			a := a.(map[string]any)
			if got := a["action"].(string) + " " + a["target"].(string); got != want[i] || a["actor"] != admin.name || a["at"] == nil {
				s.t.Errorf("activity %d: %v, want %s", i, a, want[i])
			}
		}
	})
	s.step("the security page lists who came in, from where, and the games (REQ-012-AC18)", func() {
		seen := map[string]bool{}
		for _, e := range admin.want(200, "GET", "/api/admin/security", nil)["events"].([]any) {
			e := e.(map[string]any)
			event := e["event"].(string)
			seen[event+" "+e["name"].(string)] = true
			if game := strings.HasPrefix(event, "game-"); e["at"] == nil || (e["address"] == "") != game {
				s.t.Errorf("entry: %v", e)
			}
		}
		for _, want := range []string{"sign-up " + maya.name, "sign-in " + arjun.name, "sign-in " + admin.name, "game-started " + maya.name, "game-ended " + admin.name} {
			if !seen[want] {
				s.t.Errorf("no entry %q in %v", want, seen)
			}
		}
	})
}

// REQ-013: feature flags, through the HTTP API. Values kept over a restart
// (AC3) and the default (AC4) are left to the feature and store tests, and
// the rules of a game with Wild cancelling off (AC8, AC9) to the game and
// table tests.
func TestAdminSwitchesFeatures(t *testing.T) {
	s := newScenario(t)
	admin := s.admin()
	list := admin.want(200, "GET", "/api/admin/features", nil)["features"].([]any)
	for _, f := range list {
		if f := f.(map[string]any); f["on"] != true {
			t.Skipf("UAT needs every feature on: %v", f)
		}
	}
	visitor := s.needEmptyTable()
	flip := func(id string, on bool) {
		admin.want(204, "PUT", "/api/admin/features/"+id, map[string]any{"on": on})
	}
	t.Cleanup(func() {
		for _, id := range []string{"sign-ups", "card-themes", "public-history"} {
			flip(id, true)
		}
	})
	maya := s.signUp(admin, "Maya")
	visitor.next("the features", visitor.features)

	s.step("an admin sees every feature, what it does and whether it is on (REQ-013-AC1)", func() {
		if len(list) != 4 {
			s.t.Fatalf("features: %v", list)
		}
		for _, f := range list {
			if f := f.(map[string]any); f["name"] == "" || f["description"] == "" {
				s.t.Errorf("feature %v", f)
			}
		}
	})
	s.step("closing sign-ups reaches open pages at once (REQ-013-AC2)", func() {
		flip("sign-ups", false)
		if f := visitor.next("the change", visitor.features); f["sign-ups"] != false {
			s.t.Fatalf("features event: %v", f)
		}
	})
	s.step("nobody signs up while sign-ups are closed, but players sign in (REQ-013-AC6)", func() {
		visitor.wantCode(403, "sign_ups_closed", "POST", "/api/players", login(unique("New"), password))
		s.player(maya.name).want(200, "POST", "/api/session", login(maya.name, password))
	})
	s.step("only accepted players see the history while it is private (REQ-013-AC10)", func() {
		visitor.want(200, "GET", "/api/games", nil)
		flip("public-history", false)
		for _, path := range []string{"/api/games", "/api/ranking", maya.page()} {
			visitor.wantCode(401, "no_session", "GET", path, nil)
			maya.want(200, "GET", path, nil)
		}
	})
	s.step("a visitor then sees how many people are at the table, not who (REQ-013-AC11)", func() {
		maya.want(204, "POST", "/api/game/join", nil)
		if v := visitor.until("Maya's seat", is("playerCount", 1.0)); count(v) != 0 {
			s.t.Errorf("a visitor gets names while the history is not public: %v", v["players"])
		}
	})
	s.step("turning themes off shows the Classic cards and refuses a choice (REQ-013-AC5, AC7)", func() {
		maya.want(204, "POST", "/api/game/theme", map[string]string{"theme": "bold-pop"})
		visitor.until("Bold Pop", is("theme", "bold-pop"))
		flip("card-themes", false)
		visitor.until("Classic", is("theme", "classic"))
		maya.wantCode(403, "feature_off", "POST", "/api/game/theme", map[string]string{"theme": "neon-night"})
	})
	s.step("turning themes on again brings the chosen theme back (REQ-013-AC7)", func() {
		flip("card-themes", true)
		visitor.until("Bold Pop again", is("theme", "bold-pop"))
	})
	maya.want(204, "POST", "/api/game/leave", nil)
}
