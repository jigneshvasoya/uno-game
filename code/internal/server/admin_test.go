package server

import (
	"context"
	"fmt"
	"strings"
	"testing"
	"time"

	"github.com/jigneshvasoya/uno-game/code/internal/store"
)

// admin signs up a player, makes them an admin as the server command does,
// and opens the admin area.
func (b *browser) admin(name string) {
	b.t.Helper()
	b.play(name)
	b.ts.store.set(name, func(p *store.Player) { p.Admin = true })
	b.want(204, "POST", "/api/admin/session", map[string]string{"password": testPassword})
}

// user returns the path of an action on a user.
func (s *testServer) user(name, action string) string {
	p, err := s.store.PlayerByName(context.Background(), name)
	if err != nil {
		panic(name + ": " + err.Error())
	}
	return fmt.Sprintf("/api/admin/users/%d/%s", p.ID, action)
}

var adminRoutes = []string{
	"GET /users", "POST /users/1/accept", "POST /users/1/decline", "POST /users/1/block", "POST /users/1/unblock",
	"POST /users/1/reset-password", "GET /game", "POST /game/end", "GET /features", "PUT /features/sign-ups", "GET /activity", "GET /security",
}

// REQ-012-AC2, AC3: every admin route refuses everyone but an admin who has
// entered their password.
func TestAdminRequestsAreRefusedToEveryoneElse(t *testing.T) {
	ts := newGameServer(t)
	visitor, waiting, player, admin := newBrowser(t, ts), newBrowser(t, ts), newBrowser(t, ts), newBrowser(t, ts)
	waiting.want(201, "POST", "/api/players", login("Priya"))
	player.play("Arjun")
	admin.admin("Maya")
	admin.want(204, "DELETE", "/api/admin/session", nil)
	for _, r := range adminRoutes {
		method, path, _ := strings.Cut(r, " ")
		path = "/api/admin" + path
		visitor.wantCode(401, "no_session", method, path, nil)
		waiting.wantCode(403, "not_admin", method, path, nil)
		player.wantCode(403, "not_admin", method, path, nil)
		admin.wantCode(401, "admin_password_needed", method, path, nil)
	}
	body := map[string]string{"password": testPassword}
	visitor.wantCode(401, "no_session", "POST", "/api/admin/session", body)
	player.wantCode(403, "not_admin", "POST", "/api/admin/session", body)
	if len(ts.store.activity) != 0 {
		t.Errorf("refused requests left activity %v", ts.store.activity)
	}
	// An admin who loses the role is out at once.
	admin.want(204, "POST", "/api/admin/session", body)
	admin.want(200, "GET", "/api/admin/users", nil)
	ts.store.set("Maya", func(p *store.Player) { p.Admin = false })
	admin.wantCode(403, "not_admin", "GET", "/api/admin/users", nil)
}

// REQ-012-AC5: 30 minutes without use close the area.
func TestAdminAreaClosesAfter30MinutesWithoutUse(t *testing.T) {
	ts := newGameServer(t)
	b, other := newBrowser(t, ts), newBrowser(t, ts)
	b.admin("Maya")
	other.want(200, "POST", "/api/session", login("Maya"))
	other.wantCode(401, "admin_password_needed", "GET", "/api/admin/users", nil) // open on one device only
	for range 3 {
		ts.clock.advance(29 * time.Minute)
		b.want(200, "GET", "/api/admin/users", nil)
	}
	ts.clock.advance(30 * time.Minute)
	b.wantCode(401, "admin_password_needed", "GET", "/api/admin/users", nil)
	b.want(200, "GET", "/api/session", nil) // still signed in

	// REQ-012-AC17: 4 hours after it was opened it closes, also in use.
	b.want(204, "POST", "/api/admin/session", map[string]string{"password": testPassword})
	for range 11 {
		ts.clock.advance(20 * time.Minute)
		b.want(200, "GET", "/api/admin/users", nil)
	}
	ts.clock.advance(20 * time.Minute)
	b.wantCode(401, "admin_password_needed", "GET", "/api/admin/users", nil)
}

// REQ-012-AC4: the admin area has its own lock.
func TestWrongPasswordsLockTheAdminArea(t *testing.T) {
	ts := newGameServer(t)
	b, stranger := newBrowser(t, ts), newBrowser(t, ts)
	b.admin("Maya")
	wrong := map[string]string{"name": "Maya", "password": "wrong one"}
	for range lockAfter {
		stranger.wantCode(401, "wrong_password", "POST", "/api/session", wrong)
	}
	right := map[string]string{"password": testPassword}
	b.want(204, "POST", "/api/admin/session", right) // the sign-in form's lock does not count here
	for range lockAfter {
		b.wantCode(401, "wrong_password", "POST", "/api/admin/session", wrong)
	}
	b.wantCode(429, "too_many_attempts", "POST", "/api/admin/session", right)
	ts.clock.advance(lockFor)
	b.want(204, "POST", "/api/admin/session", right)
}

