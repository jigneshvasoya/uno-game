package server

import (
	"bufio"
	"context"
	"encoding/json"
	"io"
	"math/rand/v2"
	"net/http"
	"net/http/cookiejar"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/jigneshvasoya/uno-game/code/internal/feature"
	"github.com/jigneshvasoya/uno-game/code/internal/game"
	"github.com/jigneshvasoya/uno-game/code/internal/store"
	"github.com/jigneshvasoya/uno-game/code/internal/table"
)

func (f *fakeStore) Games(_ context.Context, before int64, _ int) ([]store.GameSummary, bool, error) {
	defer f.lock()()
	if before != 0 {
		f.before = before
	}
	return []store.GameSummary{}, false, nil
}

func (f *fakeStore) Game(_ context.Context, id int64) (store.GameDetail, error) {
	if id > f.finished {
		return store.GameDetail{}, store.ErrNotFound
	}
	return store.GameDetail{ID: id, Results: []store.GameResult{}}, nil
}

func (f *fakeStore) PlayerSummary(_ context.Context, id int64) (store.PlayerSummary, error) {
	defer f.lock()()
	p, ok := f.players[id]
	if !ok || p.State == store.StateWaiting {
		return store.PlayerSummary{}, store.ErrNotFound
	}
	return store.PlayerSummary{ID: id, Name: p.Name}, nil
}

func (f *fakeStore) Ranking(context.Context) ([]store.RankedPlayer, error) {
	return []store.RankedPlayer{}, nil
}

func (f *fakeStore) SaveCurrent(_ context.Context, v int64, s []byte) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.version, f.current = v, s
	return nil
}

func (f *fakeStore) LoadCurrent(context.Context) (int64, []byte, bool, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	return f.version, f.current, f.current != nil, nil
}

func (f *fakeStore) ClearCurrent(context.Context) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.current = nil
	return nil
}

func (f *fakeStore) FinishGame(context.Context, store.FinishedGame) (int64, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.current = nil
	f.finished++
	return f.finished, nil
}

func (f *fakeStore) LastGameID(context.Context) (int64, error) { return f.finished, nil }

func (f *fakeStore) PlayerTheme(_ context.Context, id int64) (string, error) {
	if f.onTheme != nil {
		f.onTheme()
	}
	f.mu.Lock()
	defer f.mu.Unlock()
	if t, ok := f.themes[id]; ok {
		return t, nil
	}
	return "classic", nil
}

func (f *fakeStore) SetPlayerTheme(_ context.Context, id int64, t string) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.themes[id] = t
	return nil
}

// testServer is a server with a fake store and a real table.
type testServer struct {
	*httptest.Server
	store    *fakeStore
	table    *table.Table
	features *feature.Flags
	clock    *testClock // the server's, not the table's
}

type testClock struct {
	mu  sync.Mutex
	now time.Time
}

func (c *testClock) Now() time.Time { c.mu.Lock(); defer c.mu.Unlock(); return c.now }

func (c *testClock) advance(d time.Duration) { c.mu.Lock(); defer c.mu.Unlock(); c.now = c.now.Add(d) }

func newGameServer(t *testing.T) *testServer { return newTestServer(t, 20*time.Millisecond) }

func newTestServer(t *testing.T, keepAlive time.Duration) *testServer {
	t.Helper()
	return newLimitedServer(t, Options{KeepAlive: keepAlive})
}

// newLimitedServer sets the store, table, features and clock of opts.
func newLimitedServer(t *testing.T, opts Options) *testServer {
	t.Helper()
	s := &testServer{store: newFakeStore(), clock: &testClock{now: time.Now()}}
	s.store.now = s.clock.Now
	var err error
	if s.table, err = table.New(context.Background(), s.store, table.RealClock{}, rand.New(rand.NewPCG(5, 6)), game.DefaultSettings()); err != nil {
		t.Fatal(err)
	}
	if s.features, err = feature.Load(context.Background(), s.store); err != nil {
		t.Fatal(err)
	}
	opts.Store, opts.Table, opts.Features, opts.Now = s.store, s.table, s.features, s.clock.Now
	s.Server = httptest.NewServer(newHandler(t, opts))
	t.Cleanup(s.Close)
	return s
}

// browser is one player's browser, with its own cookies.
type browser struct {
	t  *testing.T
	ts *testServer
	c  *http.Client
}

func newBrowser(t *testing.T, ts *testServer) *browser {
	jar, _ := cookiejar.New(nil)
	return &browser{t: t, ts: ts, c: &http.Client{Jar: jar}}
}

