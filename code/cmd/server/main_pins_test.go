package main

import (
	"context"
	"errors"
	"testing"
	"time"
)

type fakePins struct {
	calls int
	stop  context.CancelFunc
}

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
	endPins(ctx, f)
	if f.calls != 1 {
		t.Errorf("%d calls, want 1", f.calls)
	}
}