// REQ-012-AC6
func TestAdminSearchesTheUsers(t *testing.T) {
	ts := newGameServer(t)
	b := newBrowser(t, ts)
	b.admin("Maya")
	newBrowser(t, ts).want(201, "POST", "/api/players", login("Priya"))
	out := b.want(200, "GET", "/api/admin/users?search=pri", nil)
	users := out["users"].([]any)
	if len(users) != 1 || users[0].(map[string]any)["state"] != "waiting" || out["waiting"] != 1.0 || out["next"] != "" {
		t.Fatalf("users %v", out)
	}
	b.wantCode(400, "invalid_request", "GET", "/api/admin/users?after=x", nil)
	b.wantCode(400, "invalid_request", "GET", "/api/admin/activity?before=x", nil)
}

// REQ-012-AC7, AC8: a blocked player is out at once, on every device.
func TestBlockedPlayerIsOutAtOnceOnEveryDevice(t *testing.T) {
	ts := newTestServer(t, time.Minute)
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	maya, arjun := newBrowser(t, ts), newBrowser(t, ts)
	maya.admin("Maya")
	arjun.play("Arjun")
	next := arjun.events(ctx)
	if a := accountIn(t, next); a["name"] != "Arjun" {
		t.Fatalf("account %v", a)
	}
	maya.want(204, "POST", "/api/game/join", nil)
	arjun.want(204, "POST", "/api/game/join", nil)
	maya.want(204, "POST", "/api/game/start", nil)
	maya.want(204, "POST", ts.user("Arjun", "block"), nil)
	wantEnd(t, next)
	arjun.wantNoGame(401, "no_session")
	arjun.wantCode(403, "blocked", "POST", "/api/session", login("Arjun"))
	arjun.wantCode(401, "wrong_password", "POST", "/api/session", map[string]string{"name": "Arjun", "password": "wrong one"})
	if g := ts.table.ForAdmin(); g.State != "paused" || g.PausedBy != "Arjun" || g.PauseReason != "left" {
		t.Errorf("table %+v, want it paused as if Arjun left", g)
	}
	maya.wantCode(409, "already_changed", "POST", ts.user("Arjun", "block"), nil)
	maya.want(204, "POST", ts.user("Arjun", "unblock"), nil)
	arjun.want(200, "POST", "/api/session", login("Arjun"))
	arjun.want(204, "POST", "/api/game/join", nil) // the seat was kept
}

// REQ-012-AC9, REQ-004-AC6
func TestResetGivesATemporaryPasswordThatMustBeReplaced(t *testing.T) {
	ts := newTestServer(t, time.Minute)
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	maya, arjun := newBrowser(t, ts), newBrowser(t, ts)
	maya.admin("Maya")
	arjun.play("Arjun")
	next := arjun.events(ctx)
	accountIn(t, next)
	temporary, _ := maya.want(200, "POST", ts.user("Arjun", "reset-password"), nil)["password"].(string)
	if strings.Count(temporary, "-") != 3 {
		t.Fatalf("temporary password %q, want four words", temporary)
	}
	wantEnd(t, next)
	arjun.wantCode(401, "no_session", "GET", "/api/session", nil)
	arjun.wantCode(401, "wrong_password", "POST", "/api/session", login("Arjun"))
	if out := arjun.want(200, "POST", "/api/session", map[string]string{"name": "Arjun", "password": temporary}); out["mustChoosePassword"] != true {
		t.Fatalf("account %v", out)
	}
	arjun.wantNoGame(403, "must_choose_password")
	arjun.wantCode(400, "weak_password", "PUT", "/api/session/password", map[string]string{"current": temporary, "new": temporary})
	arjun.want(204, "PUT", "/api/session/password", map[string]string{"current": temporary, "new": testPassword})
	arjun.want(204, "POST", "/api/game/join", nil)
}

// REQ-012-AC10, AC3: admins are out of reach, and keep a longer password.
func TestAdminsCannotBeBlockedOrReset(t *testing.T) {
	ts := newGameServer(t)
	b := newBrowser(t, ts)
	b.admin("Maya")
	b.wantCode(403, "is_admin", "POST", ts.user("Maya", "block"), nil)
	b.wantCode(403, "is_admin", "POST", ts.user("Maya", "reset-password"), nil)
	b.wantCode(409, "already_changed", "POST", "/api/admin/users/999/accept", nil)
	b.wantCode(404, "not_found", "POST", "/api/admin/users/x/accept", nil)
	b.wantCode(400, "weak_password", "PUT", "/api/session/password", map[string]string{"current": testPassword, "new": "11 letters!"})
}

