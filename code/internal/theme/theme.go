// Package theme lists the card themes (REQ-010, DES-004). It is the server's
// only list: an ID outside it is never stored or sent as a table's theme.
package theme

// Default is the theme used when none is chosen or a stored one is unknown
// (REQ-010-AC4, AC12).
const Default = "classic"

// IDs are the themes in the order the client offers them. Their images are
// in web/public/cards (classic) and web/public/themes/<id> (the others).
var IDs = []string{Default, "bold-pop", "retro-comic", "neon-night"}

// Valid reports whether id is a theme.
func Valid(id string) bool {
	for _, t := range IDs {
		if t == id {
			return true
		}
	}
	return false
}

// OrDefault returns id when it is a theme, and Default otherwise.
func OrDefault(id string) string {
	if Valid(id) {
		return id
	}
	return Default
}
