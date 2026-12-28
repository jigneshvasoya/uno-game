// Package regression has one test per fixed defect, each shown to fail
// without its fix.
package regression

import (
	"context"
	"math/rand/v2"
	"net/http"
	"net/http/httptest"
	"os"
	"regexp"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/jigneshvasoya/uno-game/code/internal/feature"
	"github.com/jigneshvasoya/uno-game/code/internal/game"
	"github.com/jigneshvasoya/uno-game/code/internal/password"
	"github.com/jigneshvasoya/uno-game/code/internal/server"
	"github.com/jigneshvasoya/uno-game/code/internal/store"
	"github.com/jigneshvasoya/uno-game/code/internal/table"
)

const (
	rightPassword = "harbor mint 42"
	wrongPassword = "harbor mint 43"
)

// signInStore has only what signing in needs. Calling anything else panics.
// Every name exists. "Boss" is an admin, and "Stranger" waits for one.
type signInStore struct {
	server.Store
	hash     string
	sessions *sync.Map // the player of each session, by token
}

// PlayerByName takes a moment, as a database does, so that sign-ins overlap.
func (s signInStore) PlayerByName(_ context.Context, name string) (store.Player, error) {
	time.Sleep(5 * time.Millisecond)
	p := store.Player{ID: 1, Name: name, PasswordHash: s.hash, SecretKind: store.SecretPassword, State: store.StateAccepted, Admin: strings.EqualFold(name, "Boss")}
	if name == "Stranger" {
		p.State = store.StateWaiting
	}
	return p, nil
}

func (s signInStore) CreateSession(_ context.Context, token string, p store.Player, _ time.Time) error {
	s.sessions.Store(token, p)
	return nil
}

func (s signInStore) SessionByToken(_ context.Context, token string, _ time.Time) (store.Session, error) {
	p, ok := s.sessions.Load(token)
	if !ok {
		return store.Session{}, store.ErrNotFound
	}
	return store.Session{Player: p.(store.Player)}, nil
}

func (s signInStore) LogSecurity(context.Context, store.SecurityEvent) error { return nil }

// emptyTable has no saved game.
type emptyTable struct{ table.Store }

func (emptyTable) LoadCurrent(context.Context) (int64, []byte, bool, error) {
	return 0, nil, false, nil
}

func (emptyTable) LastGameID(context.Context) (int64, error) { return 0, nil }

func (emptyTable) PlayerTheme(context.Context, int64) (string, error) { return "classic", nil }

// noFlags has no changed feature flags.
type noFlags struct{ feature.Store }

func (noFlags) FeatureFlags(context.Context) (map[string]feature.Change, error) { return nil, nil }

// newServer returns a server on which every name has rightPassword.
func newServer(t *testing.T, trustedProxies ...string) http.Handler {
	t.Helper()
	hash, err := password.Hash(context.Background(), rightPassword)
	if err != nil {
		t.Fatal(err)
	}
	tb, err := table.New(context.Background(), emptyTable{}, table.RealClock{}, rand.New(rand.NewPCG(1, 2)), game.DefaultSettings())
	if err != nil {
		t.Fatal(err)
	}
	flags, err := feature.Load(context.Background(), noFlags{})
	if err != nil {
		t.Fatal(err)
	}
	h, err := server.New(server.Options{Store: signInStore{hash: hash, sessions: &sync.Map{}}, Table: tb, Features: flags, TrustedProxies: trustedProxies})
	if err != nil {
		t.Fatal(err)
	}
	return h
}

// signIn sends one sign-in through the proxy at 10.0.0.1 for client.
func signIn(h http.Handler, client, name, pw string) int {
	return signInAnswer(h, client, name, pw).Code
}

func signInAnswer(h http.Handler, client, name, pw string) *httptest.ResponseRecorder {
	req := httptest.NewRequest(http.MethodPost, "/api/session", strings.NewReader(`{"name":"`+name+`","password":"`+pw+`"}`))
	req.RemoteAddr = "10.0.0.1:50000"
	req.Header.Set("X-Forwarded-For", client)
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	return rec
}

// SEC-001 (REQ-004-AC3): sign-ins sent at the same moment were all checked,
// because the lock was read before the password check and counted after it.
func TestParallelSignInsCannotPassTheLock(t *testing.T) {
	h := newServer(t)
	const tries = 200
	codes := make([]int, tries)
	start := make(chan struct{})
	var wg sync.WaitGroup
	for i := range tries {
		wg.Add(1)
		go func() {
			defer wg.Done()
			<-start
			codes[i] = signIn(h, "203.0.113.1", "Maya", wrongPassword)
		}()
	}
	close(start)
	wg.Wait()

	checked := 0
	for _, c := range codes {
		if c == http.StatusUnauthorized {
			checked++
		}
	}
	if checked != 5 {
		t.Errorf("%d of %d wrong passwords were checked, want 5", checked, tries)
	}
	if c := signIn(h, "203.0.113.1", "Maya", rightPassword); c != http.StatusTooManyRequests {
		t.Errorf("right password on a locked name = %d, want 429", c)
	}
}

