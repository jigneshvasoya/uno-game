package server

import (
	"context"
	"net/http"
	"net/http/httptest"
	"net/url"
	"testing"
	"time"

	"github.com/gin-gonic/gin"
	"golang.org/x/crypto/bcrypt"

	"github.com/jigneshvasoya/uno-game/code/internal/password"
	"github.com/jigneshvasoya/uno-game/code/internal/store"
)

func (b *browser) wantCode(status int, code, method, path string, body any) {
	b.t.Helper()
	if out := b.want(status, method, path, body); out["error"] != code {
		b.t.Fatalf("%s %s gave %v, want %s", method, path, out, code)
	}
}

// accountIn waits for the stream's account event, which comes first.
func accountIn(t *testing.T, next func() (event, bool)) map[string]any {
	t.Helper()
	e, ok := next()
	if !ok || e.name != "account" {
		t.Fatalf("the stream began with %+v, want the account", e)
	}
	return e.data
}

// wantEnd waits for the server to end the stream.
func wantEnd(t *testing.T, next func() (event, bool)) {
	t.Helper()
	for {
		if _, ok := next(); !ok {
			return
		}
	}
}

// Every signed-in route, with a body that passes the first checks.
var gameRoutes = []string{"join", "leave", "start", "pause", "resume", "end", "actions", "theme"}

func (b *browser) wantNoGame(status int, code string) {
	b.t.Helper()
	for _, r := range gameRoutes {
		b.wantCode(status, code, "POST", "/api/game/"+r, nil)
	}
}

// REQ-011-AC1, AC2, AC4, AC7: a new player waits, and gets in without
// refreshing.
func TestNewPlayerWaitsUntilAnAdminAcceptsThem(t *testing.T) {
	ts := newTestServer(t, time.Minute) // so that only the change ends the stream
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	maya, priya := newBrowser(t, ts), newBrowser(t, ts)
	maya.admin("Maya")
	out := priya.want(201, "POST", "/api/players", login("Priya"))
	if out["state"] != "waiting" || out["admin"] != false || out["mustChoosePassword"] != false {
		t.Fatalf("new account %v", out)
	}
	next := priya.events(ctx)
	if a := accountIn(t, next); a["state"] != "waiting" {
		t.Fatalf("account event %v", a)
	}
	if e, _ := next(); e.name != "features" || e.data["sign-ups"] != true || e.data["card-themes"] != true || e.data["public-history"] != true {
		t.Fatalf("second event %+v, want the features", e)
	}
	if e, _ := next(); e.name != "view" || e.data["you"] != nil {
		t.Fatalf("third event %+v, want a visitor's view", e)
	}
	priya.wantNoGame(403, "not_accepted")
	maya.want(204, "POST", ts.user("Priya", "accept"), nil)
	wantEnd(t, next)
	if a := accountIn(t, priya.events(ctx)); a["state"] != "accepted" {
		t.Fatalf("account after accepting %v", a)
	}
	priya.want(204, "POST", "/api/game/join", nil)
}

// REQ-011-AC5
func TestDeclinedSignUpIsDeletedAndItsNameIsFree(t *testing.T) {
	ts := newTestServer(t, time.Minute)
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	maya, ben := newBrowser(t, ts), newBrowser(t, ts)
	maya.admin("Maya")
	ben.want(201, "POST", "/api/players", login("Ben"))
	next := ben.events(ctx)
	accountIn(t, next)
	maya.want(204, "POST", ts.user("Ben", "decline"), nil)
	wantEnd(t, next)
	if a := accountIn(t, ben.events(ctx)); a != nil {
		t.Fatalf("account after declining %v, want null", a)
	}
	ben.wantCode(401, "no_session", "GET", "/api/session", nil)
	ben.wantCode(404, "unknown_name", "POST", "/api/session", login("Ben"))
	ben.want(201, "POST", "/api/players", login("Ben")) // the name is free
}

