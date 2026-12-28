package server

import "sync"

// stream is one open event stream.
type stream struct {
	token  string
	player int64
	// closed is closed when the stream must end, because its account changed.
	closed chan struct{}
	// features holds a value when the feature flags must be sent again.
	features chan struct{}
}

// hub knows the open event streams, so that a change to an account reaches
// its browsers at once (DES-005, Two new events).
type hub struct {
	mu      sync.Mutex
	streams map[*stream]struct{}
	changed int // counts account changes
}

func newHub() *hub { return &hub{streams: map[*stream]struct{}{}} }

func (h *hub) open(token string) *stream {
	st := &stream{token: token, closed: make(chan struct{}), features: make(chan struct{}, 1)}
	h.mu.Lock()
	defer h.mu.Unlock()
	h.streams[st] = struct{}{}
	return st
}

func (h *hub) remove(st *stream) {
	h.mu.Lock()
	defer h.mu.Unlock()
	delete(h.streams, st)
}

// changes returns a count to pass to attach.
func (h *hub) changes() int {
	h.mu.Lock()
	defer h.mu.Unlock()
	return h.changed
}

// attach says whose stream st is. It reports false when an account changed
// since seen was read, so the caller must read the account again.
func (h *hub) attach(st *stream, player int64, seen int) bool {
	h.mu.Lock()
	defer h.mu.Unlock()
	if h.changed != seen {
		return false
	}
	st.player = player
	return true
}

// closePlayer ends every stream of a player, after their account changed.
func (h *hub) closePlayer(id int64) {
	h.closeWhere(func(st *stream) bool { return st.player == id })
}

// closeToken ends the streams of one session, after it signed out.
func (h *hub) closeToken(token string) {
	h.closeWhere(func(st *stream) bool { return st.token == token && st.player != 0 })
}

func (h *hub) closeWhere(match func(*stream) bool) {
	h.mu.Lock()
	defer h.mu.Unlock()
	h.changed++
	for st := range h.streams {
		if match(st) {
			delete(h.streams, st) // so it is closed once
			close(st.closed)
		}
	}
}

// sendFeatures makes every stream send the feature flags again.
func (h *hub) sendFeatures() {
	h.mu.Lock()
	defer h.mu.Unlock()
	for st := range h.streams {
		select {
		case st.features <- struct{}{}:
		default: // already asked to
		}
	}
}