// play signs up a player and has an admin accept them.
func (b *browser) play(name string) {
	b.t.Helper()
	b.want(201, "POST", "/api/players", login(name))
	b.ts.store.set(name, func(p *store.Player) { p.State = store.StateAccepted })
}

// call sends a request and returns the status and the decoded body.
func (b *browser) call(method, path string, body any) (int, map[string]any) {
	b.t.Helper()
	var r io.Reader
	if body != nil {
		data, _ := json.Marshal(body)
		r = strings.NewReader(string(data))
	}
	req, _ := http.NewRequest(method, b.ts.URL+path, r)
	req.Header.Set("Content-Type", "application/json")
	resp, err := b.c.Do(req)
	if err != nil {
		b.t.Fatal(err)
	}
	defer resp.Body.Close()
	var out map[string]any
	_ = json.NewDecoder(resp.Body).Decode(&out)
	return resp.StatusCode, out
}

func (b *browser) want(status int, method, path string, body any) map[string]any {
	b.t.Helper()
	got, out := b.call(method, path, body)
	if got != status {
		b.t.Fatalf("%s %s = %d %v, want %d", method, path, got, out, status)
	}
	return out
}

// event is one server-sent event.
type event struct {
	name string
	data map[string]any // nil for null
}

// stream opens the event stream and returns a function that waits for the
// next view.
func (b *browser) stream(ctx context.Context) func() map[string]any {
	b.t.Helper()
	next := b.events(ctx)
	return func() map[string]any {
		b.t.Helper()
		for {
			e, ok := next()
			if !ok {
				b.t.Fatal("the stream ended")
			}
			if e.name == "view" {
				return e.data
			}
		}
	}
}

// events opens the event stream and returns a function that waits for the
// next event, with ok false when the server ended the stream.
func (b *browser) events(ctx context.Context) func() (event, bool) {
	b.t.Helper()
	req, _ := http.NewRequestWithContext(ctx, http.MethodGet, b.ts.URL+"/api/events", nil)
	resp, err := b.c.Do(req)
	if err != nil {
		b.t.Fatal(err)
	}
	if ct := resp.Header.Get("Content-Type"); ct != "text/event-stream" {
		b.t.Fatalf("Content-Type = %q", ct)
	}
	events := make(chan event, 100)
	go func() {
		defer resp.Body.Close()
		defer close(events)
		sc := bufio.NewScanner(resp.Body)
		sc.Buffer(make([]byte, 64<<10), 1<<20)
		var e event
		for sc.Scan() {
			if name, ok := strings.CutPrefix(sc.Text(), "event: "); ok {
				e.name = name
			}
			if data, ok := strings.CutPrefix(sc.Text(), "data: "); ok {
				e.data = nil
				if json.Unmarshal([]byte(data), &e.data) == nil {
					events <- e
				}
			}
		}
	}()
	return func() (event, bool) {
		b.t.Helper()
		select {
		case e, ok := <-events:
			return e, ok
		case <-time.After(3 * time.Second):
			b.t.Fatal("no event within 3 seconds")
			return event{}, false
		}
	}
}

const testPassword = "harbor mint 42"

func login(n string) map[string]string {
	return map[string]string{"name": n, "password": testPassword}
}

// REQ-004-AC5: a new name is never created by signing in.
func TestSigningInNeverCreatesAPlayer(t *testing.T) {
	ts := newGameServer(t)
	b := newBrowser(t, ts)
	b.want(401, "GET", "/api/session", nil)
	if out := b.want(404, "POST", "/api/session", login("Maya")); out["error"] != "unknown_name" {
		t.Fatalf("body %v", out)
	}
	b.play("Maya")
	if out := b.want(200, "GET", "/api/session", nil); out["name"] != "Maya" {
		t.Fatalf("session %v", out)
	}
	// REQ-004 decisions: names ignore case.
	b.want(409, "POST", "/api/players", login("maya"))
	b.want(204, "DELETE", "/api/session", nil)
	b.want(401, "GET", "/api/session", nil)
	// REQ-004-AC4: another device signs in with the same name and password.
	other := newBrowser(t, ts)
	if out := other.want(200, "POST", "/api/session", login("MAYA")); out["name"] != "Maya" {
		t.Fatalf("sign in %v", out)
	}
}

