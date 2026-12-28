package server

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"errors"
	"net/http"
	"net/url"
	"strings"
	"sync"
	"time"
	"unicode"
	"unicode/utf8"

	"github.com/gin-gonic/gin"
	"golang.org/x/crypto/bcrypt"

	"github.com/jigneshvasoya/uno-game/code/internal/store"
	"github.com/jigneshvasoya/uno-game/code/internal/table"
)

// Session and sign-in limits from DES-001, Security.
const (
	sessionCookie   = "uno_session"
	sessionLifetime = 90 * 24 * time.Hour
	maxNameRunes    = 20
	lockAfter       = 5
	lockFor         = 15 * time.Minute
	// addressLimit is the number of wrong PINs one network address may try
	// in lockFor, across all names.
	addressLimit = 20
)

// Store is what the server needs from internal/store.
type Store interface {
	Pinger
	CreatePlayer(ctx context.Context, name, pinHash string) (store.Player, error)
	PlayerByName(ctx context.Context, name string) (store.Player, error)
	CreateSession(ctx context.Context, tokenHash string, playerID int64, expires time.Time) error
	SessionPlayer(ctx context.Context, tokenHash string, now time.Time) (store.Player, error)
	DeleteSession(ctx context.Context, tokenHash string, now time.Time) error
	Games(ctx context.Context, before int64, limit int) ([]store.GameSummary, bool, error)
	Game(ctx context.Context, id int64) (store.GameDetail, error)
	PlayerSummary(ctx context.Context, id int64) (store.PlayerSummary, error)
	Ranking(ctx context.Context) ([]store.RankedPlayer, error)
}

type credentials struct {
	Name string `json:"name"`
	Pin  string `json:"pin"`
}

// checkName trims a name and checks it: 1 to 20 characters, letters,
// digits, spaces and simple punctuation, no control characters.
func checkName(name string) (string, bool) {
	name = strings.Join(strings.Fields(name), " ")
	n := utf8.RuneCountInString(name)
	if n == 0 || n > maxNameRunes {
		return "", false
	}
	for _, r := range name {
		if !(unicode.IsLetter(r) || unicode.IsDigit(r) || r == ' ' || strings.ContainsRune("-_.'", r)) {
			return "", false
		}
	}
	return name, true
}

func checkPin(pin string) bool {
	if len(pin) != 6 {
		return false
	}
	for _, r := range pin {
		if r < '0' || r > '9' {
			return false
		}
	}
	return true
}

func readCredentials(c *gin.Context) (credentials, bool) {
	var cr credentials
	if err := c.ShouldBindJSON(&cr); err != nil {
		writeError(c, http.StatusBadRequest, "invalid_request", "The request could not be read.")
		return cr, false
	}
	name, ok := checkName(cr.Name)
	if !ok {
		writeError(c, http.StatusBadRequest, "invalid_name", "Use 1 to 20 letters, digits or spaces for your name.")
		return cr, false
	}
	cr.Name = name
	if !checkPin(cr.Pin) {
		writeError(c, http.StatusBadRequest, "invalid_pin", "Your PIN must be 6 digits.")
		return cr, false
	}
	return cr, true
}

// limiter locks a name after 5 wrong PINs for 15 minutes, and limits wrong
// PINs from one address (DES-001, Security; REQ-004-AC3).
type limiter struct {
	mu    sync.Mutex
	now   func() time.Time
	names map[string]*attempts
	addrs map[string]*attempts
}

type attempts struct {
	fails int
	since time.Time
}

func newLimiter(now func() time.Time) *limiter {
	return &limiter{now: now, names: map[string]*attempts{}, addrs: map[string]*attempts{}}
}

func (l *limiter) get(m map[string]*attempts, key string) *attempts {
	a := m[key]
	if a == nil || l.now().Sub(a.since) >= lockFor {
		a = &attempts{since: l.now()}
		m[key] = a
	}
	return a
}

// try is one sign-in that has been counted but not judged yet.
type try struct {
	l          *limiter
	name, addr string
	byName     *attempts
	byAddr     *attempts
}

