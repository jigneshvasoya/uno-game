package server

import (
	"encoding/json"
	"fmt"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
)

// visitorView is the table view a visitor gets (DES-001, Table view).
// Until internal/table exists, the stream always reports an empty,
// waiting table.
type visitorView struct {
	Version int64           `json:"version"`
	State   string          `json:"state"`
	Players []playerSummary `json:"players"`
}

type playerSummary struct {
	ID   int64  `json:"id"`
	Name string `json:"name"`
}

// events streams table views as server-sent events (ADR-002). It sends the
// current view at once, so one message restores the table after a refresh,
// then a comment every keepAlive to hold the connection open.
func events(keepAlive time.Duration) gin.HandlerFunc {
	return func(c *gin.Context) {
		h := c.Writer.Header()
		h.Set("Content-Type", "text/event-stream")
		h.Set("Cache-Control", "no-cache")
		h.Set("Connection", "keep-alive")
		h.Set("X-Accel-Buffering", "no") // ask proxies not to buffer
		c.Status(http.StatusOK)

		view, err := json.Marshal(visitorView{State: "waiting", Players: []playerSummary{}})
		if err != nil {
			return
		}
		if _, err := fmt.Fprintf(c.Writer, "event: view\ndata: %s\n\n", view); err != nil {
			return
		}
		c.Writer.Flush()

		tick := time.NewTicker(keepAlive)
		defer tick.Stop()
		for {
			select {
			case <-c.Request.Context().Done():
				return
			case <-tick.C:
				if _, err := fmt.Fprint(c.Writer, ": keep-alive\n\n"); err != nil {
					return
				}
				c.Writer.Flush()
			}
		}
	}
}