// REQ-004-AC9, AC10: an existing player signs in with their PIN once, and
// chooses a password before anything else.
func TestPinSignInMustChooseAPasswordFirst(t *testing.T) {
	ts := newGameServer(t)
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	b, other := newBrowser(t, ts), newBrowser(t, ts)
	b.play("Arjun")
	b.want(204, "DELETE", "/api/session", nil)
	hash, err := bcrypt.GenerateFromPassword([]byte("135790"), bcrypt.MinCost)
	if err != nil {
		t.Fatal(err)
	}
	ts.store.set("Arjun", func(p *store.Player) { p.PasswordHash, p.SecretKind = string(hash), store.SecretPin })

	pin := map[string]string{"name": "Arjun", "password": "135790"}
	if out := b.want(200, "POST", "/api/session", pin); out["mustChoosePassword"] != true || out["state"] != "accepted" {
		t.Fatalf("signed in with a PIN: %v", out)
	}
	other.want(200, "POST", "/api/session", pin)
	copied := newBrowser(t, ts)
	home, _ := url.Parse(ts.URL)
	copied.c.Jar.SetCookies(home, b.c.Jar.Cookies(home))
	copied.want(200, "GET", "/api/session", nil)
	b.wantNoGame(403, "must_choose_password")
	b.wantCode(403, "must_choose_password", "GET", "/api/admin/users", nil)
	next := b.events(ctx)
	if a := accountIn(t, next); a["mustChoosePassword"] != true {
		t.Fatalf("account %v", a)
	}

	for _, tc := range []struct {
		current, new string
		status       int
		code         string
	}{
		{"135790", "135791", 400, "weak_password"},
		{"135790", "arjun", 400, "weak_password"},
		{"135791", testPassword, 401, "wrong_password"},
	} {
		b.wantCode(tc.status, tc.code, "PUT", "/api/session/password", map[string]string{"current": tc.current, "new": tc.new})
	}
	b.want(204, "PUT", "/api/session/password", map[string]string{"current": "135790", "new": testPassword})
	wantEnd(t, next)
	if out := b.want(200, "GET", "/api/session", nil); out["mustChoosePassword"] != false || out["state"] != "accepted" {
		t.Fatalf("after choosing: %v", out)
	}
	b.want(204, "POST", "/api/game/join", nil)
	// REQ-004-AC8: the other device must sign in again, and a copy of the old
	// cookie is worth nothing.
	copied.wantCode(401, "no_session", "GET", "/api/session", nil)
	other.wantCode(401, "no_session", "GET", "/api/session", nil)
	other.wantCode(401, "wrong_password", "POST", "/api/session", pin)
	other.want(200, "POST", "/api/session", login("Arjun"))
}

// REQ-004-AC3, AC8: wrong current passwords count like wrong sign-ins.
func TestWrongCurrentPasswordsLockThePasswordChange(t *testing.T) {
	ts := newGameServer(t)
	b := newBrowser(t, ts)
	b.wantCode(401, "no_session", "PUT", "/api/session/password", map[string]string{})
	b.want(201, "POST", "/api/players", login("Maya"))
	body := map[string]string{"current": "wrong one", "new": "another good one"}
	for range lockAfter {
		b.wantCode(401, "wrong_password", "PUT", "/api/session/password", body)
	}
	body["current"] = testPassword
	b.wantCode(429, "too_many_attempts", "PUT", "/api/session/password", body)
	ts.clock.advance(lockFor)
	b.want(204, "PUT", "/api/session/password", body)
}

// Changes made with the server command, and sessions that expire, reach an
// open page with the next keep-alive (DES-005, Two new events).
func TestOpenPageNoticesAccountChangesAndExpiry(t *testing.T) {
	ts := newGameServer(t)
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	b := newBrowser(t, ts)
	b.play("Maya")
	next := b.events(ctx)
	accountIn(t, next)
	ts.store.set("Maya", func(p *store.Player) { p.Admin = true })
	wantEnd(t, next)
	next = b.events(ctx)
	if a := accountIn(t, next); a["admin"] != true {
		t.Fatalf("account %v", a)
	}
	ts.clock.advance(sessionLifetime + time.Hour)
	wantEnd(t, next)
	if a := accountIn(t, b.events(ctx)); a != nil {
		t.Fatalf("account after expiry %v", a)
	}
}

// Signing out ends the streams of that session only.
func TestSigningOutEndsOnlyTheConnectionOfThisDevice(t *testing.T) {
	ts := newTestServer(t, time.Minute)
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	here, there := newBrowser(t, ts), newBrowser(t, ts)
	here.play("Maya")
	there.want(200, "POST", "/api/session", login("Maya"))
	nextHere, nextThere := here.events(ctx), there.events(ctx)
	accountIn(t, nextHere)
	accountIn(t, nextThere)
	here.want(204, "DELETE", "/api/session", nil)
	wantEnd(t, nextHere)
	there.want(204, "POST", "/api/game/join", nil)
	for {
		if e, ok := nextThere(); !ok {
			t.Fatal("the other device's stream ended")
		} else if e.name == "view" && e.data["you"] != nil {
			break
		}
	}
}

// A sign-in raises a hash made with older settings to today's (ADR-009).
func TestSigningInUpgradesAnOldPasswordHash(t *testing.T) {
	ts := newGameServer(t)
	b := newBrowser(t, ts)
	b.want(201, "POST", "/api/players", login("Maya"))
	old, err := bcrypt.GenerateFromPassword([]byte(testPassword), bcrypt.MinCost)
	if err != nil {
		t.Fatal(err)
	}
	ts.store.set("Maya", func(p *store.Player) { p.PasswordHash = string(old) })
	b.want(200, "POST", "/api/session", login("Maya"))
	if p, _ := ts.store.PlayerByName(context.Background(), "Maya"); password.Outdated(p.PasswordHash) {
		t.Error("the hash was not renewed")
	}
	b.want(200, "POST", "/api/session", login("Maya"))
}

