package server

import (
	"context"
	"fmt"
	"net"
	"net/http"
	"strings"
	"testing"
	"time"

	"github.com/jigneshvasoya/uno-game/code/internal/store"
)

// REQ-011-AC8: 10 sign-ups an hour from one address, counted only when they
// succeed. Signing in still works.
func TestSignUpsFromOneAddressAreLimited(t *testing.T) {
	ts := newGameServer(t)
	b := newBrowser(t, ts)
	for i := range DefaultSignUps {
		b.want(201, "POST", "/api/players", login(fmt.Sprintf("Player %d", i)))
		b.wantCode(409, "name_taken", "POST", "/api/players", login("Player 0"))
		b.wantCode(400, "weak_password", "POST", "/api/players", map[string]string{"name": "Weak", "password": "short"})
	}
	b.wantCode(429, "too_many_sign_ups", "POST", "/api/players", login("One more"))
	b.want(200, "POST", "/api/session", login("Player 0"))
	ts.clock.advance(signUpWindow)
	b.want(201, "POST", "/api/players", login("One more"))
}

func TestSignUpsAreCountedForEachAddressAndForgotten(t *testing.T) {
	clock := &testClock{now: time.Now()}
	s := newSignUps(clock.Now, 2)
	begin := func(addr string, want bool) func() {
		t.Helper()
		cancel, ok := s.begin(addr)
		if ok != want {
			t.Fatalf("begin(%s) = %v, want %v", addr, ok, want)
		}
		return cancel
	}
	begin("a", true)
	clock.advance(30 * time.Minute)
	cancel := begin("a", true)
	begin("a", false)
	begin("b", true)
	cancel() // the sign-up failed
	begin("a", true)
	begin("a", false)
	clock.advance(30 * time.Minute) // the first one is an hour old
	begin("a", true)
	begin("a", false)
	clock.advance(signUpWindow)
	begin("c", true)()
	if len(s.times) != 0 {
		t.Errorf("still remembers %v", s.times)
	}
}

// REQ-011-AC9: the waiting list holds 200.
func TestSignUpsStopWhenTheWaitingListIsFull(t *testing.T) {
	ts := newGameServer(t)
	b := newBrowser(t, ts)
	for i := range maxWaiting {
		if _, err := ts.store.CreatePlayer(context.Background(), fmt.Sprintf("Waiting %d", i), "x"); err != nil {
			t.Fatal(err)
		}
	}
	b.wantCode(403, "sign_ups_full", "POST", "/api/players", login("Priya"))
	ts.store.set("Waiting 7", func(p *store.Player) { p.State = store.StateAccepted })
	b.want(201, "POST", "/api/players", login("Priya"))
}

// REQ-004-AC14
func TestNobodySignsUpAsTheServerComputer(t *testing.T) {
	ts := newGameServer(t)
	b := newBrowser(t, ts)
	for _, name := range []string{"Server computer", "SERVER  Computer"} {
		b.wantCode(400, "invalid_name", "POST", "/api/players", login(name))
	}
	b.want(201, "POST", "/api/players", login("Server computer 2"))
}

// SEC-006: names that were only refused, and old wrong passwords, are not kept.
func TestSignInLimiterForgetsOldEntries(t *testing.T) {
	clock := &testClock{now: time.Now()}
	l := newLimiter(clock.Now)
	for i := range addressLimit {
		if locked := l.begin(fmt.Sprint(i), "a").wrong(); locked != (i == addressLimit-1) {
			t.Errorf("wrong password %d: locked = %v", i+1, locked)
		}
	}
	for i := range 100 {
		if l.begin(fmt.Sprintf("refused %d", i), "a") != nil {
			t.Fatal("a locked address may try again")
		}
	}
	if len(l.names) != addressLimit || len(l.addrs) != 1 {
		t.Errorf("%d names and %d addresses kept", len(l.names), len(l.addrs))
	}
	clock.advance(lockFor)
	l.begin("new", "b").cancel()
	if len(l.names) != 0 || len(l.addrs) != 0 {
		t.Errorf("%d names and %d addresses kept after 15 minutes", len(l.names), len(l.addrs))
	}
}

// SEC-006: open streams are limited, and a closed one makes room.
func TestOpenPagesFromOneAddressAreLimited(t *testing.T) {
	ts := newGameServer(t)
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	first, stop := context.WithCancel(ctx)
	b := newBrowser(t, ts)
	accountIn(t, b.events(first))
	for range maxStreamsPerAddress - 1 {
		accountIn(t, b.events(ctx))
	}
	b.wantCode(429, "too_many_streams", "GET", "/api/events", nil)
	stop()
	deadline := time.Now().Add(3 * time.Second)
	for a := (&hubProbe{ts}).free(); !a; a = (&hubProbe{ts}).free() {
		if time.Now().After(deadline) {
			t.Fatal("closing a page made no room")
		}
		time.Sleep(10 * time.Millisecond)
	}
}