// SEC-002: the Compose stack did not pass on which proxy to trust, so 20 wrong
// passwords from one player stopped everyone behind the proxy from signing in.
func TestWrongPasswordsBehindTheProxyBlockOnlyTheirAddress(t *testing.T) {
	compose := readCompose(t)
	trusted := regexp.MustCompile(`TRUSTED_PROXIES: ([\d.]+)\n`).FindStringSubmatch(compose)
	proxy := regexp.MustCompile(`(?s)\n  proxy:\n.*?ipv4_address: ([\d.]+)\n`).FindStringSubmatch(compose)
	if trusted == nil || proxy == nil || trusted[1] != proxy[1] {
		t.Errorf("compose.yaml trusts %q, want the proxy's address %q", trusted, proxy)
	}
	h := newServer(t, "10.0.0.1")
	for i := range 20 {
		if c := signIn(h, "203.0.113.1", "Guess"+string(rune('a'+i)), wrongPassword); c != http.StatusUnauthorized {
			t.Fatalf("wrong password %d = %d, want 401", i+1, c)
		}
	}
	if c := signIn(h, "203.0.113.1", "Maya", rightPassword); c != http.StatusTooManyRequests {
		t.Errorf("address with 20 wrong passwords = %d, want 429", c)
	}
	if c := signIn(h, "203.0.113.2", "Maya", rightPassword); c != http.StatusOK {
		t.Errorf("another address = %d, want 200", c)
	}
}

// SEC-003 (REQ-011-AC2): anyone could sign up, join and hold the only table
// for a day. Now a new player gets no seat until an admin accepts them.
func TestStrangerCannotTakeASeatAtTheTable(t *testing.T) {
	h := newServer(t)
	session := signInAnswer(h, "203.0.113.1", "Stranger", rightPassword)
	if session.Code != http.StatusOK {
		t.Fatalf("sign-in = %d, want 200", session.Code)
	}
	for _, action := range []string{"join", "start", "pause"} {
		req := httptest.NewRequest(http.MethodPost, "/api/game/"+action, nil)
		for _, c := range session.Result().Cookies() {
			req.AddCookie(c)
		}
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, req)
		if rec.Code != http.StatusForbidden || !strings.Contains(rec.Body.String(), `"not_accepted"`) {
			t.Errorf("%s = %d %s, want 403 not_accepted", action, rec.Code, rec.Body)
		}
	}
}

// SEC-004: the stack published plain HTTP on every network interface, so passwords
// and session cookies could be read on the network.
func TestStackIsPublishedOnThisComputerOnly(t *testing.T) {
	compose := readCompose(t)
	lists := regexp.MustCompile(`(?m)^    ports:.*\n(?:      .*\n)+`).FindAllString(compose, -1)
	if len(lists) == 0 || len(lists) != strings.Count(compose, "ports:") {
		t.Fatalf("read %d port lists of %d", len(lists), strings.Count(compose, "ports:"))
	}
	for _, list := range lists {
		for _, line := range strings.Split(strings.TrimSpace(list), "\n")[1:] {
			line = strings.TrimSpace(line)
			if !strings.HasPrefix(line, "#") && !strings.HasPrefix(line, `- "127.0.0.1:`) {
				t.Errorf("port %s is not bound to this computer", line)
			}
		}
	}
}

func readCompose(t *testing.T) string {
	t.Helper()
	b, err := os.ReadFile("../../docker/compose.yaml")
	if err != nil {
		t.Fatal(err)
	}
	return string(b)
}

// SEC-023 (REQ-004-AC13): anyone could keep an admin's name locked. Now wrong
// passwords for an admin lock the name only for the address they came from.
func TestStrangerCannotLockAnAdminOut(t *testing.T) {
	h := newServer(t, "10.0.0.1")
	const stranger, own = "203.0.113.1", "203.0.113.2"
	for range 5 {
		signIn(h, stranger, "Boss", wrongPassword)
		signIn(h, stranger, "Maya", wrongPassword)
	}
	if c := signIn(h, stranger, "boss", rightPassword); c != http.StatusTooManyRequests {
		t.Errorf("admin from the stranger's address = %d, want 429", c)
	}
	if c := signIn(h, own, "Boss", rightPassword); c != http.StatusOK {
		t.Errorf("admin from their own address = %d, want 200", c)
	}
	if c := signIn(h, own, "Maya", rightPassword); c != http.StatusTooManyRequests {
		t.Errorf("a player's name is locked for everyone (SEC-011): %d, want 429", c)
	}
	if c := signIn(h, stranger, "Boss", rightPassword); c != http.StatusTooManyRequests {
		t.Errorf("the admin's sign-in unlocked the stranger's address: %d, want 429", c)
	}
}
