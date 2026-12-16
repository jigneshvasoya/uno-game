package smoke

import (
	"net/http"
	"net/http/httptest"
	"os"
	"testing"
	"time"

	"github.com/jigneshvasoya/uno-game/code/internal/server"
)

func TestServerIsHealthy(t *testing.T) {
	base := os.Getenv("BASE_URL")
	if base == "" {
		ts := httptest.NewServer(server.New())
		defer ts.Close()
		base = ts.URL
	}
	client := &http.Client{Timeout: 5 * time.Second}
	resp, err := client.Get(base + "/healthz")
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("status = %d, want 200", resp.StatusCode)
	}
}
