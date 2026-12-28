package uat

import (
	"context"
	"encoding/json"
	"net/url"
	"os"
	"strings"
	"testing"
)

// REQ-012: the admin area, through the HTTP API. The 30 minutes without use
// (AC5) and the admin lock (AC4) are left to the server tests, because they
// need a clock and would lock the admin out. REQ-012-AC1 is how the admin of
// these tests was made.
func TestAdminAcceptance(t *testing.T) {
	base := baseURL(t)
	admin := newAdmin(t, base)
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	visitor := newPlayer(t, base, "visitor")
	visitor.open(ctx)
	if v := visitor.until("a view", func(map[string]any) bool { return true }); v["state"] != "waiting" || count(v) != 0 {
		t.Skip("the table is in use; UAT needs an empty table")
	}
	maya, arjun := signUp(t, ctx, admin, "Maya"), signUp(t, ctx, admin, "Arjun")

	// REQ-012-AC2: only admins.
	for _, path := range []string{"/users", "/game", "/features", "/activity"} {
		visitor.wantCode(401, "no_session", "GET", "/api/admin"+path, nil)
		maya.wantCode(403, "not_admin", "GET", "/api/admin"+path, nil)
	}
	maya.wantCode(403, "not_admin", "POST", arjun.user("block"), nil)
	// REQ-012-AC3: only after entering the password, on each device.
	tablet := newPlayer(t, base, admin.name)
	tablet.want(200, "POST", "/api/session", login(admin.name, os.Getenv("UAT_ADMIN_PASSWORD")))
	tablet.wantCode(401, "admin_password_needed", "GET", "/api/admin/users", nil)

	// REQ-012-AC6: users, with a search.
	users := admin.want(200, "GET", "/api/admin/users?search="+url.QueryEscape(strings.ToLower(arjun.name)), nil)["users"].([]any)
	if len(users) != 1 || users[0].(map[string]any)["name"] != arjun.name || users[0].(map[string]any)["createdAt"] == nil {
		t.Fatalf("search: %v", users)
	}
	// REQ-012-AC10: admins are out of reach.
	admin.wantCode(403, "is_admin", "POST", admin.user("block"), nil)
	admin.wantCode(403, "is_admin", "POST", admin.user("reset-password"), nil)

	// REQ-012-AC7, AC8: a blocked player is out, and the game pauses.
	maya.want(204, "POST", "/api/game/join", nil)
	arjun.want(204, "POST", "/api/game/join", nil)
	maya.want(204, "POST", "/api/game/start", nil)
	unblock := arjun.user("unblock")
	admin.want(204, "POST", arjun.user("block"), nil)
	arjun.ended()
	arjun.wantCode(401, "no_session", "POST", "/api/game/join", nil)
	arjun.wantCode(403, "blocked", "POST", "/api/session", login(arjun.name, password))
	if v := maya.until("the pause", func(v map[string]any) bool { return v["state"] == "paused" }); v["pauseReason"] != "left" {
		t.Fatalf("after blocking: %v", v)
	}
	admin.want(204, "POST", unblock, nil)
	arjun.want(200, "POST", "/api/session", login(arjun.name, password))

	// REQ-012-AC11: the game without cards, and ending it.
	g := admin.want(200, "GET", "/api/admin/game", nil)
	data, _ := json.Marshal(g)
	if g["state"] != "paused" || g["starter"] != maya.name || g["pausedBy"] != arjun.name || strings.Contains(string(data), "hand") {
		t.Fatalf("current game: %s", data)
	}
	admin.want(204, "POST", "/api/admin/game/end", map[string]any{"startedAt": g["startedAt"]})
	v := maya.until("the end", func(v map[string]any) bool { return v["ended"] != nil })
	if e := v["ended"].(map[string]any); e["reason"] != "admin" {
		t.Fatalf("ended: %v", e)
	}
	admin.wantCode(409, "already_changed", "POST", "/api/admin/game/end", map[string]any{"startedAt": g["startedAt"]})

	// REQ-012-AC12: all of it is in the activity, newest first.
	want := []string{"end-game " + maya.name, "unblock " + arjun.name, "block " + arjun.name}
	for i, a := range admin.want(200, "GET", "/api/admin/activity", nil)["activity"].([]any)[:len(want)] {
		a := a.(map[string]any)
		if got := a["action"].(string) + " " + a["target"].(string); got != want[i] || a["actor"] != admin.name || a["at"] == nil {
			t.Errorf("activity %d: %v, want %s", i, a, want[i])
		}
	}
}

