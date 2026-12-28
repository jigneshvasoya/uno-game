package server

import (
	"context"
	"errors"
	"log"
	"net/http"
	"strconv"
	"time"

	"github.com/gin-gonic/gin"

	"github.com/jigneshvasoya/uno-game/code/internal/feature"
	"github.com/jigneshvasoya/uno-game/code/internal/password"
	"github.com/jigneshvasoya/uno-game/code/internal/store"
)

// adminIdle is how long the admin area stays open without use
// (REQ-012-AC5).
const adminIdle = 30 * time.Minute

// adminMax is how long it stays open at most (REQ-012-AC17).
const adminMax = 4 * time.Hour

// adminPage is the number of users or activity entries per page (DES-006).
const adminPage = 50

// AdminStore is what the admin area needs from internal/store.
type AdminStore interface {
	OpenAdmin(ctx context.Context, tokenHash string, until, ends time.Time) error
	KeepAdmin(ctx context.Context, tokenHash string, until time.Time) error
	CloseAdmin(ctx context.Context, tokenHash string) error
	Users(ctx context.Context, search, after string, limit int) ([]store.User, string, error)
	WaitingCount(ctx context.Context) (int, error)
	Accept(ctx context.Context, id int64, actor string) error
	Decline(ctx context.Context, id int64, actor string) error
	Block(ctx context.Context, id int64, actor string) error
	Unblock(ctx context.Context, id int64, actor string) error
	ResetPassword(ctx context.Context, id int64, hash, actor string) error
	AdminActivity(ctx context.Context, before int64, limit int) ([]store.Activity, bool, error)
}

// noStore keeps admin answers, such as temporary passwords, out of caches.
func noStore(c *gin.Context) {
	c.Header("Cache-Control", "no-store")
	c.Next()
}

// requireAdmin is middleware for every admin route. The role is read from
// the database each time, so losing it works at once (REQ-012-AC2).
func (a *api) requireAdmin(c *gin.Context) {
	s, ok, err := a.session(c)
	switch {
	case err != nil:
		unavailable(c)
	case !ok:
		writeError(c, http.StatusUnauthorized, "no_session", "Sign in first.")
	case s.Player.MustChoosePassword():
		writeError(c, http.StatusForbidden, "must_choose_password", "Choose a password first.")
	case !s.Player.Admin || s.Player.State != store.StateAccepted:
		writeError(c, http.StatusForbidden, "not_admin", "Only admins can do that.")
	default:
		c.Set("session", s)
		c.Next()
	}
}

// requireOpenArea is middleware for the admin routes that need the password
// to have been entered. Each use keeps the area open for another 30 minutes
// (REQ-012-AC3, AC5), but not past its 4 hours (AC17).
func (a *api) requireOpenArea(c *gin.Context) {
	s := sessionOf(c)
	if now := a.now(); !now.Before(s.AdminUntil) || !now.Before(s.AdminEnds) {
		writeError(c, http.StatusUnauthorized, "admin_password_needed", "Enter your password to open the admin area.")
		return
	}
	if err := a.store.KeepAdmin(c.Request.Context(), s.token, a.now().Add(adminIdle)); err != nil {
		unavailable(c)
		return
	}
	c.Next()
}

func (a *api) adminRoutes(g *gin.RouterGroup) {
	g.POST("/session", a.openAdmin)
	g.DELETE("/session", a.closeAdmin)

	g = g.Group("", a.requireOpenArea)
	g.GET("/users", a.users)
	g.POST("/users/:id/accept", a.changeUser(a.store.Accept))
	g.POST("/users/:id/decline", a.changeUser(a.store.Decline))
	g.POST("/users/:id/block", a.changeUser(a.block))
	g.POST("/users/:id/unblock", a.changeUser(a.store.Unblock))
	g.POST("/users/:id/reset-password", a.resetPassword)
	g.GET("/game", func(c *gin.Context) { c.JSON(http.StatusOK, a.table.ForAdmin()) })
	g.POST("/game/end", a.endGame)
	g.GET("/features", func(c *gin.Context) { c.JSON(http.StatusOK, gin.H{"features": a.features.States()}) })
	g.PUT("/features/:id", a.setFeature)
	g.GET("/activity", a.activity)
	g.GET("/security", a.securityLog)
}

