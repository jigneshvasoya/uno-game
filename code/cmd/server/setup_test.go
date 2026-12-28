package main

import (
	"context"
	"errors"
	"strings"
	"testing"

	"github.com/jigneshvasoya/uno-game/code/internal/password"
	"github.com/jigneshvasoya/uno-game/code/internal/server"
	"github.com/jigneshvasoya/uno-game/code/internal/store"
)

// fakeSetup keeps players by lower-case name.
type fakeSetup struct {
	players map[string]store.Player
	samples []store.SampleUser
	writes  int
	down    error
}

func (f *fakeSetup) PlayerByName(_ context.Context, name string) (store.Player, error) {
	p, ok := f.players[strings.ToLower(name)]
	if f.down != nil {
		return p, f.down
	}
	if !ok {
		return p, store.ErrNotFound
	}
	return p, nil
}

func (f *fakeSetup) CreateAdmin(_ context.Context, name, hash string) error {
	f.writes++
	f.players[strings.ToLower(name)] = store.Player{Name: name, PasswordHash: hash, Admin: true,
		State: store.StateAccepted, SecretKind: store.SecretPassword}
	return nil
}

func (f *fakeSetup) SetAdmin(ctx context.Context, name, hash string) error {
	return f.CreateAdmin(ctx, name, hash)
}

func (f *fakeSetup) SampleUsers(context.Context) (int, error) { return len(f.samples), f.down }

func (f *fakeSetup) AddSampleUsers(_ context.Context, users []store.SampleUser) (int64, error) {
	f.samples = append(f.samples, users...)
	return int64(len(users)), nil
}

func (f *fakeSetup) DeleteSampleUsers(context.Context) (int64, error) {
	n := len(f.samples)
	f.samples = nil
	return int64(n), nil
}

// REQ-012-AC13 to AC16
func TestAdminFromTheSettingsFileIsReadyAtStart(t *testing.T) {
	ctx := context.Background()
	const pw, other = "harbor mint 42", "copper lantern 7"
	db := &fakeSetup{players: map[string]store.Player{
		"maya": {Name: "Maya", State: store.StateWaiting, SecretKind: store.SecretNone},
	}}
	step := func(what, name, pw, want string, writes int) {
		t.Helper()
		t.Run(what, func(t *testing.T) {
			db.writes = 0
			msg, err := setupAdmin(ctx, db, name, pw, "")
			if err != nil || !strings.Contains(msg, want) || want == "" && msg != "" {
				t.Errorf("setupAdmin(%q): %q, %v, want %q", name, msg, err, want)
			}
			if db.writes != writes {
				t.Errorf("setupAdmin(%q) saved %d times, want %d", name, db.writes, writes)
			}
			if pw != "" && strings.Contains(msg, pw) {
				t.Errorf("the message shows the password: %q", msg)
			}
		})
	}
	matches := func(name, pw string) bool {
		ok, err := password.Check(ctx, db.players[name].PasswordHash, pw)
		return ok && err == nil
	}

	step("no settings change nothing", "", "", "", 0)
	step("a name without a password changes nothing", "Boss", "", "", 0)
	step("a short password is refused", "", "too short", "at least 12", 0)
	step("a common password is refused", "", "123456789012", "too common", 0)
	step("a password with the admin's name in it is refused", "", "my ADMIN words", "admin's name", 0)
	step("a name that is not allowed is refused", "no/slash", pw, "ADMIN_NAME", 0)

	step("a missing admin is created", "", pw, "created the admin Admin", 1)
	step("the same password changes nothing", " ADMIN ", pw, "Admin is the admin", 0)
	step("another password replaces the old one", "Admin", other, "now with the password", 1)
	if !matches("admin", other) || matches("admin", pw) {
		t.Error("the new password did not replace the old one")
	}
	step("a player with that name becomes the admin", "maya", pw, "Maya is the admin, now", 1)
	if p := db.players["maya"]; !p.Admin || !matches("maya", pw) {
		t.Errorf("Maya: %+v", p)
	}
	blocked := db.players["maya"]
	blocked.Admin = false
	db.players["maya"] = blocked
	step("an admin who lost the role gets it back", "Maya", pw, "now with", 1) // right password, but no longer an admin

	db.down = errors.New("database down")
	if _, err := setupAdmin(ctx, db, "", pw, ""); !errors.Is(err, db.down) {
		t.Errorf("with the database down: %v", err)
	}
}

