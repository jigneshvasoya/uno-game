package server

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"testing/fstest"
)

// SEC-016 (DES-001, Security, Browser rules)
func TestEveryAnswerTellsTheBrowserItsRules(t *testing.T) {
	h := newHandler(t, Options{Client: fstest.MapFS{"index.html": {Data: []byte("app")}}})
	for _, to := range []string{"GET /", "GET /healthz", "GET /history", "GET /api/games", "GET /api/none", "POST /", "PATCH /api/games"} {
		method, path, _ := strings.Cut(to, " ")
		got := do(h, method, path, nil).Header()
		for name, want := range map[string]string{
			"Content-Security-Policy": "script-src 'self'", "X-Frame-Options": "DENY", "X-Content-Type-Options": "nosniff",
			"Referrer-Policy": "no-referrer", "Cross-Origin-Opener-Policy": "same-origin",
			"Cross-Origin-Resource-Policy": "same-origin", "Permissions-Policy": "camera=()",
		} {
			if !strings.Contains(got.Get(name), want) {
				t.Errorf("%s: %s is %q, want %q", to, name, got.Get(name), want)
			}
		}
		if csp := got.Get("Content-Security-Policy"); strings.Contains(csp, "unsafe") || !strings.Contains(csp, "frame-ancestors 'none'") {
			t.Errorf("%s: policy %q", to, csp)
		}
	}
}

// Keeping a browser to HTTPS on localhost would break the plain port and
// other programs on the computer.
func TestOnlyARealDomainIsKeptToHTTPS(t *testing.T) {
	h := newHandler(t, Options{})
	for host, want := range map[string]bool{
		"uno.example": true, "uno.example:8443": true, "UNO.example.": true,
		"localhost": false, "localhost:8443": false, "LOCALHOST.:8443": false, "game.localhost": false,
		"127.0.0.1:8443": false, "[::1]:8443": false, "[::1]": false, "": false,
	} {
		for _, https := range []bool{true, false} {
			req := httptest.NewRequest(http.MethodGet, "/", nil)
			req.Host = host
			if https {
				req.Header.Set("X-Forwarded-Proto", "https")
			}
			rec := httptest.NewRecorder()
			h.ServeHTTP(rec, req)
			if got := rec.Header().Get("Strict-Transport-Security"); (got == "max-age=31536000") != (want && https) {
				t.Errorf("%q, HTTPS %v: %q", host, https, got)
			}
		}
	}
}