// REQ-013: feature flags, through the HTTP API. Values kept over a restart
// (AC3) and the default (AC4) are left to the feature and store tests, and
// the rules of a game with Wild cancelling off (AC8, AC9) to the game and
// table tests.
func TestFeaturesAcceptance(t *testing.T) {
	base := baseURL(t)
	admin := newAdmin(t, base)
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	flip := func(id string, on bool) {
		t.Helper()
		admin.want(204, "PUT", "/api/admin/features/"+id, map[string]any{"on": on})
	}
	// REQ-013-AC1: every feature with its state.
	list := admin.want(200, "GET", "/api/admin/features", nil)["features"].([]any)
	if len(list) != 4 {
		t.Fatalf("features: %v", list)
	}
	for _, f := range list {
		f := f.(map[string]any)
		if f["name"] == "" || f["description"] == "" || f["on"] != true {
			t.Skipf("UAT needs every feature on: %v", f)
		}
	}
	t.Cleanup(func() {
		for _, id := range []string{"sign-ups", "card-themes", "public-history"} {
			flip(id, true)
		}
	})
	maya := signUp(t, ctx, admin, "Maya")
	visitor := newPlayer(t, base, "visitor")
	visitor.open(ctx)
	visitor.next("the features", visitor.features)

	// REQ-013-AC2, AC6: sign-ups closed at once, on open pages too.
	flip("sign-ups", false)
	if f := visitor.next("the change", visitor.features); f["sign-ups"] != false {
		t.Fatalf("features event: %v", f)
	}
	visitor.wantCode(403, "sign_ups_closed", "POST", "/api/players", login(unique("New"), password))
	again := newPlayer(t, base, maya.name)
	again.want(200, "POST", "/api/session", login(maya.name, password))

	// REQ-013-AC10: the history for accepted players only.
	visitor.want(200, "GET", "/api/games", nil)
	flip("public-history", false)
	visitor.wantCode(401, "no_session", "GET", "/api/games", nil)
	visitor.wantCode(401, "no_session", "GET", "/api/ranking", nil)
	maya.want(200, "GET", "/api/games", nil)

	// REQ-013-AC5, AC7: themes off, refused by the server.
	if v := visitor.until("a view", func(map[string]any) bool { return true }); v["state"] != "waiting" || count(v) != 0 {
		t.Skip("the table is in use; UAT needs an empty table")
	}
	maya.want(204, "POST", "/api/game/join", nil)
	// REQ-013-AC11: a visitor sees that someone is at the table, not who.
	if v := visitor.until("Maya's seat", func(v map[string]any) bool { return v["playerCount"] == 1.0 }); count(v) != 0 {
		t.Errorf("a visitor gets names while the history is not public: %v", v["players"])
	}
	maya.want(204, "POST", "/api/game/theme", map[string]string{"theme": "bold-pop"})
	visitor.until("Bold Pop", func(v map[string]any) bool { return v["theme"] == "bold-pop" })
	flip("card-themes", false)
	visitor.until("Classic", func(v map[string]any) bool { return v["theme"] == "classic" })
	maya.wantCode(403, "feature_off", "POST", "/api/game/theme", map[string]string{"theme": "neon-night"})
	flip("card-themes", true)
	visitor.until("Bold Pop again", func(v map[string]any) bool { return v["theme"] == "bold-pop" })
	maya.want(204, "POST", "/api/game/leave", nil)
}