// REQ-012-AC20: the hash in the settings file does what the password did.
func TestAdminPasswordHashWorksLikeThePassword(t *testing.T) {
	ctx := context.Background()
	const pw = "harbor mint 42"
	env := func(name, pw string) func(string) string {
		return func(k string) string { return map[string]string{"ADMIN_NAME": name, "ADMIN_PASSWORD": pw}[k] }
	}
	for what, tc := range map[string][3]string{
		"a short password":           {"", "too short", "at least 12"},
		"a password with the name":   {"Maya", "my maya words", "admin's name"},
		"a name that is not allowed": {"no/slash", pw, "ADMIN_NAME"},
	} {
		if hash, err := hashAdminPassword(ctx, env(tc[0], tc[1])); hash != "" || err == nil || !strings.Contains(err.Error(), tc[2]) || strings.Contains(err.Error(), tc[1]) {
			t.Errorf("%s: %q, %v", what, hash, err)
		}
	}
	if hash, err := hashAdminPassword(ctx, env("", "")); hash != "" || err != nil {
		t.Errorf("without a password: %q, %v", hash, err)
	}
	hash, err := hashAdminPassword(ctx, env("", pw))
	if err != nil {
		t.Fatal(err)
	}

	db := &fakeSetup{players: map[string]store.Player{}}
	for i, tc := range []struct {
		pw, hash, want string
		writes         int
	}{
		{"", hash, "created the admin Admin", 1},
		{"", hash, "Admin is the admin", 1},                        // unchanged, so nobody is signed out
		{pw, hash, "Admin is the admin", 1},                        // the password counts, and is the same
		{"copper lantern 7", hash, "now with the password", 2},     // a new password in the file
		{"", hash, "now with the password", 3},                     // changed elsewhere: the file counts
		{"", hash[:len(hash)-4], "cannot be used", 3},              // cut short
		{"", "$2a$10$abcdefghijklmnopqrstuv", "cannot be used", 3}, // not Argon2id
	} {
		msg, err := setupAdmin(ctx, db, "", tc.pw, tc.hash)
		if err != nil || !strings.Contains(msg, tc.want) || db.writes != tc.writes || strings.Contains(msg, tc.hash) {
			t.Errorf("step %d: %q, %v, %d saves, want %q and %d", i, msg, err, db.writes, tc.want, tc.writes)
		}
	}
	if ok, err := password.Check(ctx, db.players["admin"].PasswordHash, pw); !ok || err != nil {
		t.Errorf("the password does not match the stored hash: %v", err)
	}
}

// REQ-014-AC1 to AC5
func TestSampleUsersFollowTheirSetting(t *testing.T) {
	ctx := context.Background()
	db := &fakeSetup{players: map[string]store.Player{}}
	run := func(value string) {
		t.Helper()
		if err := setup(ctx, db, func(k string) string {
			if k == "SAMPLE_USERS" {
				return value
			}
			return ""
		}); err != nil {
			t.Fatal(err)
		}
	}
	run("")
	if len(db.samples) != 0 || len(db.players) != 0 {
		t.Fatal("something was added without a setting")
	}
	run("true")
	run("True") // there are some already
	states, hashes := map[string]int{}, map[string]bool{}
	for _, u := range db.samples {
		states[u.State]++
		hashes[u.Hash] = true
		if name, ok := server.CheckName(u.Name); !ok || !strings.HasPrefix(name, "Sample ") {
			t.Errorf("name %q", u.Name)
		}
	}
	if states[store.StateAccepted] != 3 || states[store.StateWaiting] != 3 || len(hashes) != 6 || hashes[""] {
		t.Errorf("states %v, %d different hashes", states, len(hashes))
	}
	run("false")
	if len(db.samples) != 0 {
		t.Error("the sample users are still there")
	}
}