// openAdmin: POST /api/admin/session.
func (a *api) openAdmin(c *gin.Context) {
	var req struct {
		Password string `json:"password"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		writeError(c, http.StatusBadRequest, "invalid_request", "The request could not be read.")
		return
	}
	s := sessionOf(c)
	if !a.checkPassword(c, a.adminLimits, s.Player.Name, s.Player, req.Password, store.EventAdminWrongPassword, "That is not your password. Try again.") {
		return
	}
	now := a.now()
	if err := a.store.OpenAdmin(c.Request.Context(), s.token, now.Add(adminIdle), now.Add(adminMax)); err != nil {
		unavailable(c)
		return
	}
	a.logSecurity(c, store.EventAdminOpened, s.Player)
	c.Status(http.StatusNoContent)
}

// closeAdmin: DELETE /api/admin/session.
func (a *api) closeAdmin(c *gin.Context) {
	if err := a.store.CloseAdmin(c.Request.Context(), sessionOf(c).token); err != nil {
		unavailable(c)
		return
	}
	c.Status(http.StatusNoContent)
}

// users: GET /api/admin/users?search=&after=.
func (a *api) users(c *gin.Context) {
	users, next, err := a.store.Users(c.Request.Context(), c.Query("search"), c.Query("after"), adminPage)
	if errors.Is(err, store.ErrCursor) {
		writeError(c, http.StatusBadRequest, "invalid_request", "That page does not exist.")
		return
	}
	if err != nil {
		unavailable(c)
		return
	}
	waiting, err := a.store.WaitingCount(c.Request.Context())
	if err != nil {
		unavailable(c)
		return
	}
	c.JSON(http.StatusOK, gin.H{"users": users, "next": next, "waiting": waiting})
}

// changeUser runs a change to the user in the path, then ends that user's
// streams so that their browsers learn of it.
func (a *api) changeUser(change func(ctx context.Context, id int64, actor string) error) gin.HandlerFunc {
	return func(c *gin.Context) {
		id, ok := idParam(c)
		if !ok {
			return
		}
		if err := change(c.Request.Context(), id, sessionOf(c).Player.Name); err != nil {
			writeAdminError(c, err)
			return
		}
		a.streams.closePlayer(id)
		c.Status(http.StatusNoContent)
	}
}

func writeAdminError(c *gin.Context, err error) {
	switch {
	case errors.Is(err, store.ErrChanged):
		writeError(c, http.StatusConflict, "already_changed", "This user changed in the meantime. The list is up to date again.")
	case errors.Is(err, store.ErrIsAdmin):
		writeError(c, http.StatusForbidden, "is_admin", "Admins can be changed only on the server computer.")
	default:
		log.Printf("server: admin: %v", err)
		unavailable(c)
	}
}

// block saves the block, then takes the player off the table. They are out
// already if the second step fails, and the wait for a lost connection then
// does the same (DES-006, What each change does).
func (a *api) block(ctx context.Context, id int64, actor string) error {
	if err := a.store.Block(ctx, id, actor); err != nil {
		return err
	}
	if err := a.table.Remove(context.WithoutCancel(ctx), id); err != nil {
		log.Printf("server: take blocked player %d off the table: %v", id, err)
	}
	return nil
}

// resetPassword: POST /api/admin/users/:id/reset-password. The answer is the
// only place the temporary password is ever shown (REQ-012-AC9).
func (a *api) resetPassword(c *gin.Context) {
	id, ok := idParam(c)
	if !ok {
		return
	}
	ctx := c.Request.Context()
	temporary, err := password.Temporary()
	if err != nil {
		passwordError(c, err)
		return
	}
	hash, err := password.Hash(ctx, temporary)
	if err != nil {
		passwordError(c, err)
		return
	}
	if err := a.store.ResetPassword(ctx, id, hash, sessionOf(c).Player.Name); err != nil {
		writeAdminError(c, err)
		return
	}
	a.streams.closePlayer(id)
	c.JSON(http.StatusOK, gin.H{"password": temporary})
}

// endGame: POST /api/admin/game/end.
func (a *api) endGame(c *gin.Context) {
	var req struct {
		StartedAt time.Time `json:"startedAt"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		writeError(c, http.StatusBadRequest, "invalid_request", "The request could not be read.")
		return
	}
	if err := a.table.AdminEnd(c.Request.Context(), playerOf(c), req.StartedAt); err != nil {
		writeTableError(c, err)
		return
	}
	c.Status(http.StatusNoContent)
}

// setFeature: PUT /api/admin/features/:id.
func (a *api) setFeature(c *gin.Context) {
	var req struct {
		On *bool `json:"on"`
	}
	if err := c.ShouldBindJSON(&req); err != nil || req.On == nil {
		writeError(c, http.StatusBadRequest, "invalid_request", "The request could not be read.")
		return
	}
	changed, err := a.features.Set(c.Request.Context(), c.Param("id"), *req.On, sessionOf(c).Player.Name, a.now())
	if errors.Is(err, feature.ErrUnknown) {
		writeError(c, http.StatusNotFound, "not_found", "Not found.")
		return
	}
	if err != nil {
		log.Printf("server: admin: %v", err)
		unavailable(c)
		return
	}
	if changed {
		a.table.Refresh()
		a.streams.sendFeatures()
	}
	c.Status(http.StatusNoContent)
}

// beforeEntry reads the before parameter of a list, 0 when there is none.
func beforeEntry(c *gin.Context) (int64, bool) {
	b := c.Query("before")
	if b == "" {
		return 0, true
	}
	v, err := strconv.ParseInt(b, 10, 64)
	if err != nil || v <= 0 {
		writeError(c, http.StatusBadRequest, "invalid_request", "before must be an entry number.")
		return 0, false
	}
	return v, true
}

// securityLog: GET /api/admin/security?before=ID (REQ-012-AC18).
func (a *api) securityLog(c *gin.Context) {
	before, ok := beforeEntry(c)
	if !ok {
		return
	}
	list, more, err := a.store.SecurityLog(c.Request.Context(), before, adminPage)
	if err != nil {
		unavailable(c)
		return
	}
	c.JSON(http.StatusOK, gin.H{"events": list, "more": more})
}

// activity: GET /api/admin/activity?before=ID.
func (a *api) activity(c *gin.Context) {
	before, ok := beforeEntry(c)
	if !ok {
		return
	}
	list, more, err := a.store.AdminActivity(c.Request.Context(), before, adminPage)
	if err != nil {
		unavailable(c)
		return
	}
	c.JSON(http.StatusOK, gin.H{"activity": list, "more": more})
}