func TestBadNamesAndWeakPasswordsAreRefused(t *testing.T) {
	ts := newGameServer(t)
	b := newBrowser(t, ts)
	for _, tc := range []struct {
		what, name, password, code string
	}{
		{"an empty name", "", testPassword, "invalid_name"},
		{"a name of 21 letters", strings.Repeat("a", 21), testPassword, "invalid_name"},
		{"a name with HTML in it", "<b>x</b>", testPassword, "invalid_name"},
		// REQ-004-AC7, AC11: the password rules apply at sign-up.
		{"a password of 7 characters", "Maya", "7 chars", "weak_password"},
		{"the name as password", "Maya Long", "mAYA lONG", "weak_password"},
		{"a common password", "Maya", "Password123", "weak_password"},
	} {
		t.Run(tc.what, func(t *testing.T) {
			if out := b.want(400, "POST", "/api/players", map[string]string{"name": tc.name, "password": tc.password}); out["error"] != tc.code {
				t.Errorf("%q/%q: %v, want %s", tc.name, tc.password, out, tc.code)
			}
		})
	}
}

// REQ-004-AC2, AC3
func TestFiveWrongPasswordsLockTheName(t *testing.T) {
	ts := newGameServer(t)
	b := newBrowser(t, ts)
	b.play("Maya")
	wrong := map[string]string{"name": "Maya", "password": "wrong one"}
	for i := 0; i < lockAfter; i++ {
		if out := b.want(401, "POST", "/api/session", wrong); out["error"] != "wrong_password" {
			t.Fatalf("attempt %d: %v", i+1, out)
		}
	}
	if out := b.want(429, "POST", "/api/session", login("Maya")); out["error"] != "too_many_attempts" {
		t.Fatalf("right password while locked: %v", out)
	}
}

func TestLockEndsAfter15Minutes(t *testing.T) {
	now := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	l := newLimiter(func() time.Time { return now })
	for i := 0; i < lockAfter; i++ {
		l.begin("Maya", "1.2.3.4").wrong()
	}
	if l.begin("maya", "5.6.7.8") != nil {
		t.Fatal("name not locked after 5 wrong passwords")
	}
	now = now.Add(lockFor)
	if l.begin("Maya", "1.2.3.4") == nil {
		t.Fatal("still locked after 15 minutes")
	}
}

// Sign-ins that were not wrong passwords must not use up tries or memory.
func TestOnlyWrongPasswordsCountTowardsTheLock(t *testing.T) {
	l := newLimiter(time.Now)
	for range addressLimit + 1 {
		l.begin("Nobody", "1.2.3.4").cancel()
		l.begin("Maya", "1.2.3.4").right()
	}
	if len(l.names) != 0 || len(l.addrs) != 0 {
		t.Fatalf("kept %d names and %d addresses, want none", len(l.names), len(l.addrs))
	}
	for range lockAfter - 1 {
		l.begin("Maya", "1.2.3.4").wrong()
	}
	l.begin("Maya", "1.2.3.4").right()
	for range lockAfter {
		if l.begin("Maya", "1.2.3.4") == nil {
			t.Fatal("a right password did not reset the name's wrong tries")
		}
	}
}

func TestRequestsFromOtherSitesAreRefused(t *testing.T) {
	ts := newGameServer(t)
	req, _ := http.NewRequest("POST", ts.URL+"/api/players", strings.NewReader(`{"name":"Maya","password":"harbor mint 42"}`))
	req.Header.Set("Origin", "https://evil.example")
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	resp.Body.Close()
	if resp.StatusCode != http.StatusForbidden {
		t.Fatalf("cross-site POST = %d, want 403", resp.StatusCode)
	}
}

func TestJoiningNeedsASignIn(t *testing.T) {
	ts := newGameServer(t)
	b := newBrowser(t, ts)
	if out := b.want(401, "POST", "/api/game/join", nil); out["error"] != "no_session" {
		t.Fatalf("join without session: %v", out)
	}
}

