// Package feature holds the feature flags that admins switch in the admin
// area (REQ-013; DES-006, Feature flags; ADR-010). The list is code; the
// database keeps only the flags that an admin has changed.
package feature

import (
	"context"
	"errors"
	"fmt"
	"sync"
	"time"
)

// The flags.
const (
	SignUps       = "sign-ups"
	CardThemes    = "card-themes"
	WildCancel    = "wild-cancel"
	PublicHistory = "public-history"
)

// ErrUnknown means that no flag has the ID.
var ErrUnknown = errors.New("feature: no such flag")

// Flag is one feature that can be switched on and off.
type Flag struct {
	ID          string `json:"id"`
	Name        string `json:"name"`
	Description string `json:"description"`
	// NextGame flags apply from the next game that starts; others at once.
	NextGame bool `json:"nextGame"`
	// Default is the value until an admin changes it (REQ-013-AC4).
	Default bool `json:"-"`
}

var list = []Flag{
	{ID: SignUps, Name: "New sign-ups", Default: true,
		Description: "Anyone can sign up and wait to be accepted. When off, sign-ups are closed."},
	{ID: CardThemes, Name: "Card themes", Default: true,
		Description: "The player who starts a game can choose its cards. When off, every card is Classic."},
	{ID: WildCancel, Name: "Wild cancels Wild Draw 4", Default: true, NextGame: true,
		Description: "A plain Wild cancels a Wild Draw 4. When off, players can only challenge or accept."},
	{ID: PublicHistory, Name: "Public history", Default: true,
		Description: "Anyone can see past games and the ranking. When off, only accepted players can, and others see no names at the table."},
}

// Change is a flag's stored value and who set it.
type Change struct {
	On bool
	By string
	At time.Time
}

// Store keeps the changed flags.
type Store interface {
	FeatureFlags(ctx context.Context) (map[string]Change, error)
	// SetFeatureFlag saves a change and its activity entry together.
	SetFeatureFlag(ctx context.Context, id, name string, c Change) error
}

// Flags are the current values. They are read from memory, so using one
// never waits for the database. It is safe for concurrent use.
type Flags struct {
	store   Store
	saving  sync.Mutex // one change at a time
	mu      sync.RWMutex
	changed map[string]Change
}

// Load reads the changed flags. The server must not start without them
// (REQ-013, Non-functional needs).
func Load(ctx context.Context, st Store) (*Flags, error) {
	changed, err := st.FeatureFlags(ctx)
	if err != nil {
		return nil, fmt.Errorf("feature: load: %w", err)
	}
	if changed == nil {
		changed = map[string]Change{}
	}
	return &Flags{store: st, changed: changed}, nil
}

func find(id string) (Flag, bool) {
	for _, f := range list {
		if f.ID == id {
			return f, true
		}
	}
	return Flag{}, false
}

// On reports whether a flag is on. An ID that is not in the list is off.
func (f *Flags) On(id string) bool {
	flag, ok := find(id)
	if !ok {
		return false
	}
	f.mu.RLock()
	defer f.mu.RUnlock()
	if c, ok := f.changed[id]; ok {
		return c.On
	}
	return flag.Default
}

// Set saves a new value, then uses it. Setting the value a flag already has
// does nothing and reports false.
func (f *Flags) Set(ctx context.Context, id string, on bool, by string, at time.Time) (bool, error) {
	flag, ok := find(id)
	if !ok {
		return false, ErrUnknown
	}
	f.saving.Lock()
	defer f.saving.Unlock()
	if f.On(id) == on {
		return false, nil
	}
	c := Change{On: on, By: by, At: at}
	if err := f.store.SetFeatureFlag(ctx, id, flag.Name, c); err != nil {
		return false, err
	}
	f.mu.Lock()
	f.changed[id] = c
	f.mu.Unlock()
	return true, nil
}

// Values maps the ID of each flag that pages act on to whether it is on
// (DES-005, Two new events). A flag for the next game shows in that game.
func (f *Flags) Values() map[string]bool {
	out := make(map[string]bool, len(list))
	for _, flag := range list {
		if !flag.NextGame {
			out[flag.ID] = f.On(flag.ID)
		}
	}
	return out
}

// State is a flag as the admin area shows it (REQ-013-AC1).
type State struct {
	Flag
	On        bool       `json:"on"`
	ChangedBy string     `json:"changedBy,omitempty"`
	ChangedAt *time.Time `json:"changedAt,omitempty"`
}

// States returns every flag, in the order of the list.
func (f *Flags) States() []State {
	f.mu.RLock()
	defer f.mu.RUnlock()
	out := make([]State, 0, len(list))
	for _, flag := range list {
		s := State{Flag: flag, On: flag.Default}
		if c, ok := f.changed[flag.ID]; ok {
			at := c.At
			s.On, s.ChangedBy, s.ChangedAt = c.On, c.By, &at
		}
		out = append(out, s)
	}
	return out
}
