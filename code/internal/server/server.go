// Package server provides the HTTP layer of the UNO web application.
// It is the only package that imports Gin (ADR-005).
package server

import (
	"context"
	"io/fs"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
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
}

// New returns the application's HTTP handler.
func New(opts Options) (http.Handler, error) {
	if opts.KeepAlive <= 0 {
		opts.KeepAlive = 20 * time.Second
	}

	r := gin.New()
	r.Use(gin.Recovery(), limitBody(maxBodyBytes))
	r.HandleMethodNotAllowed = true
	if err := r.SetTrustedProxies(opts.TrustedProxies); err != nil {
		return nil, err
	}

	r.GET("/healthz", healthz(opts.DB))

	api := r.Group("/api")
	{
		// Anyone.
		api.POST("/players", notImplemented)
		api.POST("/session", notImplemented)
		api.DELETE("/session", notImplemented)
		api.GET("/events", events(opts.KeepAlive))
		api.GET("/games", notImplemented)
		api.GET("/games/:id", notImplemented)
		api.GET("/players/:id", notImplemented)
		api.GET("/ranking", notImplemented)

		// Signed-in players.
		game := api.Group("/game")
		game.POST("/join", notImplemented)
		game.POST("/leave", notImplemented)
		game.POST("/start", notImplemented)
		game.POST("/pause", notImplemented)
		game.POST("/resume", notImplemented)
		game.POST("/end", notImplemented)
		game.POST("/actions", notImplemented)
	}

	r.NoMethod(func(c *gin.Context) {
		writeError(c, http.StatusMethodNotAllowed, "invalid_request", "This method is not allowed here.")
	})
	r.NoRoute(clientHandler(opts.Client))
	return r, nil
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
