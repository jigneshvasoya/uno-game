package server

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"errors"
	"log"
	"net/http"
	"net/netip"
	"net/url"
	"strings"
	"sync"
	"time"

	"github.com/gin-gonic/gin"

	"github.com/jigneshvasoya/uno-game/code/internal/feature"
	"github.com/jigneshvasoya/uno-game/code/internal/password"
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
	// addressLimit is the number of wrong passwords one network address may try
	// in lockFor, across all names.
	addressLimit = 20
)

// Store is what the server needs from internal/store.
type Store interface {
	Pinger
	AdminStore
	CreatePlayer(ctx context.Context, name, passwordHash string) (store.Player, error)
	PlayerByName(ctx context.Context, name string) (store.Player, error)
	Names(ctx context.Context) ([]string, error)
	CreateSession(ctx context.Context, tokenHash string, p store.Player, expires time.Time) error
	SessionByToken(ctx context.Context, tokenHash string, now time.Time) (store.Session, error)
	DeleteSession(ctx context.Context, tokenHash string, now time.Time) error
	SetPassword(ctx context.Context, id int64, oldHash, newHash string, token store.NewToken) error
	LogSecurity(ctx context.Context, e store.SecurityEvent) error
	SecurityLog(ctx context.Context, before int64, limit int) ([]store.SecurityEvent, bool, error)
	RehashPassword(ctx context.Context, id int64, oldHash, newHash string) error
	Games(ctx context.Context, before int64, limit int) ([]store.GameSummary, bool, error)
	Game(ctx context.Context, id int64) (store.GameDetail, error)
	PlayerSummary(ctx context.Context, id int64) (store.PlayerSummary, error)
	Ranking(ctx context.Context) ([]store.RankedPlayer, error)
}

type credentials struct {
	Name     string `json:"name"`
	Password string `json:"password"`
}

// account is the signed-in player as the client sees them (DES-005,
// Interfaces).
type account struct {
	ID                 int64  `json:"id"`
	Name               string `json:"name"`
	State              string `json:"state"`
	MustChoosePassword bool   `json:"mustChoosePassword"`
	Admin              bool   `json:"admin"`
}

func accountOf(p store.Player) account {
	return account{ID: p.ID, Name: p.Name, State: p.State, MustChoosePassword: p.MustChoosePassword(), Admin: p.Admin}
}

func readCredentials(c *gin.Context) (credentials, bool) {
	var cr credentials
	if err := c.ShouldBindJSON(&cr); err != nil {
		writeError(c, http.StatusBadRequest, "invalid_request", "The request could not be read.")
		return cr, false
	}
	name, ok := CheckName(cr.Name)
	if !ok {
		writeError(c, http.StatusBadRequest, "invalid_name", "Use 1 to 20 letters, digits or spaces for your name.")
		return cr, false
	}
	cr.Name = name
	return cr, true
}

// limitName is the name under which wrong passwords for p are counted. For an
// admin it includes the address, so that nobody elsewhere can lock them out
// (REQ-004-AC13, ADR-011).
func limitName(p store.Player, addr string) string {
	if p.Admin {
		return p.Name + "\n" + addr // no name has a line break
	}
	return p.Name
}

// addressOf is the network address that wrong passwords are counted for. One
// connection has every IPv6 address with the same first 64 bits (ADR-011).
func addressOf(c *gin.Context) string { return network(c.ClientIP()) }

func network(ip string) string {
	addr, err := netip.ParseAddr(ip)
	if err != nil {
		return ip
	}
	addr = addr.Unmap()
	if addr.Is4() {
		return addr.String()
	}
	return netip.PrefixFrom(addr.WithZone(""), 64).Masked().String()
}

// limiter locks a name after 5 wrong passwords for 15 minutes, and limits wrong
// passwords from one address (DES-001, Security; REQ-004-AC3).
type limiter struct {
	mu    sync.Mutex
	now   func() time.Time
	names map[string]*attempts
	addrs map[string]*attempts
	sweep time.Time // when the old entries were last forgotten
}

type attempts struct {
	fails  int
	since  time.Time
	locked bool // a wrong password has reached the limit
}

func newLimiter(now func() time.Time) *limiter {
	return &limiter{now: now, names: map[string]*attempts{}, addrs: map[string]*attempts{}, sweep: now()}
}

