// Package server provides the HTTP layer of the UNO web application.
// It is the only package that imports Gin (ADR-005).
package server

import (
	"context"
	"io/fs"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"

	"github.com/jigneshvasoya/uno-game/code/internal/feature"
	"github.com/jigneshvasoya/uno-game/code/internal/table"
)

// maxBodyBytes limits request bodies (DES-001, Security).
const maxBodyBytes = 4 << 10

// Pinger reports whether the database can be reached.
type Pinger interface {
	Ping(ctx context.Context) error
}

// Options configures the handler. The zero value is usable: no database,
// no embedded client and no trusted proxies.
type Options struct {
	// DB is checked by /healthz when set.
	DB Pinger
	// Client holds the built web client (index.html at its root).
	// When nil, a placeholder page is served instead.
	Client fs.FS
	// TrustedProxies are the proxies whose forwarding headers are believed.
	// Empty means none, so the client address is always the peer address.
	TrustedProxies []string
	// KeepAlive is the interval between keep-alive comments on the event
	// stream. Zero means 20 seconds (ADR-002).
	KeepAlive time.Duration
	// Store holds players, sessions and history, and Table runs the game.
	// Features are the flags admins switch. Without all three, the API
	// routes answer 501.
	Store    Store
	Table    *table.Table
	Features *feature.Flags
	// Now is the clock for sessions and sign-in limits; nil means time.Now.
	Now func() time.Time
	// SignUps is how many players may sign up from one address in an hour.
	// Zero means DefaultSignUps.
	SignUps int

	slowLimit  time.Duration // shorter in tests; default 15 seconds
	maxStreams int           // lower in tests; default 1,000
}

// New returns the application's HTTP handler.
func New(opts Options) (http.Handler, error) {
	if opts.KeepAlive <= 0 {
		opts.KeepAlive = 20 * time.Second
	}
	if opts.slowLimit <= 0 {
		opts.slowLimit = slowLimit
	}
	if opts.maxStreams <= 0 {
		opts.maxStreams = maxStreams
	}

	r := gin.New()
	r.Use(browserRules, gin.Recovery(), limitBody(maxBodyBytes), slowBody(opts.slowLimit))
	r.HandleMethodNotAllowed = true
	if err := r.SetTrustedProxies(opts.TrustedProxies); err != nil {
		return nil, err
	}

	r.GET("/healthz", healthz(opts.DB))

	if opts.Now == nil {
		opts.Now = time.Now
	}
	if opts.SignUps <= 0 {
		opts.SignUps = DefaultSignUps
	}
	r.Use(checkOrigin)
	group := r.Group("/api")
	if opts.Store == nil || opts.Table == nil || opts.Features == nil {
		for _, rt := range routes {
			group.Handle(rt[0], rt[1], notImplemented)
		}
	} else {
		opts.Table.UseFeatures(opts.Features)
		a := &api{
			store: opts.Store, table: opts.Table, features: opts.Features,
			limits: newLimiter(opts.Now), adminLimits: newLimiter(opts.Now), streams: newHub(),
			signUps: newSignUps(opts.Now, opts.SignUps),
			now:     opts.Now, keepAlive: opts.KeepAlive,
			slowLimit: opts.slowLimit, maxStreams: opts.maxStreams,
		}

		// Anyone.
		group.POST("/players", a.createPlayer)
		group.GET("/session", a.whoAmI)
		group.POST("/session", a.signIn)
		group.DELETE("/session", a.signOut)
		group.GET("/events", a.events)

		// Anyone, unless the public history is turned off (REQ-013-AC10).
		group.GET("/games", a.requireHistory, a.games)
		group.GET("/games/:id", a.requireHistory, a.game)
		group.GET("/players/:id", a.requireHistory, a.player)
		group.GET("/ranking", a.requireHistory, a.ranking)

		// Signed-in players, also before an admin accepts them.
		group.PUT("/session/password", a.requireSession, a.choosePassword)

		// Players an admin has accepted.
		game := group.Group("/game", a.requirePlayer)
		game.POST("/join", a.join)
		game.POST("/leave", a.tableCall(a.table.Leave))
		game.POST("/start", a.tableCall(a.table.Start))
		game.POST("/pause", a.tableCall(a.table.Pause))
		game.POST("/resume", a.tableCall(a.table.Resume))
		game.POST("/end", a.tableCall(a.table.End))
		game.POST("/actions", a.act)
		game.POST("/theme", a.setTheme)

		a.adminRoutes(group.Group("/admin", noStore, a.requireAdmin))
	}

	r.NoMethod(func(c *gin.Context) {
		writeError(c, http.StatusMethodNotAllowed, "invalid_request", "This method is not allowed here.")
	})
	r.NoRoute(clientHandler(opts.Client))
	return r, nil
}

// routes lists the API routes, for the stubs served without a store.
var routes = [][2]string{
	{"POST", "/players"}, {"GET", "/session"}, {"POST", "/session"}, {"DELETE", "/session"},
	{"GET", "/events"}, {"GET", "/games"}, {"GET", "/games/:id"}, {"GET", "/players/:id"},
	{"GET", "/ranking"}, {"POST", "/game/join"}, {"POST", "/game/leave"}, {"POST", "/game/start"},
	{"POST", "/game/pause"}, {"POST", "/game/resume"}, {"POST", "/game/end"}, {"POST", "/game/actions"},
	{"POST", "/game/theme"}, {"PUT", "/session/password"},
}

// apiError is the error body from DES-001, Errors.
type apiError struct {
	Error   string `json:"error"`
	Message string `json:"message"`
}

func writeError(c *gin.Context, status int, code, msg string) {
	c.AbortWithStatusJSON(status, apiError{Error: code, Message: msg})
}

func notImplemented(c *gin.Context) {
	writeError(c, http.StatusNotImplemented, "not_implemented", "This is not available yet.")
}

func healthz(db Pinger) gin.HandlerFunc {
	return func(c *gin.Context) {
		if db != nil {
			ctx, cancel := context.WithTimeout(c.Request.Context(), 2*time.Second)
			defer cancel()
			if err := db.Ping(ctx); err != nil {
				c.String(http.StatusServiceUnavailable, "database unavailable")
				return
			}
		}
		c.String(http.StatusOK, "ok")
	}
}

func limitBody(n int64) gin.HandlerFunc {
	return func(c *gin.Context) {
		if c.Request.Body != nil {
			c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, n)
		}
		c.Next()
	}
}
