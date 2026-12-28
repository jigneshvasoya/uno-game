package server

import (
	"io/fs"
	"net/http"
	"path"
	"strings"

	"github.com/gin-gonic/gin"
)

const placeholderPage = `<!doctype html>
<html lang="en"><head><meta charset="utf-8"><title>UNO</title></head>
<body><h1>UNO</h1><p>The web client is not built into this server.
Run <code>scripts/build.sh</code> with Node installed, or use the Vite dev server in <code>code/web</code>.</p></body></html>
`

// clientHandler serves the embedded web client for any path outside /api.
// Unknown paths get index.html, so the client can route them itself. So do
// folders, whose files are nobody's business (SEC-032).
func clientHandler(client fs.FS) gin.HandlerFunc {
	var files http.Handler
	if client != nil {
		files = http.FileServer(http.FS(client))
	}
	return func(c *gin.Context) {
		p := c.Request.URL.Path
		if p == "/api" || strings.HasPrefix(p, "/api/") {
			writeError(c, http.StatusNotFound, "not_found", "Not found.")
			return
		}
		if c.Request.Method != http.MethodGet && c.Request.Method != http.MethodHead {
			writeError(c, http.StatusNotFound, "not_found", "Not found.")
			return
		}
		if client == nil {
			c.Data(http.StatusOK, "text/html; charset=utf-8", []byte(placeholderPage))
			return
		}
		name := strings.TrimPrefix(path.Clean(p), "/")
		if info, err := fs.Stat(client, name); err != nil || info.IsDir() {
			c.FileFromFS("/", http.FS(client)) // index.html
			return
		}
		files.ServeHTTP(c.Writer, c.Request)
	}
}
