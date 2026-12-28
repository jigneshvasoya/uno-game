// Package uat checks acceptance criteria through the HTTP API with several
// players, against a running server named by BASE_URL (DES-003, Testing).
// The tests play on the site's one table, so they skip unless it is empty,
// and end their game before finishing. They sign up new players, whom an
// admin accepts, so they also need UAT_ADMIN_NAME and UAT_ADMIN_PASSWORD.
//
// Run them against a throwaway stack only: they leave accounts behind and
// switch features off and on.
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
	"strings"
	"testing"
	"time"
)

type player struct {
	t     *testing.T
	base  string
	name  string
	c     *http.Client
	views chan map[string]any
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

func baseURL(t *testing.T) string {
	t.Helper()
	base := os.Getenv("BASE_URL")
	if base == "" {
		t.Skip("BASE_URL not set")
	}
	return strings.TrimSuffix(base, "/")
}

func newPlayer(t *testing.T, base, name string) *player {
	t.Helper()
	jar, _ := cookiejar.New(nil)
	p := &player{t: t, base: base, name: name, c: &http.Client{Jar: jar, Timeout: 10 * time.Second}}
	return p
}

func (p *player) call(method, path string, body any) (int, map[string]any) {
	p.t.Helper()
	var r io.Reader
	if body != nil {
		data, _ := json.Marshal(body)
		r = strings.NewReader(string(data))
	}
	req, _ := http.NewRequest(method, p.base+path, r)
	req.Header.Set("Content-Type", "application/json")
	resp, err := p.c.Do(req)
	if err != nil {
		p.t.Fatal(err)
	}
	defer resp.Body.Close()
	var out map[string]any
	_ = json.NewDecoder(resp.Body).Decode(&out)
	return resp.StatusCode, out
}

func (p *player) want(status int, method, path string, body any) map[string]any {
	p.t.Helper()
	got, out := p.call(method, path, body)
	if got != status {
		p.t.Fatalf("%s: %s %s = %d %v, want %d", p.name, method, path, got, out, status)
	}
	return out
}

func (p *player) wantCode(status int, code, method, path string, body any) {
	p.t.Helper()
	if out := p.want(status, method, path, body); out["error"] != code {
		p.t.Fatalf("%s: %s %s gave %v, want %s", p.name, method, path, out, code)
	}
}

// open starts the player's event stream.
func (p *player) open(ctx context.Context) {
	p.t.Helper()
	req, _ := http.NewRequestWithContext(ctx, http.MethodGet, p.base+"/api/events", nil)
	stream := &http.Client{Jar: p.c.Jar}
	resp, err := stream.Do(req)
	if err != nil {
		p.t.Fatal(err)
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
	p.t.Helper()
	deadline := time.After(5 * time.Second)
	for {
		select {
		case v := <-p.views:
			if ok(v) {
				return v
			}
		case <-deadline:
			p.t.Fatalf("%s never saw %s", p.name, what)
			return nil
		}
	}
}

func count(v map[string]any) int { return len(v["players"].([]any)) }

// next waits for the next value on one of the stream's channels.
func (p *player) next(what string, c chan map[string]any) map[string]any {
	p.t.Helper()
	select {
	case v := <-c:
		return v
	case <-time.After(5 * time.Second):
		p.t.Fatalf("%s never got %s", p.name, what)
		return nil
	}
}

// ended waits for the server to end the stream.
func (p *player) ended() {
	p.t.Helper()
	select {
	case <-p.done:
	case <-time.After(5 * time.Second):
		p.t.Fatalf("%s: the stream was not ended", p.name)
	}
}

// newAdmin signs in the admin that the environment names, and opens the
// admin area. It skips the test without one.
func newAdmin(t *testing.T, base string) *player {
	t.Helper()
	name, pw := os.Getenv("UAT_ADMIN_NAME"), os.Getenv("UAT_ADMIN_PASSWORD")
	if name == "" || pw == "" {
		t.Skip("UAT_ADMIN_NAME and UAT_ADMIN_PASSWORD not set")
	}
	p := newPlayer(t, base, name)
	p.want(200, "POST", "/api/session", login(name, pw))
	p.want(204, "POST", "/api/admin/session", map[string]string{"password": pw})
	return p
}

// user returns the path of an admin's action on another player.
func (p *player) user(action string) string {
	p.t.Helper()
	return fmt.Sprintf("/api/admin/users/%.0f/%s", p.want(200, "GET", "/api/session", nil)["id"], action)
}

func unique(name string) string { return fmt.Sprintf("%s%d", name, time.Now().UnixNano()%1_000_000) }

// signUp creates a player with a unique name, whom admin accepts, and opens
// their stream.
func signUp(t *testing.T, ctx context.Context, admin *player, name string) *player {
	t.Helper()
	p := newPlayer(t, admin.base, unique(name))
	p.wantCode(404, "unknown_name", "POST", "/api/session", login(p.name, password)) // REQ-004-AC5
	p.want(201, "POST", "/api/players", login(p.name, password))
	admin.want(204, "POST", p.user("accept"), nil)
	p.open(ctx)
	return p
}

func TestGameAcceptance(t *testing.T) {
	base := baseURL(t)
	admin := newAdmin(t, base)
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	visitor := newPlayer(t, base, "visitor")
	visitor.open(ctx)
	first := visitor.until("a view", func(map[string]any) bool { return true })
	if first["state"] != "waiting" || count(first) != 0 {
		t.Skip("the table is in use; UAT needs an empty table")
	}

	maya := signUp(t, ctx, admin, "Maya")
	arjun := signUp(t, ctx, admin, "Arjun")
	sofia := signUp(t, ctx, admin, "Sofia")
	late := signUp(t, ctx, admin, "Late")

	// REQ-004-AC2: a wrong password is refused.
	other := newPlayer(t, base, maya.name)
	other.wantCode(401, "wrong_password", "POST", "/api/session", login(maya.name, wrongPassword))

	// REQ-001-AC1, AC2: players join and see each other without refreshing.
	maya.want(204, "POST", "/api/game/join", nil)
	// REQ-001-AC7: fewer than 2 players cannot start.
	maya.wantCode(409, "not_enough_players", "POST", "/api/game/start", nil)
	arjun.want(204, "POST", "/api/game/join", nil)
	sofia.want(204, "POST", "/api/game/join", nil)
	maya.until("three players", func(v map[string]any) bool { return count(v) == 3 })

	// REQ-001-AC6: only the first player can start.
	arjun.wantCode(403, "not_starter", "POST", "/api/game/start", nil)
	maya.want(204, "POST", "/api/game/start", nil)
	v := arjun.until("the game start", func(v map[string]any) bool { return v["state"] == "playing" })

	// REQ-001-AC3: nobody joins a started game.
	late.wantCode(409, "game_started", "POST", "/api/game/join", nil)
	// REQ-001-AC4: a returning player keeps their seat.
	arjun.want(204, "POST", "/api/game/join", nil)

	// REQ-002-AC4: a view holds only the viewer's own hand.
	for _, p := range v["players"].([]any) {
		if _, ok := p.(map[string]any)["hand"]; ok {
			t.Fatal("a player's hand is in another player's view")
		}
	}
	if you := v["you"].(map[string]any); len(you["hand"].([]any)) < 7 {
		t.Fatalf("Arjun's hand: %v", you["hand"])
	}

	// REQ-002-AC2: a player out of turn is refused.
	turn := v["turn"].(float64)
	waiting := map[float64]*player{}
	for _, p := range []*player{maya, arjun, sofia} {
		id := p.want(200, "GET", "/api/session", nil)["id"].(float64)
		waiting[id] = p
	}
	var notTurn *player
	for id, p := range waiting {
		if id != turn {
			notTurn = p
			break
		}
	}
	notTurn.wantCode(409, "not_your_turn", "POST", "/api/game/actions", map[string]any{"type": "draw", "version": v["version"]})

	// REQ-007-AC6, AC1: any player pauses, and everyone sees it.
	sofia.want(204, "POST", "/api/game/pause", nil)
	maya.until("the pause", func(v map[string]any) bool { return v["state"] == "paused" })
	// REQ-007-AC2: no moves while paused.
	waiting[turn].wantCode(409, "game_paused", "POST", "/api/game/actions", map[string]any{"type": "draw", "version": v["version"]})
	// REQ-007-AC5: nobody joins a paused game.
	late.wantCode(409, "game_started", "POST", "/api/game/join", nil)
	// REQ-007-AC7: only the starter resumes.
	sofia.wantCode(403, "not_starter", "POST", "/api/game/resume", nil)
	maya.want(204, "POST", "/api/game/resume", nil)
	arjun.until("the resume", func(v map[string]any) bool { return v["state"] == "playing" })

	// REQ-002-AC6: leaving pauses the game and keeps the seat.
	arjun.want(204, "POST", "/api/game/leave", nil)
	p := maya.until("Arjun leaving", func(v map[string]any) bool { return v["state"] == "paused" })
	if p["pauseReason"] != "left" || count(p) != 3 {
		t.Fatalf("after leaving: %v", p)
	}

	// REQ-007-AC11: only the starter ends the game, and it ends without a winner.
	sofia.wantCode(403, "not_starter", "POST", "/api/game/end", nil)
	maya.want(204, "POST", "/api/game/end", nil)
	end := visitor.until("the end", func(v map[string]any) bool { return v["state"] == "waiting" && v["ended"] != nil })
	if e, _ := end["ended"].(map[string]any); e == nil || e["reason"] != "ended" {
		t.Fatalf("ended: %v", end)
	}
	// REQ-001-AC9: the next game can be joined.
	late.want(204, "POST", "/api/game/join", nil)
	late.want(204, "POST", "/api/game/leave", nil)
}
