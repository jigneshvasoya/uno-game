package server

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"

	"github.com/jigneshvasoya/uno-game/code/internal/store"
)

// REQ-003-AC1, AC2, AC3, REQ-005-AC1: the pages about finished games, for
// visitors. What they hold is tested with PostgreSQL in internal/store.
func TestHistoryPagesOpenForVisitors(t *testing.T) {
	ts := newGameServer(t)
	newBrowser(t, ts).play("Maya")
	ts.store.finished = 1
	visitor := newBrowser(t, ts)
	for path, field := range map[string]string{
		"/api/games": "games", "/api/games?before=5": "games", "/api/games/1": "results",
		"/api/players/1": "name", "/api/ranking": "players",
	} {
		if out := visitor.want(200, "GET", path, nil); out[field] == nil {
			t.Errorf("GET %s = %v, want %q in it", path, out, field)
		}
	}
	if ts.store.before != 5 {
		t.Errorf("the page of older games starts before game %d, want 5", ts.store.before)
	}
}

func TestHistoryRefusesPagesThatDoNotExist(t *testing.T) {
	ts := newGameServer(t)
	visitor := newBrowser(t, ts)
	for _, tc := range []struct {
		what, path string
		status     int
		code       string
	}{
		{"a game that was never played", "/api/games/99", 404, "not_found"},
		{"a game number that is not a number", "/api/games/x", 404, "not_found"},
		{"a negative game number", "/api/games/-1", 404, "not_found"},
		{"a player nobody knows", "/api/players/99", 404, "not_found"},
		{"a player number that is not a number", "/api/players/x", 404, "not_found"},
		{"older games before something that is not a number", "/api/games?before=x", 400, "invalid_request"},
		{"older games before game 0", "/api/games?before=0", 400, "invalid_request"},
	} {
		t.Run(tc.what, func(t *testing.T) {
			visitor.wantCode(tc.status, tc.code, "GET", tc.path, nil)
		})
	}
}

// downStore is a store whose database cannot be reached.
type downStore struct{ *fakeStore }

func (downStore) PlayerByName(context.Context, string) (store.Player, error) {
	return store.Player{}, errBroken
}

func (downStore) Games(context.Context, int64, int) ([]store.GameSummary, bool, error) {
	return nil, false, errBroken
}

func (downStore) Game(context.Context, int64) (store.GameDetail, error) {
	return store.GameDetail{}, errBroken
}

func (downStore) PlayerSummary(context.Context, int64) (store.PlayerSummary, error) {
	return store.PlayerSummary{}, errBroken
}

func (downStore) Ranking(context.Context) ([]store.RankedPlayer, error) { return nil, errBroken }

// DES-001, Errors: a database that is down is "try again", never "wrong
// password" or "not found", and its error text stays on the server.
func TestPlayersAreAskedToTryAgainWhenTheDatabaseIsDown(t *testing.T) {
	ts := newGameServer(t)
	h := newHandler(t, Options{Store: downStore{ts.store}, Table: ts.table, Features: ts.features})
	credentials := `{"name":"Maya","password":"` + testPassword + `"}`
	for what, request := range map[string]string{
		"signing in":              "POST /api/session",
		"signing up":              "POST /api/players",
		"opening the history":     "GET /api/games",
		"opening a finished game": "GET /api/games/1",
		"opening a player's page": "GET /api/players/1",
		"opening the ranking":     "GET /api/ranking",
	} {
		t.Run(what, func(t *testing.T) {
			method, path, _ := strings.Cut(request, " ")
			rec := httptest.NewRecorder()
			req := httptest.NewRequest(method, path, strings.NewReader(credentials))
			h.ServeHTTP(rec, req)
			body := rec.Body.String()
			if rec.Code != http.StatusServiceUnavailable || !strings.Contains(body, `"unavailable"`) || strings.Contains(body, errBroken.Error()) {
				t.Errorf("%s = %d %s, want 503 unavailable", request, rec.Code, body)
			}
		})
	}
}

// REQ-004: names are unique, also when two people choose one at the same
// moment.
func TestOnlyOneOfTwoSignUpsAtOnceGetsTheName(t *testing.T) {
	ts := newGameServer(t)
	var both sync.WaitGroup
	both.Add(2)
	ts.store.onCreate = func() { both.Done(); both.Wait() } // both passed the first check of the name
	codes := make(chan int, 2)
	for range 2 {
		b := newBrowser(t, ts)
		go func() {
			resp, err := b.c.Post(ts.URL+"/api/players", "application/json", strings.NewReader(`{"name":"Maya","password":"`+testPassword+`"}`))
			if err != nil {
				codes <- 0
				return
			}
			resp.Body.Close()
			codes <- resp.StatusCode
		}()
	}
	if a, b := <-codes, <-codes; a+b != http.StatusCreated+http.StatusConflict {
		t.Errorf("answers %d and %d, want one 201 and one 409", a, b)
	}
}
