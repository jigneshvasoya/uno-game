package main

import (
	"context"
	"errors"
	"testing"
	"time"
)

type fakePins struct {
	calls, trims int
	stop         context.CancelFunc
}

func (f *fakePins) TrimSecurityLog(context.Context, time.Time) error { f.trims++; return nil }

func (f *fakePins) EndPins(context.Context, time.Time) (int64, error) {
	f.calls++
	f.stop()
	return 0, errors.New("database down")
}

// REQ-004-AC12: ended PINs are deleted when the server starts, and a failure
// does not stop it.
func TestEndedPinsAreDeletedWhenTheServerStarts(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	f := &fakePins{stop: cancel}
	cleanUp(ctx, f)
	if f.calls != 1 || f.trims != 1 { // REQ-012-AC19
		t.Errorf("%d and %d calls, want 1 each", f.calls, f.trims)
	}
}

// SEC-006: a connection that does nothing does not stay open.
func TestIdleConnectionsAreClosed(t *testing.T) {
	if s := httpServer(":0", nil); s.ReadHeaderTimeout != 5*time.Second || s.IdleTimeout != 2*time.Minute {
		t.Errorf("headers %v, idle %v", s.ReadHeaderTimeout, s.IdleTimeout)
	}
}