// begin counts a sign-in for name from addr as a wrong PIN before the PIN is
// checked, so that sign-ins sent at the same moment cannot pass the limits
// together. It returns nil when the sign-in must be refused. Otherwise the
// caller ends the try with wrong, right or cancel. Right PINs also count while
// they are being checked, so a sixth sign-in for one name at the same moment
// can be refused; trying again works.
func (l *limiter) begin(name, addr string) *try {
	l.mu.Lock()
	defer l.mu.Unlock()
	name = strings.ToLower(name)
	t := &try{l: l, name: name, addr: addr, byName: l.get(l.names, name), byAddr: l.get(l.addrs, addr)}
	if t.byName.fails >= lockAfter || t.byAddr.fails >= addressLimit {
		return nil
	}
	t.byName.fails++
	t.byAddr.fails++
	return t
}

// wrong keeps the try counted. A lock lasts 15 minutes from here.
func (t *try) wrong() {
	t.l.mu.Lock()
	defer t.l.mu.Unlock()
	if t.byName.fails >= lockAfter {
		t.byName.since = t.l.now()
	}
	if t.byAddr.fails >= addressLimit {
		t.byAddr.since = t.l.now()
	}
}

// right takes the try back and forgets the name's earlier wrong PINs.
func (t *try) right() {
	t.cancel()
	t.l.mu.Lock()
	defer t.l.mu.Unlock()
	delete(t.l.names, t.name)
}

// cancel takes back a try whose PIN was not wrong.
func (t *try) cancel() {
	t.l.mu.Lock()
	defer t.l.mu.Unlock()
	t.byName.fails--
	t.byAddr.fails--
	if t.byName.fails == 0 && t.l.names[t.name] == t.byName {
		delete(t.l.names, t.name)
	}
	if t.byAddr.fails == 0 && t.l.addrs[t.addr] == t.byAddr {
		delete(t.l.addrs, t.addr)
	}
}

func hashToken(token string) string {
	sum := sha256.Sum256([]byte(token))
	return hex.EncodeToString(sum[:])
}

// startSession creates a session and sets its cookie.
func (a *api) startSession(c *gin.Context, p store.Player) bool {
	b := make([]byte, 16) // 128 bits
	if _, err := rand.Read(b); err != nil {
		writeError(c, http.StatusInternalServerError, "internal", "Something went wrong. Try again.")
		return false
	}
	token := base64.RawURLEncoding.EncodeToString(b)
	if err := a.store.CreateSession(c.Request.Context(), hashToken(token), p.ID, a.now().Add(sessionLifetime)); err != nil {
		unavailable(c)
		return false
	}
	setCookie(c, token, int(sessionLifetime/time.Second))
	return true
}

func setCookie(c *gin.Context, token string, maxAge int) {
	secure := c.Request.TLS != nil || c.GetHeader("X-Forwarded-Proto") == "https"
	http.SetCookie(c.Writer, &http.Cookie{
		Name: sessionCookie, Value: token, Path: "/", MaxAge: maxAge,
		HttpOnly: true, Secure: secure, SameSite: http.SameSiteLaxMode,
	})
}

// currentPlayer returns the signed-in player, or ok false.
func (a *api) currentPlayer(c *gin.Context) (table.Player, bool, error) {
	ck, err := c.Request.Cookie(sessionCookie)
	if err != nil || ck.Value == "" {
		return table.Player{}, false, nil
	}
	p, err := a.store.SessionPlayer(c.Request.Context(), hashToken(ck.Value), a.now())
	if errors.Is(err, store.ErrNotFound) {
		return table.Player{}, false, nil
	}
	if err != nil {
		return table.Player{}, false, err
	}
	return table.Player{ID: p.ID, Name: p.Name}, true, nil
}

// requirePlayer is middleware for the signed-in routes.
func (a *api) requirePlayer(c *gin.Context) {
	p, ok, err := a.currentPlayer(c)
	if err != nil {
		unavailable(c)
		return
	}
	if !ok {
		writeError(c, http.StatusUnauthorized, "no_session", "Sign in first.")
		return
	}
	c.Set("player", p)
	c.Next()
}