// forget drops the entries whose 15 minutes are over, at most once in that
// time, so that the maps cannot grow forever (SEC-006).
func (l *limiter) forget() {
	now := l.now()
	if now.Sub(l.sweep) < lockFor {
		return
	}
	l.sweep = now
	for _, m := range []map[string]*attempts{l.names, l.addrs} {
		for key, a := range m {
			if now.Sub(a.since) >= lockFor {
				delete(m, key)
			}
		}
	}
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

// begin counts a sign-in for name from addr as a wrong password before it is
// checked, so that sign-ins sent at the same moment cannot pass the limits
// together. It returns nil when the sign-in must be refused. Otherwise the
// caller ends the try with wrong, right or cancel. Right passwords also count while
// they are being checked, so a sixth sign-in for one name at the same moment
// can be refused; trying again works.
func (l *limiter) begin(name, addr string) *try {
	l.mu.Lock()
	defer l.mu.Unlock()
	l.forget()
	name = strings.ToLower(name)
	t := &try{l: l, name: name, addr: addr, byName: l.get(l.names, name), byAddr: l.get(l.addrs, addr)}
	if t.byName.fails >= lockAfter || t.byAddr.fails >= addressLimit {
		t.dropEmpty()
		return nil
	}
	t.byName.fails++
	t.byAddr.fails++
	return t
}

// wrong keeps the try counted, and reports whether it is the one that locks
// the name or the address. A lock lasts 15 minutes from here.
func (t *try) wrong() (locked bool) {
	t.l.mu.Lock()
	defer t.l.mu.Unlock()
	for a, limit := range map[*attempts]int{t.byName: lockAfter, t.byAddr: addressLimit} {
		if a.fails >= limit {
			a.since = t.l.now()
			locked = locked || !a.locked
			a.locked = true
		}
	}
	return locked
}

// right takes the try back and forgets the name's earlier wrong passwords.
func (t *try) right() {
	t.cancel()
	t.l.mu.Lock()
	defer t.l.mu.Unlock()
	delete(t.l.names, t.name)
}

// cancel takes back a try whose password was not wrong.
func (t *try) cancel() {
	t.l.mu.Lock()
	defer t.l.mu.Unlock()
	t.byName.fails--
	t.byAddr.fails--
	t.dropEmpty()
}

// dropEmpty forgets the name and the address when no try is counted for them.
func (t *try) dropEmpty() {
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

// newToken returns a random session token, or answers the request.
func newToken(c *gin.Context) (string, bool) {
	b := make([]byte, 16) // 128 bits
	if _, err := rand.Read(b); err != nil {
		writeError(c, http.StatusInternalServerError, "internal", "Something went wrong. Try again.")
		return "", false
	}
	return base64.RawURLEncoding.EncodeToString(b), true
}

// startSession creates a session and sets its cookie.
func (a *api) startSession(c *gin.Context, p store.Player) bool {
	token, ok := newToken(c)
	if !ok {
		return false
	}
	err := a.store.CreateSession(c.Request.Context(), hashToken(token), p, a.now().Add(sessionLifetime))
	if errors.Is(err, store.ErrChanged) {
		writeError(c, http.StatusConflict, "already_changed", "Your account was changed at the same time. Sign in again.")
		return false
	}
	if err != nil {
		unavailable(c)
		return false
	}
	setCookie(c, token, int(sessionLifetime/time.Second))
	return true
}

func setCookie(c *gin.Context, token string, maxAge int) {
	http.SetCookie(c.Writer, &http.Cookie{
		Name: sessionCookie, Value: token, Path: "/", MaxAge: maxAge,
		HttpOnly: true, Secure: overHTTPS(c), SameSite: http.SameSiteLaxMode,
	})
}

// signedIn is a request's session: the player and the hash of its token.
type signedIn struct {
	store.Session
	token string
}

// tokenOf returns the hash of the request's session token, or "".
func tokenOf(c *gin.Context) string {
	ck, err := c.Request.Cookie(sessionCookie)
	if err != nil || ck.Value == "" {
		return ""
	}
	return hashToken(ck.Value)
}

// session returns the request's session, or ok false.
func (a *api) session(c *gin.Context) (s signedIn, ok bool, err error) {
	token := tokenOf(c)
	if token == "" {
		return s, false, nil
	}
	s.token = token
	s.Session, err = a.store.SessionByToken(c.Request.Context(), token, a.now())
	if errors.Is(err, store.ErrNotFound) {
		return s, false, nil
	}
	return s, err == nil, err
}

// requireSession is middleware for routes open to any signed-in player, also
// one who waits for an admin or must choose a password.
func (a *api) requireSession(c *gin.Context) {
	s, ok, err := a.session(c)
	if err != nil {
		unavailable(c)
		return
	}
	if !ok {
		writeError(c, http.StatusUnauthorized, "no_session", "Sign in first.")
		return
	}
	c.Set("session", s)
	c.Next()
}

// requirePlayer is middleware for the game routes: signed in, with a chosen
// password, and accepted by an admin (REQ-004-AC10, REQ-011-AC2).
func (a *api) requirePlayer(c *gin.Context) {
	s, ok, err := a.session(c)
	switch {
	case err != nil:
		unavailable(c)
	case !ok:
		writeError(c, http.StatusUnauthorized, "no_session", "Sign in first.")
	case s.Player.MustChoosePassword():
		writeError(c, http.StatusForbidden, "must_choose_password", "Choose a password first.")
	case s.Player.State == store.StateBlocked:
		writeError(c, http.StatusForbidden, "blocked", blockedText)
	case s.Player.State != store.StateAccepted:
		writeError(c, http.StatusForbidden, "not_accepted", "An admin must accept you before you can play.")
	default:
		c.Set("session", s)
		c.Next()
	}
}

const blockedText = "An admin has blocked this player."

// requireHistory is middleware for the history, player and ranking routes.
// They are open to anyone unless the public history is turned off
// (REQ-013-AC10).
func (a *api) requireHistory(c *gin.Context) {
	if a.features.On(feature.PublicHistory) {
		c.Next()
		return
	}
	a.requirePlayer(c)
}

func sessionOf(c *gin.Context) signedIn { return c.MustGet("session").(signedIn) }

func playerOf(c *gin.Context) table.Player {
	p := sessionOf(c).Player
	return table.Player{ID: p.ID, Name: p.Name}
}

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

// passwordError answers a password that could not be hashed or checked.
func passwordError(c *gin.Context, err error) {
	if errors.Is(err, password.ErrBusy) {
		unavailable(c)
		return
	}
	writeError(c, http.StatusInternalServerError, "internal", "Something went wrong. Try again.")
}

// createPlayer: POST /api/players. The new player is signed in, and waits
// for an admin (REQ-011-AC1).
func (a *api) createPlayer(c *gin.Context) {
	if !a.features.On(feature.SignUps) { // REQ-013-AC6
		writeError(c, http.StatusForbidden, "sign_ups_closed", "New sign-ups are closed for now.")
		return
	}
	cr, ok := readCredentials(c)
	if !ok {
		return
	}
	if strings.EqualFold(cr.Name, store.ServerComputer) { // REQ-004-AC14
		writeError(c, http.StatusBadRequest, "invalid_name", "That name can't be used. Choose another.")
		return
	}
	if problem := newNameProblem(cr.Name); problem != "" {
		writeError(c, http.StatusBadRequest, "invalid_name", problem)
		return
	}
	if problem := password.Problem(cr.Password, cr.Name, false); problem != "" {
		writeError(c, http.StatusBadRequest, "weak_password", problem)
		return
	}
	// Look the name up first, so that a taken name costs no password hash.
	ctx := c.Request.Context()
	switch _, err := a.store.PlayerByName(ctx, cr.Name); {
	case err == nil:
		nameTaken(c)
		return
	case !errors.Is(err, store.ErrNotFound):
		unavailable(c)
		return
	}
	if a.nameTooSimilar(c, cr.Name) {
		return
	}
	cancel, ok := a.signUps.begin(addressOf(c))
	if !ok { // REQ-011-AC8
		writeError(c, http.StatusTooManyRequests, "too_many_sign_ups", "Too many new players from your network. Try again in an hour.")
		return
	}
	made := false
	defer func() {
		if !made {
			cancel()
		}
	}()
	if a.waitingListFull(c) {
		return
	}
	hash, err := password.HashSignUp(ctx, cr.Password)
	if err != nil {
		passwordError(c, err)
		return
	}
	// Counted again, because others may have come in while this one waited for
	// its password work, which is done for one sign-up at a time.
	if a.waitingListFull(c) || a.nameTooSimilar(c, cr.Name) {
		return
	}
	p, err := a.store.CreatePlayer(ctx, cr.Name, hash)
	if errors.Is(err, store.ErrNameTaken) { // by a sign-up at the same moment
		nameTaken(c)
		return
	}
	if err != nil {
		unavailable(c)
		return
	}
	made = true
	a.logSecurity(c, store.EventSignUp, p)
	if a.startSession(c, p) {
		c.JSON(http.StatusCreated, accountOf(p))
	}
}

// waitingListFull refuses a sign-up when too many wait for an admin
// (REQ-011-AC9), or when that cannot be counted.
func (a *api) waitingListFull(c *gin.Context) bool {
	n, err := a.store.WaitingCount(c.Request.Context())
	switch {
	case err != nil:
		unavailable(c)
	case n >= maxWaiting:
		writeError(c, http.StatusForbidden, "sign_ups_full", "Too many people are waiting for an admin. Try again later.")
	default:
		return false
	}
	return true
}

// inDatabase returns a name as the database compares it, in small letters.
// strings.EqualFold also takes ς for σ, which the database does not.
func inDatabase(name string) string { return strings.ToLower(name) }

// nameTooSimilar refuses a sign-up whose name looks like another player's
// (REQ-004-AC16), or when that cannot be checked. It also finds names that the
// database takes for different ones, because it knows fewer capital letters.
func (a *api) nameTooSimilar(c *gin.Context, name string) bool {
	names, err := a.store.Names(c.Request.Context())
	if err != nil {
		unavailable(c)
		return true
	}
	for _, n := range names {
		if !looksAlike(n, name) {
			continue
		}
		if inDatabase(n) == inDatabase(name) { // by a sign-up at the same moment
			nameTaken(c)
		} else {
			writeError(c, http.StatusConflict, "name_too_similar", "That name looks too much like one that is taken. Choose another.")
		}
		return true
	}
	return false
}

func nameTaken(c *gin.Context) {
	writeError(c, http.StatusConflict, "name_taken", "That name is taken. Sign in with its password, or choose another name.")
}

// signIn: POST /api/session. Never creates a player. The password may be an
// old PIN or a temporary password, after which the player must choose one.
func (a *api) signIn(c *gin.Context) {
	cr, ok := readCredentials(c)
	if !ok {
		return
	}
	ctx, addr := c.Request.Context(), addressOf(c)
	p, err := a.store.PlayerByName(ctx, cr.Name)
	limited := cr.Name
	if err == nil {
		limited = limitName(p, addr)
	}
	try := a.limits.begin(limited, addr)
	if try == nil {
		tooMany(c)
		return
	}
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
	if p.PinEnded(a.now()) {
		try.cancel()
		pinEnded(c)
		return
	}
	right, err := password.Check(ctx, p.PasswordHash, cr.Password)
	if err != nil {
		try.cancel()
		passwordError(c, err)
		return
	}
	if !right {
		a.logWrong(c, store.EventWrongPassword, p, try.wrong())
		writeError(c, http.StatusUnauthorized, "wrong_password", "That name and password don't match. Try again.")
		return
	}
	try.right()
	if p.TemporaryEnded(a.now()) {
		temporaryEnded(c)
		return
	}
	a.logSecurity(c, store.EventSignIn, p)
	if p.State == store.StateBlocked { // REQ-012-AC7
		writeError(c, http.StatusForbidden, "blocked", blockedText)
		return
	}
	if a.startSession(c, p) {
		a.rehash(ctx, p, cr.Password)
		c.JSON(http.StatusOK, accountOf(p))
	}
}

// rehash stores a password again when the hash settings have been raised
// since (ADR-009). A failure only leaves the old hash for next time.
func (a *api) rehash(ctx context.Context, p store.Player, pw string) {
	if p.MustChoosePassword() || !password.Outdated(p.PasswordHash) {
		return
	}
	hash, err := password.Hash(ctx, pw)
	if err == nil {
		err = a.store.RehashPassword(ctx, p.ID, p.PasswordHash, hash)
	}
	if err != nil {
		log.Printf("server: rehash for player %d: %v", p.ID, err)
	}
}

func pinEnded(c *gin.Context) {
	writeError(c, http.StatusForbidden, "pin_ended", "The PIN for this name has ended. Ask an admin for a new password.")
}

// temporaryEnded answers the right temporary password after its end. A wrong
// one gets the usual answer, so that nobody learns who was reset
// (REQ-004-AC17).
func temporaryEnded(c *gin.Context) {
	writeError(c, http.StatusForbidden, "password_ended", "This temporary password has ended. Ask an admin for a new one.")
}

func tooMany(c *gin.Context) {
	writeError(c, http.StatusTooManyRequests, "too_many_attempts", "Too many tries. Wait 15 minutes, then try again.")
}

// choosePassword: PUT /api/session/password. Ends the player's sessions on
// other devices, and gives this one a new cookie, so that a copy of the old one
// is worth nothing (REQ-004-AC8, AC10).
func (a *api) choosePassword(c *gin.Context) {
	var req struct {
		Current string `json:"current"`
		New     string `json:"new"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		writeError(c, http.StatusBadRequest, "invalid_request", "The request could not be read.")
		return
	}
	s, ctx := sessionOf(c), c.Request.Context()
	p := s.Player
	if p.PinEnded(a.now()) {
		pinEnded(c)
		return
	}
	problem := password.Problem(req.New, p.Name, p.Admin)
	if problem == "" && p.SecretKind == store.SecretTemporary && req.New == req.Current {
		problem = "Choose a password other than the temporary one."
	}
	if problem != "" {
		writeError(c, http.StatusBadRequest, "weak_password", problem)
		return
	}
	if !a.checkPassword(c, a.limits, limitName(p, addressOf(c)), p, req.Current, store.EventWrongPassword, "That is not your current password. Try again.") {
		return
	}
	if p.TemporaryEnded(a.now()) {
		temporaryEnded(c)
		return
	}
	hash, err := password.Hash(ctx, req.New)
	if err != nil {
		passwordError(c, err)
		return
	}
	token, ok := newToken(c)
	if !ok {
		return
	}
	err = a.store.SetPassword(ctx, p.ID, p.PasswordHash, hash,
		store.NewToken{Old: s.token, New: hashToken(token), Expires: a.now().Add(sessionLifetime)})
	if errors.Is(err, store.ErrChanged) {
		writeError(c, http.StatusConflict, "already_changed", "Your password was changed at the same time. Sign in again.")
		return
	}
	if err != nil {
		unavailable(c)
		return
	}
	a.logSecurity(c, store.EventPasswordChanged, p)
	setCookie(c, token, int(sessionLifetime/time.Second))
	c.Status(http.StatusNoContent)
	// The browser needs the new cookie before its streams end and it opens
	// them again.
	c.Writer.WriteHeaderNow()
	c.Writer.Flush()
	a.streams.closePlayer(p.ID)
}

// checkPassword checks a signed-in player's password, counts it under name in
// limits, logs a wrong one as wrongEvent, and answers the request when it is wrong or cannot be checked.
func (a *api) checkPassword(c *gin.Context, limits *limiter, name string, p store.Player, pw, wrongEvent, wrongText string) bool {
	try := limits.begin(name, addressOf(c))
	if try == nil {
		tooMany(c)
		return false
	}
	right, err := password.Check(c.Request.Context(), p.PasswordHash, pw)
	if err != nil {
		try.cancel()
		passwordError(c, err)
		return false
	}
	if !right {
		a.logWrong(c, wrongEvent, p, try.wrong())
		writeError(c, http.StatusUnauthorized, "wrong_password", wrongText)
		return false
	}
	try.right()
	return true
}

// signOut: DELETE /api/session.
func (a *api) signOut(c *gin.Context) {
	// A cookie of no session has nothing to end, and must not make every
	// stream that is opening read its account again.
	s, ok, err := a.session(c)
	if err == nil && ok {
		err = a.store.DeleteSession(c.Request.Context(), s.token, a.now())
	}
	if err != nil {
		unavailable(c)
		return
	}
	if ok {
		a.streams.closeToken(s.token)
	}
	setCookie(c, "", -1)
	c.Status(http.StatusNoContent)
}

// whoAmI: GET /api/session (DES-003, DES-005).
func (a *api) whoAmI(c *gin.Context) {
	s, ok, err := a.session(c)
	if err != nil {
		unavailable(c)
		return
	}
	if !ok {
		writeError(c, http.StatusUnauthorized, "no_session", "Not signed in.")
		return
	}
	c.JSON(http.StatusOK, accountOf(s.Player))
}