// An account that changes while its stream opens is read again.
func TestAccountChangeWhileAPageOpensIsNotMissed(t *testing.T) {
	h := newHub()
	st := h.open("tok", "")
	seen := h.changes()
	h.closePlayer(7)
	if h.attach(st, 7, seen) {
		t.Fatal("attached with an account read before the change")
	}
	if !h.attach(st, 7, h.changes()) {
		t.Fatal("not attached after reading again")
	}
	h.closePlayer(8)
	select {
	case <-st.closed:
		t.Fatal("another player's change closed the stream")
	default:
	}
	h.closePlayer(7)
	h.closePlayer(7) // a second change must not close it twice
	<-st.closed
	h.remove(st)
}

func TestBrowsersDoNotStoreAdminAnswers(t *testing.T) {
	ts := newGameServer(t)
	resp, err := http.Get(ts.URL + "/api/admin/users")
	if err != nil {
		t.Fatal(err)
	}
	resp.Body.Close()
	if resp.StatusCode != 401 || resp.Header.Get("Cache-Control") != "no-store" {
		t.Errorf("%d with Cache-Control %q", resp.StatusCode, resp.Header.Get("Cache-Control"))
	}
}

// REQ-004-AC8, REQ-012-AC7: a password change or block that lands while a
// sign-in is checking the old password leaves no session behind.
func TestAccountChangeDuringSignInLeavesNobodySignedIn(t *testing.T) {
	ts := newGameServer(t)
	newBrowser(t, ts).play("Maya")
	for name, change := range map[string]func(p *store.Player){
		"a new password": func(p *store.Player) { p.PasswordHash = "new" },
		"a block":        func(p *store.Player) { p.State = store.StateBlocked },
	} {
		t.Run(name, func(t *testing.T) {
			before, err := ts.store.PlayerByName(context.Background(), "Maya")
			if err != nil {
				t.Fatal(err)
			}
			ts.store.onCheck = func() { ts.store.set("Maya", change) }
			b := newBrowser(t, ts)
			b.wantCode(409, "already_changed", "POST", "/api/session", login("Maya"))
			ts.store.onCheck = nil
			if s, _ := b.call("POST", "/api/game/join", nil); s != 401 {
				t.Errorf("joining after the refused sign-in = %d, want 401", s)
			}
			ts.store.set("Maya", func(p *store.Player) { *p = before })
		})
	}
}

// REQ-012-AC8: a block that lands after a join passed the account check, and
// before it has a seat, still keeps the player off the table.
func TestPlayerBlockedWhileJoiningGetsNoSeat(t *testing.T) {
	ts := newGameServer(t)
	b := newBrowser(t, ts)
	b.play("Maya")
	p, err := ts.store.PlayerByName(context.Background(), "Maya")
	if err != nil {
		t.Fatal(err)
	}
	ts.store.onTheme = func() {
		defer ts.store.lock()()
		ts.store.endSessions(p.ID, "")
	}
	b.wantCode(401, "no_session", "POST", "/api/game/join", nil)
	if g := ts.table.ForAdmin(); len(g.Players) != 0 {
		t.Errorf("the blocked player has a seat: %+v", g)
	}
}

// REQ-004: a taken name is refused without the cost of hashing a password.
func TestTakenNameIsRefusedBeforeAnyHashing(t *testing.T) {
	ts := newGameServer(t)
	newBrowser(t, ts).play("Maya")
	created := 0
	ts.store.onCreate = func() { created++ }
	b := newBrowser(t, ts)
	b.wantCode(409, "name_taken", "POST", "/api/players", map[string]string{"name": "mAYA", "password": testPassword})
	if created != 0 {
		t.Error("the sign-up went on to hash a password and create the player")
	}
}

// SEC-006: signing out with a made-up cookie does nothing to other streams.
func TestSigningOutWithAMadeUpCookieAffectsNobody(t *testing.T) {
	st := newFakeStore()
	a := &api{store: st, now: time.Now, streams: newHub()}
	rec := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(rec)
	c.Request = httptest.NewRequest("DELETE", "/api/session", nil)
	c.Request.AddCookie(&http.Cookie{Name: sessionCookie, Value: "made up"})
	a.signOut(c)
	if n := a.streams.changes(); n != 0 || c.Writer.Status() != 204 {
		t.Errorf("%d changes announced, status %d", n, c.Writer.Status())
	}
}