func playerOf(c *gin.Context) table.Player { return c.MustGet("player").(table.Player) }

// checkOrigin refuses changes sent from other sites (DES-001, Security).
func checkOrigin(c *gin.Context) {
	switch c.Request.Method {
	case http.MethodGet, http.MethodHead, http.MethodOptions:
		c.Next()
		return
	}
	if origin := c.GetHeader("Origin"); origin != "" {
		u, err := url.Parse(origin)
		host := c.Request.Host
		if fwd := c.GetHeader("X-Forwarded-Host"); fwd != "" {
			host = fwd
		}
		if err != nil || !strings.EqualFold(u.Host, host) {
			writeError(c, http.StatusForbidden, "invalid_request", "Requests from other sites are refused.")
			return
		}
	}
	c.Next()
}

func unavailable(c *gin.Context) {
	writeError(c, http.StatusServiceUnavailable, "unavailable", "The game is not available right now. Try again soon.")
}

// createPlayer: POST /api/players. Creates the player and signs them in.
func (a *api) createPlayer(c *gin.Context) {
	cr, ok := readCredentials(c)
	if !ok {
		return
	}
	hash, err := bcrypt.GenerateFromPassword([]byte(cr.Pin), bcrypt.DefaultCost)
	if err != nil {
		writeError(c, http.StatusInternalServerError, "internal", "Something went wrong. Try again.")
		return
	}
	p, err := a.store.CreatePlayer(c.Request.Context(), cr.Name, string(hash))
	if errors.Is(err, store.ErrNameTaken) {
		writeError(c, http.StatusConflict, "name_taken", "That name is taken. Sign in with its PIN, or choose another name.")
		return
	}
	if err != nil {
		unavailable(c)
		return
	}
	if a.startSession(c, p) {
		c.JSON(http.StatusCreated, table.Player{ID: p.ID, Name: p.Name})
	}
}

// signIn: POST /api/session. Never creates a player.
func (a *api) signIn(c *gin.Context) {
	cr, ok := readCredentials(c)
	if !ok {
		return
	}
	try := a.limits.begin(cr.Name, c.ClientIP())
	if try == nil {
		writeError(c, http.StatusTooManyRequests, "too_many_attempts", "Too many tries. Wait 15 minutes, then try again.")
		return
	}
	p, err := a.store.PlayerByName(c.Request.Context(), cr.Name)
	if errors.Is(err, store.ErrNotFound) {
		try.cancel()
		writeError(c, http.StatusNotFound, "unknown_name", "Nobody uses that name yet.")
		return
	}
	if err != nil {
		try.cancel()
		unavailable(c)
		return
	}
	if bcrypt.CompareHashAndPassword([]byte(p.PinHash), []byte(cr.Pin)) != nil {
		try.wrong()
		writeError(c, http.StatusUnauthorized, "wrong_pin", "That name and PIN don't match. Try again.")
		return
	}
	try.right()
	if a.startSession(c, p) {
		c.JSON(http.StatusOK, table.Player{ID: p.ID, Name: p.Name})
	}
}

// signOut: DELETE /api/session.
func (a *api) signOut(c *gin.Context) {
	if ck, err := c.Request.Cookie(sessionCookie); err == nil && ck.Value != "" {
		if err := a.store.DeleteSession(c.Request.Context(), hashToken(ck.Value), a.now()); err != nil {
			unavailable(c)
			return
		}
	}
	setCookie(c, "", -1)
	c.Status(http.StatusNoContent)
}

// whoAmI: GET /api/session (DES-003).
func (a *api) whoAmI(c *gin.Context) {
	p, ok, err := a.currentPlayer(c)
	if err != nil {
		unavailable(c)
		return
	}
	if !ok {
		writeError(c, http.StatusUnauthorized, "no_session", "Not signed in.")
		return
	}
	c.JSON(http.StatusOK, p)
}
