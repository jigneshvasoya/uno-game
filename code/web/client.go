//go:build !client

// Package web holds the React client (ADR-003). Built with the "client" tag,
// the program embeds the Vite output in dist/; without it, Dist returns nil
// and the server shows a placeholder page, so Go builds need no Node.
package web

import "io/fs"

// Dist returns the built client, or nil when it is not embedded.
func Dist() fs.FS { return nil }
