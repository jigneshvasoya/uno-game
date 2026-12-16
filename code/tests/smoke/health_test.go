package smoke

import (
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
