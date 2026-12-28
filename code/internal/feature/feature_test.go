package feature

import (
	"context"
	"errors"
	"testing"
	"time"
)

type fakeStore struct {
	saved map[string]Change
	err   error
}

func (s *fakeStore) FeatureFlags(context.Context) (map[string]Change, error) { return s.saved, s.err }

func (s *fakeStore) SetFeatureFlag(_ context.Context, id, _ string, c Change) error {
	if s.err != nil {
		return s.err
	}
	s.saved[id] = c
	return nil
}

func TestFlags(t *testing.T) {
	ctx := context.Background()
	st := &fakeStore{saved: map[string]Change{"removed-flag": {On: true}}}
	f, err := Load(ctx, st)
	if err != nil {
		t.Fatal(err)
	}
	// REQ-013-AC4: every flag starts on.
	for id, on := range f.Values() {
		if !on {
			t.Errorf("%s is off by default", id)
		}
	}
	if len(f.Values()) != 3 || len(f.States()) != 4 {
		t.Errorf("values %v and %d states, want the three pages act on and all four", f.Values(), len(f.States()))
	}
	if f.On("removed-flag") || f.On("nope") {
		t.Error("an unknown flag is on")
	}
	// REQ-013-AC1, AC2
	at := time.Date(2026, 12, 28, 9, 0, 0, 0, time.UTC)
	if changed, err := f.Set(ctx, WildCancel, false, "Maya", at); err != nil || !changed {
		t.Fatalf("Set = %v, %v", changed, err)
	}
	if f.On(WildCancel) {
		t.Error("still on after being turned off")
	}
	if s := f.States()[2]; s.ID != WildCancel || s.On || s.ChangedBy != "Maya" || !s.ChangedAt.Equal(at) || !s.NextGame {
		t.Errorf("state %+v", s)
	}
	if changed, _ := f.Set(ctx, WildCancel, false, "Ben", at); changed || st.saved[WildCancel].By != "Maya" {
		t.Error("setting the same value counted as a change")
	}
	// REQ-013-AC3: a restart keeps the value.
	if again, _ := Load(ctx, st); again.On(WildCancel) {
		t.Error("the change was lost after a restart")
	}
	if _, err := f.Set(ctx, "nope", true, "Maya", at); !errors.Is(err, ErrUnknown) {
		t.Errorf("unknown flag: %v", err)
	}
	// DES-006: a change that cannot be saved does not take effect.
	st.err = errors.New("down")
	if _, err := f.Set(ctx, SignUps, false, "Maya", at); err == nil || !f.On(SignUps) {
		t.Errorf("failed save: err %v, on %v", err, f.On(SignUps))
	}
	if _, err := Load(ctx, st); err == nil {
		t.Error("Load succeeded without the database")
	}
}
