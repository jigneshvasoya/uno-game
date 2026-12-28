// Package uat checks acceptance criteria through the HTTP API with several
// players, against a running server named by BASE_URL (DES-003, Testing).
// The tests play on the site's one table, so they skip unless it is empty,
// and leave it empty. They sign up new players, whom an admin accepts, so
// they also need UAT_ADMIN_NAME and UAT_ADMIN_PASSWORD.
//
// Run them against a throwaway stack only: they leave accounts behind and
// switch features off and on.
//
// Each test tells one story in steps. A step's name says what must be true
// and ends with its criteria, because the test report shows it as it is.
package uat

import (
	"bufio"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/cookiejar"
	"os"
	"reflect"
	"strings"
	"sync"
	"testing"
	"time"
)

// scenario is one test and the server it runs against. t is the test of the
// step that is running, so that a failure is reported on that step.
type scenario struct {
	t    *testing.T
	base string
	ctx  context.Context // ends with the test, and closes every stream
}

func newScenario(t *testing.T) *scenario {
	t.Helper()
	base := os.Getenv("BASE_URL")
	if base == "" {
		t.Skip("BASE_URL not set")
	}
	ctx, cancel := context.WithCancel(context.Background())
	t.Cleanup(cancel)
	return &scenario{t: t, base: strings.TrimSuffix(base, "/"), ctx: ctx}
}

// step runs one part of the story. The steps after it build on it, so the
// test stops when it fails.
func (s *scenario) step(name string, f func()) {
	outer := s.t
	outer.Helper()
	ok := outer.Run(name, func(t *testing.T) {
		s.t = t
		defer func() { s.t = outer }()
		f()
	})
	if !ok {
		outer.FailNow()
	}
}

// needEmptyTable skips the test when people are at the table. It returns a
// visitor who watches it.
func (s *scenario) needEmptyTable() *player {
	s.t.Helper()
	visitor := s.player("visitor")
	visitor.open()
	if v := visitor.until("a view", anyView); v["state"] != "waiting" || count(v) != 0 {
		s.t.Skip("the table is in use; UAT needs an empty table")
	}
	return visitor
}

type player struct {
	s     *scenario
	name  string
	c     *http.Client
	views chan map[string]any
	// close closes the stream, as closing the browser does.
	close context.CancelFunc
	// accounts and features hold the stream's other events. The stream is
	// closed when done is.
	accounts, features chan map[string]any
	done               chan struct{}
}

const (
	password      = "harbor mint 42"
	wrongPassword = "harbor mint 43"
)

func login(name, pw string) map[string]string { return map[string]string{"name": name, "password": pw} }

func (s *scenario) player(name string) *player {
	jar, _ := cookiejar.New(nil)
	return &player{s: s, name: name, c: &http.Client{Jar: jar, Timeout: 10 * time.Second}}
}

func (p *player) call(method, path string, body any) (int, map[string]any) {
	p.s.t.Helper()
	var r io.Reader
	if body != nil {
		data, _ := json.Marshal(body)
		r = strings.NewReader(string(data))
	}
	req, _ := http.NewRequest(method, p.s.base+path, r)
	req.Header.Set("Content-Type", "application/json")
	resp, err := p.c.Do(req)
	if err != nil {
		p.s.t.Error(err) // not Fatal: atOnce calls this outside the test's goroutine
		return 0, nil
	}
	defer resp.Body.Close()
	var out map[string]any
	_ = json.NewDecoder(resp.Body).Decode(&out)
	return resp.StatusCode, out
}

func (p *player) want(status int, method, path string, body any) map[string]any {
	p.s.t.Helper()
	got, out := p.call(method, path, body)
	if got != status {
		p.s.t.Fatalf("%s: %s %s = %d %v, want %d", p.name, method, path, got, out, status)
	}
	return out
}

func (p *player) wantCode(status int, code, method, path string, body any) {
	p.s.t.Helper()
	if out := p.want(status, method, path, body); out["error"] != code {
		p.s.t.Fatalf("%s: %s %s gave %v, want %s", p.name, method, path, out, code)
	}
}

// open starts the player's event stream.
func (p *player) open() {
	p.s.t.Helper()
	var ctx context.Context
	ctx, p.close = context.WithCancel(p.s.ctx)
	req, _ := http.NewRequestWithContext(ctx, http.MethodGet, p.s.base+"/api/events", nil)
	stream := &http.Client{Jar: p.c.Jar}
	resp, err := stream.Do(req)
	if err != nil {
		p.s.t.Fatal(err)
	}
	p.views = make(chan map[string]any, 200)
	p.accounts, p.features = make(chan map[string]any, 10), make(chan map[string]any, 10)
	p.done = make(chan struct{})
	byName := map[string]chan map[string]any{"view": p.views, "account": p.accounts, "features": p.features}
	done := p.done
	go func() {
		defer resp.Body.Close()
		defer close(done)
		event := ""
		sc := bufio.NewScanner(resp.Body)
		sc.Buffer(make([]byte, 64<<10), 1<<20)
		for sc.Scan() {
			if name, ok := strings.CutPrefix(sc.Text(), "event: "); ok {
				event = name
			}
			if data, ok := strings.CutPrefix(sc.Text(), "data: "); ok {
				var v map[string]any
				if json.Unmarshal([]byte(data), &v) == nil {
					byName[event] <- v
				}
			}
		}
	}()
}

