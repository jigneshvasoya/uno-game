package server

import (
	"bufio"
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"testing/fstest"
	"time"

	"github.com/gin-gonic/gin"
)

func init() { gin.SetMode(gin.TestMode) }

func newHandler(t *testing.T, opts Options) http.Handler {
	t.Helper()
	h, err := New(opts)
	if err != nil {
		t.Fatal(err)
	}
	return h
}

func do(h http.Handler, method, target string, body io.Reader) *httptest.ResponseRecorder {
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest(method, target, body))
	return rec
}

func TestHealthz(t *testing.T) {
	h := newHandler(t, Options{})
	for method, want := range map[string]int{
		http.MethodGet:  http.StatusOK,
		http.MethodPost: http.StatusMethodNotAllowed,
	} {
		if rec := do(h, method, "/healthz", nil); rec.Code != want {
			t.Errorf("%s /healthz = %d, want %d", method, rec.Code, want)
		}
	}
}

type fakeDB struct{ err error }

func (f fakeDB) Ping(context.Context) error { return f.err }

func TestHealthzChecksDatabase(t *testing.T) {
	for _, tc := range []struct {
		db   fakeDB
		want int
	}{
		{fakeDB{}, http.StatusOK},
		{fakeDB{errors.New("down")}, http.StatusServiceUnavailable},
	} {
		if rec := do(newHandler(t, Options{DB: tc.db}), http.MethodGet, "/healthz", nil); rec.Code != tc.want {
			t.Errorf("db err %v: /healthz = %d, want %d", tc.db.err, rec.Code, tc.want)
		}
	}
}

func TestRejectsUntrustedProxyConfig(t *testing.T) {
	if _, err := New(Options{TrustedProxies: []string{"not-an-ip"}}); err == nil {
		t.Error("New accepted an invalid trusted proxy")
	}
}

// Every route in DES-001, Interfaces, exists. Until implemented, each answers
// 501 with the error body from DES-001, Errors.
func TestDesignedRoutesAreStubbed(t *testing.T) {
	h := newHandler(t, Options{})
	routes := []string{
		"POST /api/players", "POST /api/session", "DELETE /api/session",
		"GET /api/games", "GET /api/games/1", "GET /api/players/1", "GET /api/ranking",
		"POST /api/game/join", "POST /api/game/leave", "POST /api/game/start",
		"POST /api/game/pause", "POST /api/game/resume", "POST /api/game/end",
		"POST /api/game/actions",
	}
	for _, r := range routes {
		method, path, _ := strings.Cut(r, " ")
		rec := do(h, method, path, nil)
		if rec.Code != http.StatusNotImplemented {
			t.Errorf("%s = %d, want 501", r, rec.Code)
			continue
		}
		var body apiError
		if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil || body.Error == "" || body.Message == "" {
			t.Errorf("%s: body %q is not an error body", r, rec.Body.String())
		}
	}
}

func TestUnknownAPIPathIsJSON404(t *testing.T) {
	rec := do(newHandler(t, Options{}), http.MethodGet, "/api/nope", nil)
	if rec.Code != http.StatusNotFound || !strings.Contains(rec.Body.String(), `"not_found"`) {
		t.Errorf("GET /api/nope = %d %q, want 404 not_found", rec.Code, rec.Body.String())
	}
}

func TestWrongMethodOnAPIIs405(t *testing.T) {
	rec := do(newHandler(t, Options{}), http.MethodGet, "/api/game/join", nil)
	if rec.Code != http.StatusMethodNotAllowed {
		t.Errorf("GET /api/game/join = %d, want 405", rec.Code)
	}
}

func TestPlaceholderWithoutClient(t *testing.T) {
	rec := do(newHandler(t, Options{}), http.MethodGet, "/", nil)
	if rec.Code != http.StatusOK || !strings.Contains(rec.Body.String(), "not built") {
		t.Errorf("GET / = %d %q, want placeholder", rec.Code, rec.Body.String())
	}
}

func TestServesEmbeddedClient(t *testing.T) {
	client := fstest.MapFS{
		"index.html":    {Data: []byte("<p>app</p>")},
		"assets/app.js": {Data: []byte("console.log(1)")},
	}
	h := newHandler(t, Options{Client: client})
	for path, want := range map[string]string{
		"/":              "<p>app</p>",
		"/assets/app.js": "console.log(1)",
		"/history":       "<p>app</p>", // client-side route falls back to index.html
	} {
		rec := do(h, http.MethodGet, path, nil)
		if rec.Code != http.StatusOK || rec.Body.String() != want {
			t.Errorf("GET %s = %d %q, want 200 %q", path, rec.Code, rec.Body.String(), want)
		}
	}
	if rec := do(h, http.MethodPost, "/", nil); rec.Code != http.StatusNotFound {
		t.Errorf("POST / = %d, want 404", rec.Code)
	}
}

func TestBodyIsLimited(t *testing.T) {
	r := gin.New()
	r.Use(limitBody(maxBodyBytes))
	var readErr error
	r.POST("/x", func(c *gin.Context) { _, readErr = io.ReadAll(c.Request.Body) })
	do(r, http.MethodPost, "/x", strings.NewReader(strings.Repeat("a", maxBodyBytes+1)))
	var tooBig *http.MaxBytesError
	if !errors.As(readErr, &tooBig) {
		t.Errorf("reading an oversized body: err = %v, want MaxBytesError", readErr)
	}
}

func TestEventsSendsViewThenKeepAlive(t *testing.T) {
	ts := httptest.NewServer(newHandler(t, Options{KeepAlive: 20 * time.Millisecond}))
	defer ts.Close()
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	req, _ := http.NewRequestWithContext(ctx, http.MethodGet, ts.URL+"/api/events", nil)
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	if ct := resp.Header.Get("Content-Type"); ct != "text/event-stream" {
		t.Errorf("Content-Type = %q", ct)
	}
	sc := bufio.NewScanner(resp.Body)
	var lines []string
	for sc.Scan() {
		lines = append(lines, sc.Text())
		if strings.HasPrefix(sc.Text(), ": keep-alive") {
			break
		}
	}
	if len(lines) < 2 || lines[0] != "event: view" || !strings.HasPrefix(lines[1], "data: ") {
		t.Fatalf("stream began %q, want a view event", lines)
	}
	var view visitorView
	if err := json.Unmarshal([]byte(strings.TrimPrefix(lines[1], "data: ")), &view); err != nil {
		t.Fatal(err)
	}
	if view.State != "waiting" || view.Players == nil {
		t.Errorf("view = %+v, want waiting with an empty player list", view)
	}
	if !strings.HasPrefix(lines[len(lines)-1], ": keep-alive") {
		t.Error("no keep-alive comment")
	}
}
