package server

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"net/http"
	"strconv"
	"time"

	"github.com/gin-gonic/gin"

	"github.com/jigneshvasoya/uno-game/code/internal/feature"
	"github.com/jigneshvasoya/uno-game/code/internal/store"
	"github.com/jigneshvasoya/uno-game/code/internal/table"
)

// gamesPage is the number of finished games per page (DES-001).
const gamesPage = 20

type api struct {
	store    Store
	table    *table.Table
	features *feature.Flags
	limits   *limiter
	// adminLimits counts wrong passwords for the admin area on their own, so
	// that tries on the public sign-in form cannot lock it (DES-006).
	adminLimits *limiter
	streams     *hub
	signUps     *signUps
	now         func() time.Time
	keepAlive   time.Duration
	slowLimit   time.Duration
	maxStreams  int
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

// join: POST /api/game/join. An admin's block that lands after the session
// was checked, and before the player has a seat, finds nobody to take off the
// table. So the session is checked again once they have one (REQ-012-AC8).
func (a *api) join(c *gin.Context) {
	p := playerOf(c)
	if err := a.table.Join(c.Request.Context(), p); err != nil {
		writeTableError(c, err)
		return
	}
	// The check must happen even when the browser has gone.
	ctx := context.WithoutCancel(c.Request.Context())
	_, err := a.store.SessionByToken(ctx, sessionOf(c).token, a.now())
	if errors.Is(err, store.ErrNotFound) {
		if err := a.table.Remove(ctx, p.ID); err != nil {
			log.Printf("server: take signed-out player %d off the table: %v", p.ID, err)
		}
		writeError(c, http.StatusUnauthorized, "no_session", "Sign in first.")
		return
	}
	if err != nil {
		log.Printf("server: check the session of player %d after joining: %v", p.ID, err)
	}
	c.Status(http.StatusNoContent)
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

// events streams the viewer's account, the features that are on and their
// table views as server-sent events (ADR-002; DES-005, Two new events). All
// three are sent at once, so opening the stream restores the page after a
// refresh (REQ-008). A seated player counts as connected while it is open.
//
// The stream ends when the viewer's account changes. The browser opens it
// again by itself and gets the new account.
func (a *api) events(c *gin.Context) {
	st := a.streams.open(tokenOf(c), addressOf(c))
	if st == nil {
		tooManyStreams(c)
		return
	}
	defer a.streams.remove(st)
	acc, err := a.attach(c, st)
	if err != nil {
		unavailable(c)
		return
	}
	var viewer int64
	if acc != nil && acc.State == store.StateAccepted && !acc.MustChoosePassword {
		viewer = acc.ID
	}
	if viewer == 0 && a.streams.count() > a.maxStreams {
		tooManyStreams(c)
		return
	}

	// A browser that stops taking messages loses its stream after a while. The
	// time is set again for each message, and cleared for the next request.
	send := http.NewResponseController(c.Writer)
	defer send.SetWriteDeadline(time.Time{}) //nolint:errcheck
	inTime := func() { _ = send.SetWriteDeadline(time.Now().Add(a.slowLimit)) }
	inTime()

	h := c.Writer.Header()
	h.Set("Content-Type", "text/event-stream")
	h.Set("Cache-Control", "no-cache")
	h.Set("Connection", "keep-alive")
	h.Set("X-Accel-Buffering", "no") // ask proxies not to buffer
	c.Status(http.StatusOK)
	// The browser reconnects one second after the stream ends.
	if _, err := fmt.Fprint(c.Writer, "retry: 1000\n"); err != nil {
		return
	}
	if !sendEvent(c, "account", acc) || !sendEvent(c, "features", a.features.Values()) {
		return
	}

	sub := a.table.Subscribe(viewer)
	defer a.table.Unsubscribe(sub)
	tick := time.NewTicker(a.keepAlive)
	defer tick.Stop()
	for {
		select {
		case <-c.Request.Context().Done():
			return
		case <-st.closed:
			return
		case <-st.features:
			inTime()
			if !sendEvent(c, "features", a.features.Values()) {
				return
			}
		case view := <-sub.C:
			inTime()
			if !sendRaw(c, "view", view) {
				return
			}
		case <-tick.C:
			// Catches sessions that expired or that the admin command ended.
			if now, err := a.readAccount(c); err == nil && !sameAccount(now, acc) {
				return
			}
			inTime()
			if _, err := fmt.Fprint(c.Writer, ": keep-alive\n\n"); err != nil {
				return
			}
			c.Writer.Flush()
		}
	}
}

func tooManyStreams(c *gin.Context) {
	writeError(c, http.StatusTooManyRequests, "too_many_streams", "Too many pages are open. Close some, then try again.")
}

// attach reads the account for a stream. When any account changed while it
// was read, it reads again, so that no change is missed.
func (a *api) attach(c *gin.Context, st *stream) (*account, error) {
	for {
		seen := a.streams.changes()
		acc, err := a.readAccount(c)
		if err != nil {
			return nil, err
		}
		var player int64
		if acc != nil {
			player = acc.ID
		}
		if a.streams.attach(st, player, seen) {
			return acc, nil
		}
	}
}

// readAccount returns the viewer's account, or nil for a visitor.
func (a *api) readAccount(c *gin.Context) (*account, error) {
	s, ok, err := a.session(c)
	if err != nil || !ok {
		return nil, err
	}
	acc := accountOf(s.Player)
	return &acc, nil
}

func sameAccount(a, b *account) bool {
	if a == nil || b == nil {
		return a == b
	}
	return *a == *b
}

func sendEvent(c *gin.Context, name string, body any) bool {
	data, err := json.Marshal(body)
	return err == nil && sendRaw(c, name, data)
}

func sendRaw(c *gin.Context, name string, data []byte) bool {
	if _, err := fmt.Fprintf(c.Writer, "event: %s\ndata: %s\n\n", name, data); err != nil {
		return false
	}
	c.Writer.Flush()
	return true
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