type hubProbe struct{ ts *testServer }

// free reports whether a page can be opened now.
func (h *hubProbe) free() bool {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	req, _ := http.NewRequestWithContext(ctx, http.MethodGet, h.ts.URL+"/api/events", nil)
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return false
	}
	defer resp.Body.Close()
	return resp.StatusCode == http.StatusOK
}

func TestStreamsAreCountedOnce(t *testing.T) {
	h := newHub()
	a, b := h.open("t", "x"), h.open("", "x")
	if !h.attach(a, 7, 0) || h.count() != 2 || h.byAddr["x"] != 2 {
		t.Fatalf("%d streams, %v", h.count(), h.byAddr)
	}
	h.closePlayer(7)
	h.remove(a) // its request ends after that
	if h.count() != 1 || h.byAddr["x"] != 1 {
		t.Errorf("after closing one: %d streams, %v", h.count(), h.byAddr)
	}
	h.remove(b)
	if h.count() != 0 || len(h.byAddr) != 0 {
		t.Errorf("after closing both: %d streams, %v", h.count(), h.byAddr)
	}
}

// A request whose body never comes does not hold its connection. The test
// checks that the time is set, not the 15 seconds.
func TestSlowRequestBodiesHaveATimeLimit(t *testing.T) {
	ts := newGameServer(t)
	conn, err := net.Dial("tcp", strings.TrimPrefix(ts.URL, "http://"))
	if err != nil {
		t.Fatal(err)
	}
	defer conn.Close()
	// Two requests on one connection: the limit of the first must not end the
	// second.
	for range 2 {
		fmt.Fprint(conn, "POST /api/session HTTP/1.1\r\nHost: x\r\nContent-Type: application/json\r\nContent-Length: 2\r\n\r\n{}")
		buf := make([]byte, 1024)
		_ = conn.SetReadDeadline(time.Now().Add(3 * time.Second))
		if n, err := conn.Read(buf); err != nil || !strings.HasPrefix(string(buf[:n]), "HTTP/1.1 400") {
			t.Fatalf("answer %q, %v", buf[:n], err)
		}
	}
}

// REQ-012-AC18: what the log holds after a player's day, and that it never
// holds a password.
func TestSecurityLogShowsWhoCameIn(t *testing.T) {
	ts := newGameServer(t)
	admin, b := newBrowser(t, ts), newBrowser(t, ts)
	admin.admin("Maya")
	ts.store.security = nil
	b.play("Arjun")
	wrong := map[string]string{"name": "Arjun", "password": "wrong secret"}
	b.wantCode(404, "unknown_name", "POST", "/api/session", map[string]string{"name": "Nobody", "password": "wrong secret"})
	b.want(204, "PUT", "/api/session/password", map[string]string{"current": testPassword, "new": "copper lantern 7"})
	for range lockAfter {
		b.wantCode(401, "wrong_password", "POST", "/api/session", wrong)
	}
	for range 3 { // refused without a trace, so that a flood cannot fill the log
		b.wantCode(429, "too_many_attempts", "POST", "/api/session", wrong)
	}
	admin.wantCode(401, "wrong_password", "POST", "/api/admin/session", map[string]string{"password": "wrong secret"})
	admin.want(204, "POST", "/api/admin/session", map[string]string{"password": testPassword})
	admin.want(200, "POST", "/api/session", login("Maya"))
	admin.want(204, "POST", "/api/admin/session", map[string]string{"password": testPassword})

	var got []string
	for _, e := range admin.want(200, "GET", "/api/admin/security", nil)["events"].([]any) {
		e := e.(map[string]any)
		if e["address"] != "127.0.0.1" || e["playerId"] == 0.0 {
			t.Errorf("entry %v", e)
		}
		if s := fmt.Sprint(e); strings.Contains(s, "secret") || strings.Contains(s, "copper") {
			t.Errorf("the log holds a password: %s", s)
		}
		got = append([]string{fmt.Sprint(e["name"], " ", e["event"])}, got...)
	}
	want := "Arjun sign-up, Arjun password-changed" + strings.Repeat(", Arjun wrong-password", lockAfter) +
		", Arjun locked, Maya admin-wrong-password, Maya admin-opened, Maya sign-in, Maya admin-opened"
	if s := strings.Join(got, ", "); s != want {
		t.Errorf("log\n%s\nwant\n%s", s, want)
	}
	admin.wantCode(400, "invalid_request", "GET", "/api/admin/security?before=x", nil)
}

// A failing log must not lock everyone out (DES-006, Security log).
func TestSignInWorksWhenTheSecurityLogFails(t *testing.T) {
	ts := newGameServer(t)
	b := newBrowser(t, ts)
	b.play("Maya")
	ts.store.noLog = true
	b.want(200, "POST", "/api/session", login("Maya"))
}
