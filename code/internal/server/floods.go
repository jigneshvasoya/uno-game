package server

import (
	"context"
	"log"
	"net/http"
	"sync"
	"time"

	"github.com/gin-gonic/gin"

	"github.com/jigneshvasoya/uno-game/code/internal/store"
)

// Limits against floods (REQ-011-AC8, AC9; DES-005, Limits against floods).
const (
	// DefaultSignUps is how many players may sign up from one address in
	// signUpWindow.
	DefaultSignUps = 10
	signUpWindow   = time.Hour
	maxWaiting     = 200
	// Open event streams, from one address and in all. An accepted player
	// can open one past the second limit.
	maxStreamsPerAddress = 50
	maxStreams           = 1000
	// slowLimit is how long a browser may take to send a request's body, or
	// to take a message of a stream.
	slowLimit = 15 * time.Second
)

// signUps counts the players who signed up from each address in the last
// hour.
type signUps struct {
	mu     sync.Mutex
	now    func() time.Time
	limit  int
	times  map[string][]time.Time
	sweeps time.Time // the last time that old entries were forgotten
}

func newSignUps(now func() time.Time, limit int) *signUps {
	return &signUps{now: now, limit: limit, times: map[string][]time.Time{}, sweeps: now()}
}

// begin counts a sign-up before it is made, so that sign-ups sent at the same
// moment cannot pass the limit together. It reports false when the address has
// had its share. A sign-up that then fails must be taken back with cancel.
func (s *signUps) begin(addr string) (cancel func(), ok bool) {
	s.mu.Lock()
	defer s.mu.Unlock()
	now := s.now()
	if now.Sub(s.sweeps) >= signUpWindow {
		for a := range s.times {
			s.forget(a, now)
		}
		s.sweeps = now
	}
	s.forget(addr, now)
	if len(s.times[addr]) >= s.limit {
		return nil, false
	}
	s.times[addr] = append(s.times[addr], now)
	return func() { s.cancel(addr, now) }, true
}

// forget drops the sign-ups from an address that are over an hour old.
func (s *signUps) forget(addr string, now time.Time) {
	list := s.times[addr]
	for len(list) > 0 && now.Sub(list[0]) >= signUpWindow {
		list = list[1:]
	}
	if len(list) == 0 {
		delete(s.times, addr)
		return
	}
	s.times[addr] = list
}

func (s *signUps) cancel(addr string, at time.Time) {
	s.mu.Lock()
	defer s.mu.Unlock()
	list := s.times[addr]
	for i, t := range list {
		if t.Equal(at) {
			s.times[addr] = append(list[:i:i], list[i+1:]...)
			break
		}
	}
	if len(s.times[addr]) == 0 {
		delete(s.times, addr)
	}
}

// slowBody closes the connection of a request whose body takes longer than
// limit. Once the body has been read, the server sets the time for the next request
// itself. A server that cannot do this, as in a test, goes on without.
func slowBody(limit time.Duration) gin.HandlerFunc {
	return func(c *gin.Context) {
		if c.Request.ContentLength != 0 {
			_ = http.NewResponseController(c.Writer).SetReadDeadline(time.Now().Add(limit))
		}
		c.Next()
	}
}

// logSecurity adds an entry to the security log (REQ-012-AC18). The request
// goes on when that fails: a failing log must not lock everyone out.
func (a *api) logSecurity(c *gin.Context, event string, p store.Player) {
	e := store.SecurityEvent{Event: event, PlayerID: p.ID, Name: p.Name, Address: addressOf(c)}
	// The entry must be made even when the browser has gone, but a database
	// that does not answer must not hold the request for long.
	ctx, cancel := context.WithTimeout(context.WithoutCancel(c.Request.Context()), store.LogTimeout)
	defer cancel()
	if err := a.store.LogSecurity(ctx, e); err != nil {
		log.Printf("server: security log: %s for player %d: %v", event, p.ID, err)
	}
}

// logWrong logs a wrong password, and the lock when this one caused it.
func (a *api) logWrong(c *gin.Context, event string, p store.Player, locked bool) {
	a.logSecurity(c, event, p)
	if locked {
		a.logSecurity(c, store.EventLocked, p)
	}
}
