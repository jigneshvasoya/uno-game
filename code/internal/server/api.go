package server

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"strconv"
	"time"

	"github.com/gin-gonic/gin"

	"github.com/jigneshvasoya/uno-game/code/internal/store"
	"github.com/jigneshvasoya/uno-game/code/internal/table"
)

// gamesPage is the number of finished games per page (DES-001).
const gamesPage = 20

type api struct {
	store     Store
	table     *table.Table
	limits    *limiter
	now       func() time.Time
	keepAlive time.Duration
}

// tableCall runs a table change and answers 204, or the table's refusal.
func (a *api) tableCall(f func(ctx context.Context, p table.Player) error) gin.HandlerFunc {
	return func(c *gin.Context) {
		if err := f(c.Request.Context(), playerOf(c)); err != nil {
			writeTableError(c, err)
			return
		}
		c.Status(http.StatusNoContent)
	}
}

func writeTableError(c *gin.Context, err error) {
	var te *table.Error
	if errors.As(err, &te) {
		writeError(c, te.Status, te.Code, te.Message)
		return
	}
	writeError(c, http.StatusInternalServerError, "internal", "Something went wrong. Try again.")
}

// act: POST /api/game/actions.
func (a *api) act(c *gin.Context) {
	var req table.ActionRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		writeError(c, http.StatusBadRequest, "invalid_request", "The request could not be read.")
		return
	}
	if err := a.table.Act(c.Request.Context(), playerOf(c), req); err != nil {
		writeTableError(c, err)
		return
	}
	c.Status(http.StatusNoContent)
}

// setTheme: POST /api/game/theme (DES-004, Interfaces).
func (a *api) setTheme(c *gin.Context) {
	var req struct {
		Theme string `json:"theme"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		writeError(c, http.StatusBadRequest, "invalid_request", "The request could not be read.")
		return
	}
	if err := a.table.SetTheme(c.Request.Context(), playerOf(c), req.Theme); err != nil {
		writeTableError(c, err)
		return
	}
	c.Status(http.StatusNoContent)
}

// events streams the viewer's table views as server-sent events (ADR-002).
// The first view is sent at once, so one message restores the table after a
// refresh (REQ-008). A seated player counts as connected while it is open.
func (a *api) events(c *gin.Context) {
	var viewer int64
	if p, ok, err := a.currentPlayer(c); err == nil && ok {
		viewer = p.ID
	}
	h := c.Writer.Header()
	h.Set("Content-Type", "text/event-stream")
	h.Set("Cache-Control", "no-cache")
	h.Set("Connection", "keep-alive")
	h.Set("X-Accel-Buffering", "no") // ask proxies not to buffer
	c.Status(http.StatusOK)

	sub := a.table.Subscribe(viewer)
	defer a.table.Unsubscribe(sub)
	tick := time.NewTicker(a.keepAlive)
	defer tick.Stop()
	for {
		select {
		case <-c.Request.Context().Done():
			return
		case view := <-sub.C:
			if _, err := fmt.Fprintf(c.Writer, "event: view\ndata: %s\n\n", view); err != nil {
				return
			}
			c.Writer.Flush()
		case <-tick.C:
			if _, err := fmt.Fprint(c.Writer, ": keep-alive\n\n"); err != nil {
				return
			}
			c.Writer.Flush()
		}
	}
}

func idParam(c *gin.Context) (int64, bool) {
	id, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil || id <= 0 {
		writeError(c, http.StatusNotFound, "not_found", "Not found.")
		return 0, false
	}
	return id, true
}

// games: GET /api/games?before=ID.
func (a *api) games(c *gin.Context) {
	var before int64
	if b := c.Query("before"); b != "" {
		v, err := strconv.ParseInt(b, 10, 64)
		if err != nil || v <= 0 {
			writeError(c, http.StatusBadRequest, "invalid_request", "before must be a game number.")
			return
		}
		before = v
	}
	games, more, err := a.store.Games(c.Request.Context(), before, gamesPage)
	if err != nil {
		unavailable(c)
		return
	}
	c.JSON(http.StatusOK, gin.H{"games": games, "more": more})
}

// game: GET /api/games/:id.
func (a *api) game(c *gin.Context) {
	id, ok := idParam(c)
	if !ok {
		return
	}
	g, err := a.store.Game(c.Request.Context(), id)
	a.answer(c, g, err)
}

// player: GET /api/players/:id.
func (a *api) player(c *gin.Context) {
	id, ok := idParam(c)
	if !ok {
		return
	}
	p, err := a.store.PlayerSummary(c.Request.Context(), id)
	a.answer(c, p, err)
}

// ranking: GET /api/ranking.
func (a *api) ranking(c *gin.Context) {
	r, err := a.store.Ranking(c.Request.Context())
	if err != nil {
		unavailable(c)
		return
	}
	c.JSON(http.StatusOK, gin.H{"players": r})
}

func (a *api) answer(c *gin.Context, body any, err error) {
	switch {
	case errors.Is(err, store.ErrNotFound):
		writeError(c, http.StatusNotFound, "not_found", "Not found.")
	case err != nil:
		unavailable(c)
	default:
		c.JSON(http.StatusOK, body)
	}
}
