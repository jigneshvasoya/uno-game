package server

import (
	"context"
	"errors"
	"strings"
	"sync"
	"time"

	"github.com/jigneshvasoya/uno-game/code/internal/feature"
	"github.com/jigneshvasoya/uno-game/code/internal/store"
)

// fakeStore keeps players, sessions, flags and the current game in memory.
// History queries return what FinishGame recorded, without ranking logic,
// which internal/store tests against PostgreSQL.
type fakeStore struct {
	onCreate func() // runs in CreatePlayer, without the lock
	onTheme  func() // runs in PlayerTheme, without the lock
	onCount  func() // runs in WaitingCount, without the lock
	onCheck  func() // runs in CreateSession, without the lock
	now      func() time.Time
	mu       sync.Mutex
	samples  map[int64]bool // the players who are sample users
	nextID   int64
	players  map[int64]store.Player
	sessions map[string]fakeSession
	flags    map[string]feature.Change
	activity []store.Activity
	security []store.SecurityEvent
	noLog    bool // the security log fails
	current  []byte
	version  int64
	finished int64
	before   int64 // the last page of games asked for
	themes   map[int64]string
	broken   bool // changes fail
}

type fakeSession struct {
	player     int64
	expires    time.Time
	adminUntil time.Time
	adminEnds  time.Time
}

var errBroken = errors.New("fake store: down")

func newFakeStore() *fakeStore {
	return &fakeStore{
		players: map[int64]store.Player{}, sessions: map[string]fakeSession{},
		flags: map[string]feature.Change{}, themes: map[int64]string{},
		now: time.Now, samples: map[int64]bool{},
	}
}

func (f *fakeStore) lock() func() { f.mu.Lock(); return f.mu.Unlock }

func (f *fakeStore) Ping(context.Context) error { return nil }

func (f *fakeStore) CreatePlayer(_ context.Context, name, hash string) (store.Player, error) {
	if f.onCreate != nil {
		f.onCreate()
	}
	defer f.lock()()
	for _, p := range f.players {
		if strings.ToLower(p.Name) == strings.ToLower(name) { // as the database compares
			return store.Player{}, store.ErrNameTaken
		}
	}
	f.nextID++
	p := store.Player{ID: f.nextID, Name: name, PasswordHash: hash, SecretKind: store.SecretPassword, State: store.StateWaiting}
	f.players[p.ID] = p
	return p, nil
}

func (f *fakeStore) PlayerByName(_ context.Context, name string) (store.Player, error) {
	defer f.lock()()
	for _, p := range f.players {
		if strings.ToLower(p.Name) == strings.ToLower(name) { // as the database compares
			return p, nil
		}
	}
	return store.Player{}, store.ErrNotFound
}

func (f *fakeStore) Names(context.Context) ([]string, error) {
	defer f.lock()()
	names := []string{}
	for _, p := range f.players {
		names = append(names, p.Name)
	}
	return names, nil
}

// set changes a player directly, as the server command or an older release
// would.
func (f *fakeStore) set(name string, change func(p *store.Player)) {
	p, err := f.PlayerByName(context.Background(), name)
	if err != nil {
		panic(name + ": " + err.Error())
	}
	change(&p)
	defer f.lock()()
	f.players[p.ID] = p
}

func (f *fakeStore) CreateSession(_ context.Context, hash string, p store.Player, expires time.Time) error {
	if f.onCheck != nil {
		f.onCheck()
	}
	defer f.lock()()
	if now, ok := f.players[p.ID]; !ok || now.PasswordHash != p.PasswordHash || now.State == store.StateBlocked {
		return store.ErrChanged
	}
	f.sessions[hash] = fakeSession{player: p.ID, expires: expires}
	return nil
}

func (f *fakeStore) SessionByToken(_ context.Context, hash string, now time.Time) (store.Session, error) {
	defer f.lock()()
	s, ok := f.sessions[hash]
	if !ok || !s.expires.After(now) {
		return store.Session{}, store.ErrNotFound
	}
	return store.Session{Player: f.players[s.player], AdminUntil: s.adminUntil, AdminEnds: s.adminEnds}, nil
}

func (f *fakeStore) DeleteSession(_ context.Context, hash string, _ time.Time) error {
	defer f.lock()()
	delete(f.sessions, hash)
	return nil
}

func (f *fakeStore) endSessions(id int64, keep string) {
	for hash, s := range f.sessions {
		if s.player == id && hash != keep {
			delete(f.sessions, hash)
		}
	}
}

func (f *fakeStore) SetPassword(_ context.Context, id int64, oldHash, newHash string, token store.NewToken) error {
	defer f.lock()()
	p := f.players[id]
	if p.PasswordHash != oldHash {
		return store.ErrChanged
	}
	p.PasswordHash, p.SecretKind, p.SecretEndsAt = newHash, store.SecretPassword, nil
	f.players[id] = p
	f.endSessions(id, token.Old)
	if s, ok := f.sessions[token.Old]; ok {
		delete(f.sessions, token.Old)
		s.expires = token.Expires
		f.sessions[token.New] = s
	}
	return nil
}

func (f *fakeStore) RehashPassword(_ context.Context, id int64, _, newHash string) error {
	defer f.lock()()
	p := f.players[id]
	p.PasswordHash = newHash
	f.players[id] = p
	return nil
}

