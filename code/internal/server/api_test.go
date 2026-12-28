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

	"github.com/jigneshvasoya/uno-game/code/internal/game"
	"github.com/jigneshvasoya/uno-game/code/internal/store"
	"github.com/jigneshvasoya/uno-game/code/internal/table"
)

// fakeStore keeps players, sessions and the current game in memory. History
// queries return what FinishGame recorded, without ranking logic, which
// internal/store tests against PostgreSQL.
type fakeStore struct {
	mu       sync.Mutex
	players  []store.Player
	sessions map[string]int64
	current  []byte
	version  int64
	finished int64
	themes   map[int64]string
}

func newFakeStore() *fakeStore {
	return &fakeStore{sessions: map[string]int64{}, themes: map[int64]string{}}
}

func (f *fakeStore) Ping(context.Context) error { return nil }

func (f *fakeStore) CreatePlayer(_ context.Context, name, hash string) (store.Player, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	for _, p := range f.players {
		if strings.EqualFold(p.Name, name) {
			return store.Player{}, store.ErrNameTaken
		}
	}
	p := store.Player{ID: int64(len(f.players) + 1), Name: name, PinHash: hash}
	f.players = append(f.players, p)
	return p, nil
}

func (f *fakeStore) PlayerByName(_ context.Context, name string) (store.Player, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	for _, p := range f.players {
		if strings.EqualFold(p.Name, name) {
			return p, nil
		}
	}
	return store.Player{}, store.ErrNotFound
}

func (f *fakeStore) CreateSession(_ context.Context, hash string, id int64, _ time.Time) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.sessions[hash] = id
	return nil
}

func (f *fakeStore) SessionPlayer(_ context.Context, hash string, _ time.Time) (store.Player, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	id, ok := f.sessions[hash]
	if !ok {
		return store.Player{}, store.ErrNotFound
	}
	return f.players[id-1], nil
}

func (f *fakeStore) DeleteSession(_ context.Context, hash string, _ time.Time) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	delete(f.sessions, hash)
	return nil
}

func (f *fakeStore) Games(context.Context, int64, int) ([]store.GameSummary, bool, error) {
	return []store.GameSummary{}, false, nil
}

func (f *fakeStore) Game(_ context.Context, id int64) (store.GameDetail, error) {
	if id > f.finished {
		return store.GameDetail{}, store.ErrNotFound
	}
	return store.GameDetail{ID: id, Results: []store.GameResult{}}, nil
}

