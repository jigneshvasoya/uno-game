// Package server provides the HTTP layer of the UNO web application.
package server

import (
	"io"
	"net/http"
)

// New returns the application's HTTP handler.
func New() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /healthz", func(w http.ResponseWriter, _ *http.Request) {
		_, _ = io.WriteString(w, "ok")
	})
	return mux
}