// REQ-004-AC12: a PIN works until its end, and not from then on, neither to
// sign in nor to choose a password. An admin's reset lets the player back in.
func TestPinStopsWorkingAtItsEndDate(t *testing.T) {
	ts := newGameServer(t)
	maya, b := newBrowser(t, ts), newBrowser(t, ts)
	maya.admin("Maya")
	maya.want(204, "POST", "/api/admin/session", map[string]string{"password": testPassword})
	b.play("Arjun")
	b.want(204, "DELETE", "/api/session", nil)
	hash, err := bcrypt.GenerateFromPassword([]byte("135790"), bcrypt.MinCost)
	if err != nil {
		t.Fatal(err)
	}
	end := ts.clock.Now().Add(time.Minute)
	ts.store.set("Arjun", func(p *store.Player) {
		p.PasswordHash, p.SecretKind, p.SecretEndsAt = string(hash), store.SecretPin, &end
	})
	pin := map[string]string{"name": "Arjun", "password": "135790"}
	ts.clock.advance(time.Minute - time.Millisecond)
	b.want(200, "POST", "/api/session", pin)
	ts.clock.advance(time.Millisecond)
	b.wantCode(403, "pin_ended", "PUT", "/api/session/password", map[string]string{"current": "135790", "new": testPassword})
	for range lockAfter + 1 { // no password is checked, so nothing locks
		b.wantCode(403, "pin_ended", "POST", "/api/session", pin)
	}
	// The same once the PIN has been deleted.
	ts.store.set("Arjun", func(p *store.Player) { p.PasswordHash, p.SecretKind, p.SecretEndsAt = "", store.SecretNone, nil })
	b.wantCode(403, "pin_ended", "POST", "/api/session", map[string]string{"name": "Arjun", "password": ""})
	b.wantCode(403, "pin_ended", "POST", "/api/session", pin)
	temporary := maya.want(200, "POST", ts.user("Arjun", "reset-password"), nil)["password"].(string)
	if out := b.want(200, "POST", "/api/session", map[string]string{"name": "Arjun", "password": temporary}); out["mustChoosePassword"] != true {
		t.Errorf("after the reset: %v", out)
	}
}

// REQ-004-AC17: a temporary password works for 3 days, and then neither to
// sign in nor to choose a password. Only who knows it learns that it ended.
func TestTemporaryPasswordStopsWorkingAfterThreeDays(t *testing.T) {
	ts := newGameServer(t)
	maya, b, early := newBrowser(t, ts), newBrowser(t, ts), newBrowser(t, ts)
	maya.admin("Maya")
	b.play("Arjun")
	reset := func() map[string]string {
		maya.want(204, "POST", "/api/admin/session", map[string]string{"password": testPassword})
		pw := maya.want(200, "POST", ts.user("Arjun", "reset-password"), nil)["password"].(string)
		return map[string]string{"name": "Arjun", "password": pw}
	}
	temporary := reset()
	ts.clock.advance(3*24*time.Hour - time.Millisecond)
	early.want(200, "POST", "/api/session", temporary)
	ts.clock.advance(time.Millisecond)
	logged := len(ts.store.security)
	b.wantCode(403, "password_ended", "POST", "/api/session", temporary)
	b.wantCode(401, "wrong_password", "POST", "/api/session", login("Arjun"))
	early.wantCode(403, "password_ended", "PUT", "/api/session/password", map[string]string{"current": temporary["password"], "new": testPassword})
	early.wantCode(401, "wrong_password", "PUT", "/api/session/password", map[string]string{"current": testPassword, "new": "another good one"})
	if n := len(ts.store.security) - logged; n != 2 {
		t.Errorf("%d entries in the security log, want the 2 wrong passwords", n)
	}
	b.wantCode(403, "password_ended", "POST", "/api/session", temporary)

	temporary = reset()
	b.want(200, "POST", "/api/session", temporary)
	b.want(204, "PUT", "/api/session/password", map[string]string{"current": temporary["password"], "new": testPassword})
	ts.clock.advance(4 * 24 * time.Hour)
	b.want(200, "POST", "/api/session", login("Arjun")) // a chosen password has no end
}

// ADR-011: addresses that belong to one connection count as one.
func TestAddressesOfOneConnectionCountAsOne(t *testing.T) {
	for ip, want := range map[string]string{
		"203.0.113.9":          "203.0.113.9",
		"::ffff:203.0.113.9":   "203.0.113.9",
		"2001:db8:1:2:3:4:5:6": "2001:db8:1:2::/64",
		"2001:db8:1:2:ffff::1": "2001:db8:1:2::/64",
		"2001:db8:1:3::1":      "2001:db8:1:3::/64",
		"":                     "",
	} {
		if got := network(ip); got != want {
			t.Errorf("network(%q) = %q, want %q", ip, got, want)
		}
	}
}