// REQ-012-AC11, AC12
func TestAdminSeesAndEndsTheGame(t *testing.T) {
	ts := newGameServer(t)
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	admin, maya, arjun := newBrowser(t, ts), newBrowser(t, ts), newBrowser(t, ts)
	admin.admin("Admin")
	maya.play("Maya")
	arjun.play("Arjun")
	maya.want(204, "POST", "/api/game/join", nil)
	arjun.want(204, "POST", "/api/game/join", nil)
	maya.want(204, "POST", "/api/game/start", nil)
	next := arjun.stream(ctx)
	g := admin.want(200, "GET", "/api/admin/game", nil)
	if g["state"] != "playing" || g["starter"] != "Maya" {
		t.Fatalf("game %v", g)
	}
	admin.wantCode(400, "invalid_request", "POST", "/api/admin/game/end", nil)
	end := map[string]any{"startedAt": g["startedAt"]}
	admin.want(204, "POST", "/api/admin/game/end", end)
	var v map[string]any
	for v = next(); v["ended"] == nil; v = next() {
	}
	if e := v["ended"].(map[string]any); e["reason"] != "admin" || e["by"] != 0.0 {
		t.Fatalf("ended %v", e)
	}
	admin.wantCode(409, "already_changed", "POST", "/api/admin/game/end", end)
	list := admin.want(200, "GET", "/api/admin/activity", nil)["activity"].([]any)
	if a := list[0].(map[string]any); len(list) != 1 || a["actor"] != "Admin" || a["action"] != "end-game" || a["target"] != "Maya" {
		t.Fatalf("activity %v", list)
	}
}

// REQ-013-AC1, AC2, AC5, AC6, AC7, AC10: switches work at once, on the
// server and on open pages.
func TestFeatureSwitchesWorkAtOnceOnOpenPages(t *testing.T) {
	ts := newTestServer(t, time.Minute)
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	admin, arjun, visitor, waiting := newBrowser(t, ts), newBrowser(t, ts), newBrowser(t, ts), newBrowser(t, ts)
	admin.admin("Maya")
	arjun.play("Arjun")
	waiting.want(201, "POST", "/api/players", login("Priya"))
	next := visitor.events(ctx)
	accountIn(t, next)
	flip := func(id string, on bool) {
		t.Helper()
		admin.want(204, "PUT", "/api/admin/features/"+id, map[string]any{"on": on})
		for {
			e, ok := next()
			if !ok {
				t.Fatal("the stream ended")
			}
			if e.name == "features" && e.data[id] == on {
				return
			}
		}
	}

	flip("sign-ups", false)
	newBrowser(t, ts).wantCode(403, "sign_ups_closed", "POST", "/api/players", login("Ben"))
	arjun.want(204, "DELETE", "/api/session", nil)
	arjun.want(200, "POST", "/api/session", login("Arjun")) // signing in still works
	flip("sign-ups", true)
	newBrowser(t, ts).want(201, "POST", "/api/players", login("Ben"))

	history := []string{"/api/games", "/api/games/1", "/api/players/1", "/api/ranking"}
	visitor.want(200, "GET", "/api/ranking", nil)
	flip("public-history", false)
	for _, path := range history {
		visitor.wantCode(401, "no_session", "GET", path, nil)
		waiting.wantCode(403, "not_accepted", "GET", path, nil)
	}
	arjun.want(200, "GET", "/api/ranking", nil)

	arjun.want(204, "POST", "/api/game/join", nil)
	arjun.want(204, "POST", "/api/game/theme", map[string]string{"theme": "neon-night"})
	flip("card-themes", false)
	arjun.wantCode(403, "feature_off", "POST", "/api/game/theme", map[string]string{"theme": "bold-pop"})
	if v := ts.table.ViewFor(0); v.Theme != "classic" {
		t.Errorf("theme %q", v.Theme)
	}

	out := admin.want(200, "GET", "/api/admin/features", nil)["features"].([]any)
	if f := out[1].(map[string]any); len(out) != 4 || f["id"] != "card-themes" || f["on"] != false || f["changedBy"] != "Maya" {
		t.Errorf("features %v", out)
	}
	admin.wantCode(404, "not_found", "PUT", "/api/admin/features/nope", map[string]any{"on": true})
	admin.wantCode(400, "invalid_request", "PUT", "/api/admin/features/sign-ups", map[string]any{})
}

// DES-006, Failure handling: a change that is not saved does not happen.
func TestAdminChangeThatIsNotSavedDoesNotHappen(t *testing.T) {
	ts := newGameServer(t)
	b := newBrowser(t, ts)
	b.admin("Maya")
	newBrowser(t, ts).want(201, "POST", "/api/players", login("Priya"))
	ts.store.broken = true
	b.wantCode(503, "unavailable", "POST", ts.user("Priya", "accept"), nil)
	b.wantCode(503, "unavailable", "PUT", "/api/admin/features/sign-ups", map[string]any{"on": false})
	newBrowser(t, ts).want(201, "POST", "/api/players", login("Ben")) // sign-ups are still open
}
