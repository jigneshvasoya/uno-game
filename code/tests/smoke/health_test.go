package smoke

import (
	"bufio"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/jigneshvasoya/uno-game/code/internal/server"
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

// The built image serves the real client and its card images (DES-003,
// Testing). Checked only against a running stack.
func TestClientIsBuiltIn(t *testing.T) {
	base := os.Getenv("BASE_URL")
	if base == "" {
		t.Skip("BASE_URL not set")
	}
	base = strings.TrimSuffix(base, "/")
	resp, err := client.Get(base + "/")
	if err != nil {
		t.Fatal(err)
	}
	body, _ := io.ReadAll(resp.Body)
	resp.Body.Close()
	if strings.Contains(string(body), "not built into this server") || !strings.Contains(string(body), `id="root"`) {
		t.Fatalf("GET / served the placeholder, not the client")
	}
	for _, path := range []string{"/cards/red-7.svg", "/cards/back.svg", "/fonts/fredoka-600.woff2", "/games/1"} {
		resp, err := client.Get(base + path)
		if err != nil {
			t.Fatal(err)
		}
		resp.Body.Close()
		if resp.StatusCode != http.StatusOK {
			t.Errorf("GET %s = %d, want 200", path, resp.StatusCode)
		}
	}
}

// Visitors get the table view without signing in (REQ-003-AC3, DES-001).
func TestEventStreamAndRankingOpen(t *testing.T) {
	base := os.Getenv("BASE_URL")
	if base == "" {
		t.Skip("BASE_URL not set")
	}
	base = strings.TrimSuffix(base, "/")
	resp, err := client.Get(base + "/api/ranking")
	if err != nil {
		t.Fatal(err)
	}
	resp.Body.Close()
	// 401 when an admin has turned the public history off (REQ-013-AC10).
	if resp.StatusCode != http.StatusOK && resp.StatusCode != http.StatusUnauthorized {
		t.Fatalf("GET /api/ranking = %d", resp.StatusCode)
	}
	req, _ := http.NewRequest(http.MethodGet, base+"/api/events", nil)
	stream := &http.Client{Timeout: 5 * time.Second}
	resp, err = stream.Do(req)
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