func (f *fakeStore) PlayerSummary(_ context.Context, id int64) (store.PlayerSummary, error) {
	return store.PlayerSummary{}, store.ErrNotFound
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

// newGameServer starts a server with a fake store and a real table.
func newGameServer(t *testing.T) *httptest.Server {
	t.Helper()
	st := newFakeStore()
	tb, err := table.New(context.Background(), st, table.RealClock{}, rand.New(rand.NewPCG(5, 6)), game.DefaultSettings())
	if err != nil {
		t.Fatal(err)
	}
	ts := httptest.NewServer(newHandler(t, Options{Store: st, Table: tb, KeepAlive: 20 * time.Millisecond}))
	t.Cleanup(ts.Close)
	return ts
}

// browser is one player's browser, with its own cookies.
type browser struct {
	t    *testing.T
	base string
	c    *http.Client
}

func newBrowser(t *testing.T, ts *httptest.Server) *browser {
	jar, _ := cookiejar.New(nil)
	return &browser{t: t, base: ts.URL, c: &http.Client{Jar: jar}}
}

// call sends a request and returns the status and the decoded body.
func (b *browser) call(method, path string, body any) (int, map[string]any) {
	b.t.Helper()
	var r io.Reader
	if body != nil {
		data, _ := json.Marshal(body)
		r = strings.NewReader(string(data))
	}
	req, _ := http.NewRequest(method, b.base+path, r)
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

// stream opens the event stream and returns a function that waits for the
// next view.
func (b *browser) stream(ctx context.Context) func() map[string]any {
	b.t.Helper()
	req, _ := http.NewRequestWithContext(ctx, http.MethodGet, b.base+"/api/events", nil)
	resp, err := b.c.Do(req)
	if err != nil {
		b.t.Fatal(err)
	}
	if ct := resp.Header.Get("Content-Type"); ct != "text/event-stream" {
		b.t.Fatalf("Content-Type = %q", ct)
	}
	views := make(chan map[string]any, 100)
	go func() {
		defer resp.Body.Close()
		sc := bufio.NewScanner(resp.Body)
		sc.Buffer(make([]byte, 64<<10), 1<<20)
		for sc.Scan() {
			if data, ok := strings.CutPrefix(sc.Text(), "data: "); ok {
				var v map[string]any
				if json.Unmarshal([]byte(data), &v) == nil {
					views <- v
				}
			}
		}
		close(views)
	}()
	return func() map[string]any {
		select {
		case v := <-views:
			return v
		case <-time.After(3 * time.Second):
			b.t.Fatal("no view within 3 seconds")
			return nil
		}
	}
}

func pin(n string) map[string]string { return map[string]string{"name": n, "pin": "123456"} }

// REQ-004-AC5: a new name is never created by signing in.
func TestSignInAndCreate(t *testing.T) {
	ts := newGameServer(t)
	b := newBrowser(t, ts)
	b.want(401, "GET", "/api/session", nil)
	if out := b.want(404, "POST", "/api/session", pin("Maya")); out["error"] != "unknown_name" {
		t.Fatalf("body %v", out)
	}
	b.want(201, "POST", "/api/players", pin("Maya"))
	if out := b.want(200, "GET", "/api/session", nil); out["name"] != "Maya" {
		t.Fatalf("session %v", out)
	}
	// REQ-004 decisions: names ignore case.
	b.want(409, "POST", "/api/players", pin("maya"))
	b.want(204, "DELETE", "/api/session", nil)
	b.want(401, "GET", "/api/session", nil)
	// REQ-004-AC4: another device signs in with the same name and PIN.
	other := newBrowser(t, ts)
	if out := other.want(200, "POST", "/api/session", pin("MAYA")); out["name"] != "Maya" {
		t.Fatalf("sign in %v", out)
	}
}

func TestInputChecks(t *testing.T) {
	ts := newGameServer(t)
	b := newBrowser(t, ts)
	for _, tc := range []struct {
		name, pin, code string
	}{
		{"", "123456", "invalid_name"},
		{strings.Repeat("a", 21), "123456", "invalid_name"},
		{"<b>x</b>", "123456", "invalid_name"},
		{"Maya", "12345", "invalid_pin"},
		{"Maya", "12345a", "invalid_pin"},
	} {
		if out := b.want(400, "POST", "/api/players", map[string]string{"name": tc.name, "pin": tc.pin}); out["error"] != tc.code {
			t.Errorf("%q/%q: %v, want %s", tc.name, tc.pin, out, tc.code)
		}
	}
}

// REQ-004-AC2, AC3
func TestWrongPinLocksName(t *testing.T) {
	ts := newGameServer(t)
	b := newBrowser(t, ts)
	b.want(201, "POST", "/api/players", pin("Maya"))
	wrong := map[string]string{"name": "Maya", "pin": "000000"}
	for i := 0; i < lockAfter; i++ {
		if out := b.want(401, "POST", "/api/session", wrong); out["error"] != "wrong_pin" {
			t.Fatalf("attempt %d: %v", i+1, out)
		}
	}
	if out := b.want(429, "POST", "/api/session", pin("Maya")); out["error"] != "too_many_attempts" {
		t.Fatalf("right PIN while locked: %v", out)
	}
}

func TestLimiterExpires(t *testing.T) {
	now := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	l := newLimiter(func() time.Time { return now })
	for i := 0; i < lockAfter; i++ {
		l.begin("Maya", "1.2.3.4").wrong()
	}
	if l.begin("maya", "5.6.7.8") != nil {
		t.Fatal("name not locked after 5 wrong PINs")
	}
	now = now.Add(lockFor)
	if l.begin("Maya", "1.2.3.4") == nil {
		t.Fatal("still locked after 15 minutes")
	}
}

// Sign-ins that were not wrong PINs must not use up tries or memory.
func TestLimiterTakesBackTries(t *testing.T) {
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
			t.Fatal("a right PIN did not reset the name's wrong tries")
		}
	}
}

func TestOriginChecked(t *testing.T) {
	ts := newGameServer(t)
	req, _ := http.NewRequest("POST", ts.URL+"/api/players", strings.NewReader(`{"name":"Maya","pin":"123456"}`))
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

func TestSignedInRoutesNeedSession(t *testing.T) {
	ts := newGameServer(t)
	b := newBrowser(t, ts)
	if out := b.want(401, "POST", "/api/game/join", nil); out["error"] != "no_session" {
		t.Fatalf("join without session: %v", out)
	}
}

// REQ-001-AC1, AC2, REQ-002-AC1, AC4 over HTTP: players see each other join
// and play without refreshing, and never see another hand.
func TestTwoPlayersOverHTTP(t *testing.T) {
	ts := newGameServer(t)
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	maya, arjun, visitor := newBrowser(t, ts), newBrowser(t, ts), newBrowser(t, ts)
	maya.want(201, "POST", "/api/players", pin("Maya"))
	arjun.want(201, "POST", "/api/players", pin("Arjun"))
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
func TestThemeOverHTTP(t *testing.T) {
	ts := newGameServer(t)
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	maya, arjun, visitor := newBrowser(t, ts), newBrowser(t, ts), newBrowser(t, ts)
	maya.want(201, "POST", "/api/players", pin("Maya"))
	arjun.want(201, "POST", "/api/players", pin("Arjun"))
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
