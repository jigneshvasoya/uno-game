// Package smoke checks in a few seconds that a server is up and its main parts
// answer. It changes nothing, so it can run against the game people play on.
package smoke

import (
	"bufio"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"regexp"
	"strings"
	"testing"
	"time"

	"github.com/jigneshvasoya/uno-game/code/internal/server"
	"github.com/jigneshvasoya/uno-game/code/internal/theme"
	"github.com/jigneshvasoya/uno-game/code/web"
)

// baseURL is BASE_URL when set, or a local server started for the test.
func baseURL(t *testing.T) string {
	t.Helper()
	if base := os.Getenv("BASE_URL"); base != "" {
		return strings.TrimSuffix(base, "/")
	}
	h, err := server.New(server.Options{Client: web.Dist()})
	if err != nil {
		t.Fatal(err)
	}
	ts := httptest.NewServer(h)
	t.Cleanup(ts.Close)
	return ts.URL
}

var client = &http.Client{Timeout: 5 * time.Second}

func TestServerIsHealthy(t *testing.T) {
	resp, err := client.Get(baseURL(t) + "/healthz")
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("status = %d, want 200", resp.StatusCode)
	}
}

func TestHomePageLoads(t *testing.T) {
	resp, err := client.Get(baseURL(t) + "/")
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	body, _ := io.ReadAll(resp.Body)
	if resp.StatusCode != http.StatusOK || !strings.Contains(strings.ToLower(string(body)), "<html") {
		t.Fatalf("GET / = %d, want an HTML page", resp.StatusCode)
	}
}

// stackURL is BASE_URL. The tests that need the built client or the database
// are skipped without it.
func stackURL(t *testing.T) string {
	t.Helper()
	base := os.Getenv("BASE_URL")
	if base == "" {
		t.Skip("BASE_URL not set")
	}
	return strings.TrimSuffix(base, "/")
}

// send makes a request and returns the status and the body.
func send(t *testing.T, method, url string) (int, string) {
	t.Helper()
	req, err := http.NewRequest(method, url, nil)
	if err != nil {
		t.Fatal(err)
	}
	resp, err := client.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		t.Fatal(err)
	}
	return resp.StatusCode, string(body)
}

// The built image serves the real client, with the scripts and styles its
// page asks for (DES-003, Testing).
func TestWebClientLoadsWithItsScriptsAndStyles(t *testing.T) {
	base := stackURL(t)
	_, page := send(t, http.MethodGet, base+"/")
	if strings.Contains(page, "not built into this server") || !strings.Contains(page, `id="root"`) {
		t.Fatal("GET / served the placeholder, not the client")
	}
	files := regexp.MustCompile(`(?:src|href)="(/assets/[^"]+)"`).FindAllStringSubmatch(page, -1)
	if len(files) < 2 {
		t.Fatalf("the page asks for %d files, want at least a script and a style sheet", len(files))
	}
	for _, f := range files {
		// A missing file would answer with the page itself.
		if status, body := send(t, http.MethodGet, base+f[1]); status != http.StatusOK || strings.Contains(body, `id="root"`) {
			t.Errorf("GET %s = %d, want the file", f[1], status)
		}
	}
	if status, _ := send(t, http.MethodGet, base+"/fonts/fredoka-600.woff2"); status != http.StatusOK {
		t.Errorf("the font answers %d, want 200", status)
	}
	if status, body := send(t, http.MethodGet, base+"/games/1"); status != http.StatusOK || body != page {
		t.Errorf("GET /games/1 = %d, want the client's page", status)
	}
}

// REQ-010-AC6: cards are never blank, whatever the theme.
func TestCardPicturesLoadInEveryTheme(t *testing.T) {
	base := stackURL(t)
	for _, id := range theme.IDs {
		t.Run(id, func(t *testing.T) {
			folder := "/themes/" + id
			if id == theme.Default {
				folder = "/cards"
			}
			for _, card := range []string{"red-7", "blue-draw-2", "wild-draw-4", "back"} {
				path := folder + "/" + card + ".svg"
				if status, body := send(t, http.MethodGet, base+path); status != http.StatusOK || !strings.Contains(body, "<svg") {
					t.Errorf("GET %s = %d, want a picture", path, status)
				}
			}
		})
	}
}

// REQ-003-AC3: the ranking and history answer from the database. They answer
// 401 when an admin has turned the public history off (REQ-013-AC10).
func TestHistoryAndRankingAnswer(t *testing.T) {
	base := stackURL(t)
	for _, path := range []string{"/api/games", "/api/ranking"} {
		if status, body := send(t, http.MethodGet, base+path); status != http.StatusOK && status != http.StatusUnauthorized {
			t.Errorf("GET %s = %d %s, want 200 or 401", path, status, body)
		}
	}
}

// REQ-002, REQ-012-AC2: nothing can be changed, and no admin page opened,
// without signing in.
func TestPlayingAndTheAdminAreaNeedASignIn(t *testing.T) {
	base := stackURL(t)
	for _, r := range []struct{ method, path string }{
		{http.MethodGet, "/api/session"},
		{http.MethodPost, "/api/game/join"},
		{http.MethodPost, "/api/game/start"},
		{http.MethodPost, "/api/game/actions"},
		{http.MethodGet, "/api/admin/users"},
		{http.MethodGet, "/api/admin/activity"},
	} {
		if status, body := send(t, r.method, base+r.path); status != http.StatusUnauthorized || !strings.Contains(body, `"no_session"`) {
			t.Errorf("%s %s = %d %s, want 401 no_session", r.method, r.path, status, body)
		}
	}
}

// Visitors get the table view without signing in (REQ-003-AC3, DES-001).
func TestVisitorsGetTheLiveTable(t *testing.T) {
	req, _ := http.NewRequest(http.MethodGet, stackURL(t)+"/api/events", nil)
	resp, err := client.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	// The account comes first, then the features and the table (DES-005).
	want := []string{"event: account", "data: null", "event: features", "event: view"}
	sc := bufio.NewScanner(resp.Body)
	for len(want) > 0 && sc.Scan() {
		if sc.Text() == want[0] {
			want = want[1:]
		}
	}
	if len(want) > 0 {
		t.Fatalf("the stream ended before %q (%v)", want[0], sc.Err())
	}
}