func (f *fakeStore) setAdmin(hash string, change func(s *fakeSession)) error {
	defer f.lock()()
	if s, ok := f.sessions[hash]; ok {
		change(&s)
		f.sessions[hash] = s
	}
	return nil
}

func (f *fakeStore) OpenAdmin(_ context.Context, hash string, until, ends time.Time) error {
	return f.setAdmin(hash, func(s *fakeSession) { s.adminUntil, s.adminEnds = until, ends })
}

func (f *fakeStore) KeepAdmin(_ context.Context, hash string, until time.Time) error {
	return f.setAdmin(hash, func(s *fakeSession) { s.adminUntil = until })
}

func (f *fakeStore) CloseAdmin(_ context.Context, hash string) error {
	return f.setAdmin(hash, func(s *fakeSession) { s.adminUntil, s.adminEnds = time.Time{}, time.Time{} })
}

func (f *fakeStore) LogSecurity(_ context.Context, e store.SecurityEvent) error {
	defer f.lock()()
	if f.noLog {
		return errBroken
	}
	e.ID = int64(len(f.security) + 1)
	f.security = append(f.security, e)
	return nil
}

func (f *fakeStore) SecurityLog(_ context.Context, before int64, _ int) ([]store.SecurityEvent, bool, error) {
	defer f.lock()()
	out := []store.SecurityEvent{}
	for i := len(f.security) - 1; i >= 0; i-- {
		if e := f.security[i]; before == 0 || e.ID < before {
			out = append(out, e)
		}
	}
	return out, false, nil
}

func (f *fakeStore) Users(_ context.Context, search, after string, _ int) ([]store.User, string, error) {
	defer f.lock()()
	if after != "" {
		return nil, "", store.ErrCursor
	}
	out := []store.User{}
	for id := int64(1); id <= f.nextID; id++ {
		if p, ok := f.players[id]; ok && strings.Contains(strings.ToLower(p.Name), strings.ToLower(search)) {
			out = append(out, store.User{ID: p.ID, Name: p.Name, State: p.State, Admin: p.Admin, Sample: f.samples[p.ID]})
		}
	}
	return out, "", nil
}

func (f *fakeStore) WaitingCount(context.Context) (int, error) {
	if f.onCount != nil {
		f.onCount()
	}
	defer f.lock()()
	n := 0
	for _, p := range f.players {
		if p.State == store.StateWaiting {
			n++
		}
	}
	return n, nil
}

func (f *fakeStore) record(actor, action, target string) {
	f.activity = append(f.activity, store.Activity{ID: int64(len(f.activity) + 1), Actor: actor, Action: action, Target: target})
}

func (f *fakeStore) change(id int64, actor, action, from string, change func(p *store.Player)) error {
	defer f.lock()()
	p, ok := f.players[id]
	switch {
	case f.broken:
		return errBroken
	case !ok || from != "" && p.State != from && !p.Admin:
		return store.ErrChanged
	case p.Admin:
		return store.ErrIsAdmin
	}
	change(&p)
	f.players[id] = p
	f.record(actor, action, p.Name)
	return nil
}

func (f *fakeStore) Accept(_ context.Context, id int64, actor string) error {
	return f.change(id, actor, store.ActionAccept, store.StateWaiting, func(p *store.Player) { p.State = store.StateAccepted })
}

func (f *fakeStore) Decline(_ context.Context, id int64, actor string) error {
	err := f.change(id, actor, store.ActionDecline, store.StateWaiting, func(*store.Player) { f.endSessions(id, "") })
	if err == nil {
		defer f.lock()()
		delete(f.players, id)
	}
	return err
}

func (f *fakeStore) Block(_ context.Context, id int64, actor string) error {
	return f.change(id, actor, store.ActionBlock, store.StateAccepted, func(p *store.Player) {
		p.State = store.StateBlocked
		f.endSessions(id, "")
	})
}

func (f *fakeStore) Unblock(_ context.Context, id int64, actor string) error {
	return f.change(id, actor, store.ActionUnblock, store.StateBlocked, func(p *store.Player) { p.State = store.StateAccepted })
}

func (f *fakeStore) ResetPassword(_ context.Context, id int64, hash, actor string) error {
	return f.change(id, actor, store.ActionResetPassword, "", func(p *store.Player) {
		end := f.now().AddDate(0, 0, store.TemporaryDays)
		p.PasswordHash, p.SecretKind, p.SecretEndsAt = hash, store.SecretTemporary, &end
		f.endSessions(id, "")
	})
}

func (f *fakeStore) AdminActivity(_ context.Context, before int64, _ int) ([]store.Activity, bool, error) {
	defer f.lock()()
	out := []store.Activity{}
	for i := len(f.activity) - 1; i >= 0; i-- {
		if a := f.activity[i]; before == 0 || a.ID < before {
			out = append(out, a)
		}
	}
	return out, false, nil
}

func (f *fakeStore) FeatureFlags(context.Context) (map[string]feature.Change, error) {
	return nil, nil
}

func (f *fakeStore) SetFeatureFlag(_ context.Context, id, name string, c feature.Change) error {
	defer f.lock()()
	if f.broken {
		return errBroken
	}
	f.flags[id] = c
	f.record(c.By, "feature", name)
	return nil
}

func (f *fakeStore) EndGameByAdmin(_ context.Context, admin, starter string) error {
	defer f.lock()()
	f.current = nil
	f.record(admin, store.ActionEndGame, starter)
	return nil
}