// until waits for a view that satisfies ok.
func (p *player) until(what string, ok func(v map[string]any) bool) map[string]any {
	p.s.t.Helper()
	deadline := time.After(5 * time.Second)
	for {
		select {
		case v := <-p.views:
			if ok(v) {
				return v
			}
		case <-deadline:
			p.s.t.Fatalf("%s never saw %s", p.name, what)
			return nil
		}
	}
}

func anyView(map[string]any) bool { return true }

// is returns a check for a view in which a field has a value.
func is(field string, value any) func(map[string]any) bool {
	return func(v map[string]any) bool { return v[field] == value }
}

func count(v map[string]any) int { return len(v["players"].([]any)) }

// next waits for the next value on one of the stream's channels.
func (p *player) next(what string, c chan map[string]any) map[string]any {
	p.s.t.Helper()
	select {
	case v := <-c:
		return v
	case <-time.After(5 * time.Second):
		p.s.t.Fatalf("%s never got %s", p.name, what)
		return nil
	}
}

// ended waits for the server to end the stream.
func (p *player) ended() {
	p.s.t.Helper()
	select {
	case <-p.done:
	case <-time.After(5 * time.Second):
		p.s.t.Fatalf("%s: the stream was not ended", p.name)
	}
}

// admin signs in the admin that the environment names, and opens the admin
// area. It skips the test without one.
func (s *scenario) admin() *player {
	s.t.Helper()
	name, pw := os.Getenv("UAT_ADMIN_NAME"), os.Getenv("UAT_ADMIN_PASSWORD")
	if name == "" || pw == "" {
		s.t.Skip("UAT_ADMIN_NAME and UAT_ADMIN_PASSWORD not set")
	}
	p := s.player(name)
	p.want(200, "POST", "/api/session", login(name, pw))
	p.want(204, "POST", "/api/admin/session", map[string]string{"password": pw})
	return p
}

func (p *player) id() float64 {
	p.s.t.Helper()
	return p.want(200, "GET", "/api/session", nil)["id"].(float64)
}

// user returns the path of an admin's action on another player.
func (p *player) user(action string) string {
	p.s.t.Helper()
	return fmt.Sprintf("/api/admin/users/%.0f/%s", p.id(), action)
}

func unique(name string) string {
	return fmt.Sprintf("%s%d", name, time.Now().UnixNano()%1_000_000_000)
}

// signUp creates a player with a unique name, whom admin accepts, and opens
// their stream.
func (s *scenario) signUp(admin *player, name string) *player {
	s.t.Helper()
	p := s.player(unique(name))
	p.want(201, "POST", "/api/players", login(p.name, password))
	admin.want(204, "POST", p.user("accept"), nil)
	p.open()
	return p
}

// wantOnlyOwnCards checks that a view holds no other player's cards.
func wantOnlyOwnCards(t *testing.T, v map[string]any) {
	t.Helper()
	for _, p := range v["players"].([]any) {
		if _, ok := p.(map[string]any)["hand"]; ok {
			t.Fatal("a player's hand is in another player's view")
		}
	}
}

// wantSameGame checks that the viewer's hand, the piles, the color, the
// direction and the turn did not change between two views.
func wantSameGame(t *testing.T, before, after map[string]any) {
	t.Helper()
	hand := func(v map[string]any) any { return v["you"].(map[string]any)["hand"] }
	if !reflect.DeepEqual(hand(before), hand(after)) {
		t.Errorf("the hand changed from %v to %v", hand(before), hand(after))
	}
	for _, field := range []string{"turn", "direction", "color", "discard", "drawPile", "waitingFor"} {
		if before[field] != after[field] {
			t.Errorf("%s changed from %v to %v", field, before[field], after[field])
		}
	}
}

func connected(v map[string]any, name string) bool {
	for _, p := range v["players"].([]any) {
		if p := p.(map[string]any); p["name"] == name {
			return p["connected"] == true
		}
	}
	return false
}

func gamePath(id float64) string { return fmt.Sprintf("/api/games/%.0f", id) }

// atOnce sends n requests at the same moment and counts the answers by error
// code, with "" for success.
func atOnce(n int, send func(i int) (int, map[string]any)) map[string]int {
	codes := make([]string, n)
	start := make(chan struct{})
	var wg sync.WaitGroup
	for i := range n {
		wg.Add(1)
		go func() {
			defer wg.Done()
			<-start
			if status, out := send(i); status >= 300 {
				codes[i] = fmt.Sprint(out["error"])
			}
		}()
	}
	close(start)
	wg.Wait()
	counted := map[string]int{}
	for _, c := range codes {
		counted[c]++
	}
	return counted
}

// page returns the path of the player's summary.
func (p *player) page() string {
	p.s.t.Helper()
	return fmt.Sprintf("/api/players/%.0f", p.id())
}