// REQ-001-AC1, AC2, REQ-002-AC1, AC4 over HTTP: players see each other join
// and play without refreshing, and never see another hand.
func TestTwoPlayersSeeMovesWithoutRefreshing(t *testing.T) {
	ts := newGameServer(t)
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	maya, arjun, visitor := newBrowser(t, ts), newBrowser(t, ts), newBrowser(t, ts)
	maya.play("Maya")
	arjun.play("Arjun")
	nextMaya := maya.stream(ctx)
	nextVisitor := visitor.stream(ctx)
	nextMaya()
	nextVisitor()
	maya.want(204, "POST", "/api/game/join", nil)
	if v := nextMaya(); v["you"] == nil {
		t.Fatalf("Maya's view after joining: %v", v)
	}
	nextArjun := arjun.stream(ctx)
	nextArjun()
	arjun.want(204, "POST", "/api/game/join", nil)
	var v map[string]any
	for v = nextMaya(); len(v["players"].([]any)) < 2; v = nextMaya() {
	}
	if out := arjun.want(403, "POST", "/api/game/start", nil); out["error"] != "not_starter" {
		t.Fatalf("Arjun started: %v", out)
	}
	maya.want(204, "POST", "/api/game/start", nil)
	for v = nextArjun(); v["state"] != "playing"; v = nextArjun() {
	}
	you := v["you"].(map[string]any)
	if len(you["hand"].([]any)) < 7 {
		t.Fatalf("Arjun's hand %v", you["hand"])
	}
	for v = nextVisitor(); v["state"] != "playing"; v = nextVisitor() {
	}
	if v["you"] != nil || v["discard"] != nil {
		t.Fatalf("visitor sees %v", v)
	}
	body, _ := json.Marshal(v)
	if strings.Contains(string(body), "hand") {
		t.Fatal("visitor view holds a hand")
	}
	// The player whose turn it is draws; the other is refused.
	for v = nextMaya(); v["state"] != "playing"; v = nextMaya() {
	}
	mover, waiter := maya, arjun
	if v["turn"] != v["you"].(map[string]any)["id"] {
		mover, waiter = arjun, maya
	}
	version := v["version"]
	if v["waitingFor"] == "color" {
		mover.want(204, "POST", "/api/game/actions", map[string]any{"type": "choose-color", "color": "red", "version": version})
		for v = nextMaya(); v["waitingFor"] == "color"; v = nextMaya() {
		}
		version = v["version"]
	}
	if out := waiter.want(409, "POST", "/api/game/actions", map[string]any{"type": "draw", "version": version}); out["error"] != "not_your_turn" {
		t.Fatalf("out of turn: %v", out)
	}
	mover.want(204, "POST", "/api/game/actions", map[string]any{"type": "draw", "version": version})
	if out := mover.want(409, "POST", "/api/game/actions", map[string]any{"type": "draw", "version": version}); out["error"] != "stale_version" {
		t.Fatalf("double click: %v", out)
	}
	maya.want(204, "POST", "/api/game/pause", nil)
	for v = nextArjun(); v["state"] != "paused"; v = nextArjun() {
	}
	if v["pauseReason"] != "paused" {
		t.Fatalf("pause view %v", v)
	}
	arjun.want(403, "POST", "/api/game/resume", nil) // REQ-007-AC7
	maya.want(204, "POST", "/api/game/resume", nil)
}

// REQ-010-AC2, AC3, AC13: POST /api/game/theme.
func TestThemeChangeReachesEveryoneAndIsRefusedToOthers(t *testing.T) {
	ts := newGameServer(t)
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	maya, arjun, visitor := newBrowser(t, ts), newBrowser(t, ts), newBrowser(t, ts)
	maya.play("Maya")
	arjun.play("Arjun")
	nextMaya := maya.stream(ctx)
	nextMaya()
	nextArjun := arjun.stream(ctx)
	nextArjun()
	maya.want(204, "POST", "/api/game/join", nil)
	arjun.want(204, "POST", "/api/game/join", nil)

	if out := visitor.want(401, "POST", "/api/game/theme", map[string]any{"theme": "neon-night"}); out["error"] != "no_session" {
		t.Fatalf("visitor: %v", out)
	}
	if out := arjun.want(403, "POST", "/api/game/theme", map[string]any{"theme": "neon-night"}); out["error"] != "not_starter" ||
		!strings.Contains(out["message"].(string), "Maya") {
		t.Fatalf("Arjun: %v", out)
	}
	if out := maya.want(400, "POST", "/api/game/theme", map[string]any{"theme": "nope"}); out["error"] != "invalid_request" {
		t.Fatalf("unknown theme: %v", out)
	}
	maya.want(400, "POST", "/api/game/theme", "not json")
	maya.want(204, "POST", "/api/game/theme", map[string]any{"theme": "neon-night"})
	var v map[string]any
	for v = nextArjun(); v["theme"] != "neon-night"; v = nextArjun() {
	}
	if v["themeHolder"] != v["players"].([]any)[0].(map[string]any)["id"] {
		t.Fatalf("themeHolder %v, want Maya", v["themeHolder"])
	}
}
