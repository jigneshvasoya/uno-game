package store

import (
	"context"
	"errors"
	"net/url"
	"reflect"
	"testing"
	"time"

	"github.com/jigneshvasoya/uno-game/code/internal/feature"
)

func mustDo(t *testing.T, err error) {
	t.Helper()
	if err != nil {
		t.Fatal(err)
	}
}

func signUp(t *testing.T, s *Store, name string) Player {
	t.Helper()
	p, err := s.CreatePlayer(context.Background(), name, "hash of "+name)
	mustDo(t, err)
	return p
}

func byName(t *testing.T, s *Store, name string) Player {
	t.Helper()
	p, err := s.PlayerByName(context.Background(), name)
	mustDo(t, err)
	return p
}

func session(t *testing.T, s *Store, token string, id int64) {
	t.Helper()
	ctx := context.Background()
	p := Player{ID: id}
	mustDo(t, s.pool.QueryRow(ctx, `SELECT password_hash FROM players WHERE id = $1`, id).Scan(&p.PasswordHash))
	mustDo(t, s.CreateSession(ctx, token, p, time.Now().Add(time.Hour)))
}

func signedIn(s *Store, token string) bool {
	_, err := s.SessionByToken(context.Background(), token, time.Now())
	return err == nil
}

// did returns the activity, oldest first, as "actor action target".
func did(t *testing.T, s *Store) []string {
	t.Helper()
	list, _, err := s.AdminActivity(context.Background(), 0, 100)
	mustDo(t, err)
	out := []string{}
	for _, a := range list {
		out = append([]string{a.Actor + " " + a.Action + " " + a.Target}, out...)
	}
	return out
}

// REQ-004-AC9, REQ-011-AC6: updating a database from before passwords keeps
// the players, their results and a paused game, and signs everyone out.
func TestUpdateFromPinsKeepsPlayersAndTheirHistory(t *testing.T) {
	ctx := context.Background()
	admin := openClean(t)
	const name = "uno_migration_test"
	_, err := admin.pool.Exec(ctx, `DROP DATABASE IF EXISTS `+name)
	mustDo(t, err)
	_, err = admin.pool.Exec(ctx, `CREATE DATABASE `+name)
	mustDo(t, err)
	t.Cleanup(func() { _, _ = admin.pool.Exec(ctx, `DROP DATABASE IF EXISTS `+name+` WITH (FORCE)`) })
	u, err := url.Parse(testURL(t))
	mustDo(t, err)
	u.Path = "/" + name

	// The schema and data of the release before.
	s, err := Open(ctx, u.String())
	mustDo(t, err)
	_, err = s.pool.Exec(ctx, `DROP SCHEMA public CASCADE; CREATE SCHEMA public;
		CREATE TABLE schema_migrations (version INTEGER PRIMARY KEY, applied_at TIMESTAMPTZ NOT NULL DEFAULT now())`)
	mustDo(t, err)
	old, err := loadMigrations()
	mustDo(t, err)
	for i, m := range old[:2] {
		_, err := s.pool.Exec(ctx, m)
		mustDo(t, err)
		_, err = s.pool.Exec(ctx, `INSERT INTO schema_migrations (version) VALUES ($1)`, i+1)
		mustDo(t, err)
	}
	_, err = s.pool.Exec(ctx, `
		INSERT INTO players (name, pin_hash) VALUES ('Maya', 'bcrypt of a PIN'), ('Arjun', 'x');
		INSERT INTO sessions (token_hash, player_id, expires_at) VALUES ('tok', 1, now() + interval '1 day');
		INSERT INTO games (started_at, ended_at, played_ms) VALUES (now(), now(), 1000)`)
	mustDo(t, err)
	mustDo(t, s.SaveCurrent(ctx, 7, []byte(`{"state": "paused"}`)))
	s.Close()

	s, err = Open(ctx, u.String())
	mustDo(t, err)
	defer s.Close()
	p := byName(t, s, "maya")
	if p.ID != 1 || p.PasswordHash != "bcrypt of a PIN" || p.SecretKind != SecretPin || !p.MustChoosePassword() ||
		p.State != StateAccepted || p.Admin || p.SecretEndsAt == nil {
		t.Errorf("Maya after the update: %+v", p)
	}
	// REQ-004-AC12: the PIN ended with the update, and the clean-up at the same
	// start deletes it.
	end := time.Now()
	if !p.PinEnded(end) {
		t.Errorf("Maya's PIN ends at %v, want it to have ended", p.SecretEndsAt)
	}
	if signedIn(s, "tok") {
		t.Error("a session from before the update still works")
	}
	if v, data, ok, _ := s.LoadCurrent(ctx); !ok || v != 7 || string(data) != `{"state": "paused"}` {
		t.Errorf("the paused game became %d %s %v", v, data, ok)
	}
	if _, err := s.Game(ctx, 1); err != nil {
		t.Errorf("the history lost game 1: %v", err)
	}
	mustDo(t, s.SetAdmin(ctx, "Arjun", "new"))
	session(t, s, "maya", 1)
	if n, err := s.EndPins(ctx, p.SecretEndsAt.Add(-time.Second)); n != 0 || err != nil || !signedIn(s, "maya") {
		t.Errorf("before the end: %d PINs deleted, %v", n, err)
	}
	if n, err := s.EndPins(ctx, end); n != 1 || err != nil {
		t.Errorf("at the end: %d PINs deleted, %v", n, err)
	}
	if p := byName(t, s, "Maya"); p.PasswordHash != "" || p.SecretKind != SecretNone || !p.PinEnded(time.Now()) || signedIn(s, "maya") {
		t.Errorf("Maya after her PIN ended: %+v", p)
	}
	if p := byName(t, s, "Arjun"); p.PasswordHash != "new" || p.PinEnded(end.Add(time.Hour)) {
		t.Errorf("Arjun, who has a password: %+v", p)
	}
	mustDo(t, s.ResetPassword(ctx, 1, "temporary", "Arjun"))
	if p := byName(t, s, "Maya"); p.PinEnded(end.Add(time.Hour)) || !p.MustChoosePassword() {
		t.Errorf("Maya after a reset: %+v", p)
	}
	if n := signUp(t, s, "Priya"); n.State != StateWaiting || n.SecretKind != SecretPassword {
		t.Errorf("a new player after the update: %+v", n)
	}
}

// REQ-004-AC17: temporary passwords from before they had an end get 3 days.
func TestOldTemporaryPasswordsGetAnEnd(t *testing.T) {
	s := openClean(t)
	ctx := context.Background()
	maya, ben := signUp(t, s, "Maya"), signUp(t, s, "Ben")
	mustDo(t, s.ResetPassword(ctx, maya.ID, "temporary", "Admin"))
	_, err := s.pool.Exec(ctx, `UPDATE players SET secret_ends_at = NULL`)
	mustDo(t, err)
	if !byName(t, s, "Maya").TemporaryEnded(time.Now()) || byName(t, s, "Ben").TemporaryEnded(time.Now()) {
		t.Error("only a temporary password without an end counts as ended")
	}
	all, err := loadMigrations()
	mustDo(t, err)
	_, err = s.pool.Exec(ctx, all[6])
	mustDo(t, err)
	if p := byName(t, s, "Maya"); p.SecretEndsAt == nil || time.Until(*p.SecretEndsAt).Round(time.Hour) != 72*time.Hour {
		t.Errorf("Maya's temporary password ends at %v, want in 3 days", p.SecretEndsAt)
	}
	if p := byName(t, s, ben.Name); p.SecretEndsAt != nil {
		t.Errorf("Ben's own password ends at %v", p.SecretEndsAt)
	}
}

// REQ-011-AC1, AC4, AC5
func TestSignUpIsAcceptedOrDeclinedOnlyOnce(t *testing.T) {
	s := openClean(t)
	ctx := context.Background()
	priya, ben := signUp(t, s, "Priya"), signUp(t, s, "Ben")
	if priya.State != StateWaiting {
		t.Fatalf("a new player is %q", priya.State)
	}
	session(t, s, "priya", priya.ID)
	session(t, s, "ben", ben.ID)
	mustDo(t, s.Accept(ctx, priya.ID, "Maya"))
	if byName(t, s, "Priya").State != StateAccepted || !signedIn(s, "priya") {
		t.Error("Priya is not accepted and signed in")
	}
	mustDo(t, s.Decline(ctx, ben.ID, "Maya"))
	if _, err := s.PlayerByName(ctx, "Ben"); !errors.Is(err, ErrNotFound) || signedIn(s, "ben") {
		t.Errorf("Ben still exists or is signed in: %v", err)
	}
	signUp(t, s, "Ben") // the name is free again

	// Only a waiting player can be accepted or declined, so a second admin's
	// answer changes nothing.
	for name, change := range map[string]func(context.Context, int64, string) error{"accept": s.Accept, "decline": s.Decline} {
		for _, id := range []int64{priya.ID, ben.ID} {
			if err := change(ctx, id, "Sofia"); !errors.Is(err, ErrChanged) {
				t.Errorf("%s %d again: %v, want ErrChanged", name, id, err)
			}
		}
	}
	// REQ-012-AC12
	if got, want := did(t, s), []string{"Maya accept Priya", "Maya decline Ben"}; !reflect.DeepEqual(got, want) {
		t.Errorf("activity %q, want %q", got, want)
	}
}

// REQ-012-AC7, AC9, AC10, AC12
func TestBlockAndPasswordResetSignThePlayerOut(t *testing.T) {
	s := openClean(t)
	ctx := context.Background()
	arjun, maya := signUp(t, s, "Arjun"), signUp(t, s, "Maya")
	if err := s.Block(ctx, arjun.ID, "Maya"); !errors.Is(err, ErrChanged) {
		t.Errorf("blocking a waiting player: %v", err)
	}
	mustDo(t, s.Accept(ctx, arjun.ID, "Maya"))
	session(t, s, "a", arjun.ID)
	mustDo(t, s.Block(ctx, arjun.ID, "Maya"))
	if byName(t, s, "Arjun").State != StateBlocked || signedIn(s, "a") {
		t.Error("Arjun is not blocked and signed out")
	}
	if err := s.Block(ctx, arjun.ID, "Maya"); !errors.Is(err, ErrChanged) {
		t.Errorf("blocking twice: %v", err)
	}
	mustDo(t, s.Unblock(ctx, arjun.ID, "Maya"))
	if err := s.Unblock(ctx, arjun.ID, "Maya"); !errors.Is(err, ErrChanged) {
		t.Errorf("unblocking twice: %v", err)
	}
	session(t, s, "a", arjun.ID)
	mustDo(t, s.ResetPassword(ctx, arjun.ID, "temporary", "Maya"))
	// REQ-004-AC17
	if p := byName(t, s, "Arjun"); p.SecretEndsAt == nil || p.TemporaryEnded(p.CreatedAt.AddDate(0, 0, 3)) || !p.TemporaryEnded(time.Now().AddDate(0, 0, 3).Add(time.Minute)) {
		t.Errorf("the temporary password ends at %v", p.SecretEndsAt)
	}
	if p := byName(t, s, "Arjun"); p.PasswordHash != "temporary" || !p.MustChoosePassword() || p.State != StateAccepted || signedIn(s, "a") {
		t.Errorf("after a reset: %+v", p)
	}

	mustDo(t, s.SetAdmin(ctx, "Maya", "new"))
	for name, err := range map[string]error{"block": s.Block(ctx, maya.ID, "Maya"), "reset": s.ResetPassword(ctx, maya.ID, "x", "Maya")} {
		if !errors.Is(err, ErrIsAdmin) {
			t.Errorf("%s an admin: %v, want ErrIsAdmin", name, err)
		}
	}
	want := []string{"Maya accept Arjun", "Maya block Arjun", "Maya unblock Arjun", "Maya reset-password Arjun", "Server computer set-admin Maya"}
	if got := did(t, s); !reflect.DeepEqual(got, want) {
		t.Errorf("activity %q, want %q", got, want)
	}
}

// REQ-004-AC8, REQ-012-AC7, AC9: a sign-in whose password was checked before a
// change gets no session once the change is made, also when the change is not
// committed yet as the session is created.
func TestSignInFailsWhenTheAccountChangesMeanwhile(t *testing.T) {
	s := openClean(t)
	ctx := context.Background()
	for name, change := range map[string]string{
		"a new password": `UPDATE players SET password_hash = 'new' WHERE id = $1`,
		"a block":        `UPDATE players SET state = 'blocked' WHERE id = $1`,
		"a decline":      `DELETE FROM players WHERE id = $1`,
	} {
		t.Run(name, func(t *testing.T) {
			p := signUp(t, s, name) // as the sign-in read it
			tx, err := s.pool.Begin(ctx)
			mustDo(t, err)
			_, err = tx.Exec(ctx, change, p.ID)
			mustDo(t, err)
			created := make(chan error, 1)
			go func() { created <- s.CreateSession(ctx, name, p, time.Now().Add(time.Hour)) }()
			select {
			case err := <-created:
				t.Errorf("the session did not wait for the change: %v", err)
				created <- err
			case <-time.After(200 * time.Millisecond):
			}
			mustDo(t, tx.Commit(ctx))
			if err := <-created; !errors.Is(err, ErrChanged) {
				t.Errorf("%v, want ErrChanged", err)
			}
			if signedIn(s, name) {
				t.Error("signed in with the old account")
			}
		})
	}
}

// DES-006, Failure handling: a change is undone when its activity entry
// cannot be saved.
func TestAdminChangeIsUndoneWithoutItsActivityEntry(t *testing.T) {
	s := openClean(t)
	ctx := context.Background()
	p := signUp(t, s, "Priya")
	mustDo(t, s.SaveCurrent(ctx, 1, []byte(`{}`)))
	_, err := s.pool.Exec(ctx, `ALTER TABLE admin_activity ADD CONSTRAINT broken CHECK (false) NOT VALID`)
	mustDo(t, err)
	t.Cleanup(func() { _, _ = s.pool.Exec(ctx, `ALTER TABLE admin_activity DROP CONSTRAINT IF EXISTS broken`) })
	for name, err := range map[string]error{
		"accept":  s.Accept(ctx, p.ID, "Maya"),
		"decline": s.Decline(ctx, p.ID, "Maya"),
		"reset":   s.ResetPassword(ctx, p.ID, "x", "Maya"),
		"admin":   s.SetAdmin(ctx, "Priya", "x"),
		"end":     s.EndGameByAdmin(ctx, "Maya", "Arjun"),
		"flag":    s.SetFeatureFlag(ctx, feature.SignUps, "New sign-ups", feature.Change{By: "Maya", At: time.Now()}),
	} {
		if err == nil {
			t.Errorf("%s succeeded without an activity entry", name)
		}
	}
	if got := byName(t, s, "Priya"); got != p {
		t.Errorf("Priya changed to %+v", got)
	}
	if _, _, ok, _ := s.LoadCurrent(ctx); !ok {
		t.Error("the game was ended")
	}
	if f, _ := s.FeatureFlags(ctx); len(f) != 0 {
		t.Errorf("flags %v", f)
	}
}

// REQ-012-AC1
func TestAdminRoleCanBeGivenAndRemoved(t *testing.T) {
	s := openClean(t)
	ctx := context.Background()
	p := signUp(t, s, "Maya")
	session(t, s, "m", p.ID)
	if err := s.SetAdmin(ctx, "Nobody", "x"); !errors.Is(err, ErrNotFound) {
		t.Errorf("unknown name: %v", err)
	}
	mustDo(t, s.SetAdmin(ctx, "maya", "new"))
	if p := byName(t, s, "Maya"); !p.Admin || p.State != StateAccepted || p.PasswordHash != "new" || p.MustChoosePassword() || signedIn(s, "m") {
		t.Errorf("after set: %+v", p)
	}
	if names, err := s.Admins(ctx); err != nil || !reflect.DeepEqual(names, []string{"Maya"}) {
		t.Errorf("Admins = %v, %v", names, err)
	}
	session(t, s, "m", p.ID)
	mustDo(t, s.RemoveAdmin(ctx, "Maya"))
	if p := byName(t, s, "Maya"); p.Admin || p.State != StateAccepted || signedIn(s, "m") {
		t.Errorf("after remove: %+v", p)
	}
	if err := s.RemoveAdmin(ctx, "Maya"); !errors.Is(err, ErrChanged) {
		t.Errorf("remove twice: %v", err)
	}
}

// REQ-004-AC8, AC10, REQ-012-AC5
func TestNewPasswordEndsSignInsOnOtherDevices(t *testing.T) {
	s := openClean(t)
	ctx := context.Background()
	p := signUp(t, s, "Maya")
	mustDo(t, s.ResetPassword(ctx, p.ID, "temporary", "Admin"))
	session(t, s, "here", p.ID)
	session(t, s, "there", p.ID)
	swap := NewToken{Old: "here", New: "here2", Expires: time.Now().Add(time.Hour)}
	if err := s.SetPassword(ctx, p.ID, "out of date", "new", swap); !errors.Is(err, ErrChanged) || !signedIn(s, "there") {
		t.Errorf("changing from an old hash: %v", err)
	}
	mustDo(t, s.SetPassword(ctx, p.ID, "temporary", "new", swap))
	if got := byName(t, s, "Maya"); got.PasswordHash != "new" || got.MustChoosePassword() || got.SecretEndsAt != nil {
		t.Errorf("after choosing: %+v", got)
	}
	if !signedIn(s, "here2") || signedIn(s, "here") || signedIn(s, "there") {
		t.Error("want only the session that changed the password kept, with its new token")
	}
	mustDo(t, s.RehashPassword(ctx, p.ID, "new", "newer"))
	if got := byName(t, s, "Maya"); got.PasswordHash != "newer" || !signedIn(s, "here2") {
		t.Errorf("after rehash: %+v", got)
	}

	// REQ-012-AC5, AC17: use keeps the admin area open, but not past its end,
	// and does not open one that is closed.
	now := time.Now().Truncate(time.Millisecond)
	check := func(what string, until, ends time.Time) {
		t.Helper()
		got, err := s.SessionByToken(ctx, "here2", time.Now())
		if err != nil || !got.AdminUntil.Equal(until) || !got.AdminEnds.Equal(ends) {
			t.Errorf("%s: until %v, ends %v, %v; want %v, %v", what, got.AdminUntil, got.AdminEnds, err, until, ends)
		}
	}
	mustDo(t, s.KeepAdmin(ctx, "here2", now.Add(time.Hour)))
	check("kept while closed", time.Time{}, time.Time{})
	ends := now.Add(4 * time.Hour)
	mustDo(t, s.OpenAdmin(ctx, "here2", now.Add(30*time.Minute), ends))
	check("opened", now.Add(30*time.Minute), ends)
	mustDo(t, s.KeepAdmin(ctx, "here2", now.Add(time.Hour)))
	check("used", now.Add(time.Hour), ends)
	mustDo(t, s.KeepAdmin(ctx, "here2", now.Add(5*time.Hour)))
	check("used near its end", ends, ends)
	mustDo(t, s.CloseAdmin(ctx, "here2"))
	check("closed", time.Time{}, time.Time{})
}

// REQ-012-AC18, AC19
func TestSecurityLogKeepsEntriesFor90Days(t *testing.T) {
	s := openClean(t)
	ctx := context.Background()
	p := signUp(t, s, "Priya")
	for _, e := range []SecurityEvent{
		{Event: EventSignUp, PlayerID: p.ID, Name: "Priya", Address: "203.0.113.9"},
		{Event: EventGameEnded}, // by nobody: 24 hours passed
		{Event: EventSignIn, PlayerID: p.ID, Name: "Priya", Address: "2001:db8:1:2::/64"},
	} {
		mustDo(t, s.LogSecurity(ctx, e))
	}
	mustDo(t, s.Decline(ctx, p.ID, "Maya")) // the log outlives the account
	page, more, err := s.SecurityLog(ctx, 0, 2)
	if err != nil || !more || len(page) != 2 || page[0].Event != EventSignIn || page[0].Address != "2001:db8:1:2::/64" ||
		page[0].PlayerID != p.ID || page[1].Event != EventGameEnded || page[1].PlayerID != 0 || page[1].Address != "" {
		t.Fatalf("first page %+v, %v, %v", page, more, err)
	}
	rest, more, err := s.SecurityLog(ctx, page[1].ID, 2)
	if err != nil || more || len(rest) != 1 || rest[0].Name != "Priya" || rest[0].At.IsZero() {
		t.Fatalf("second page %+v, %v, %v", rest, more, err)
	}
	mustDo(t, s.TrimSecurityLog(ctx, time.Now().AddDate(0, 0, 89)))
	if left, _, _ := s.SecurityLog(ctx, 0, 5); len(left) != 3 {
		t.Errorf("after 89 days %d entries are left, want 3", len(left))
	}
	mustDo(t, s.TrimSecurityLog(ctx, time.Now().AddDate(0, 0, 91)))
	if left, _, _ := s.SecurityLog(ctx, 0, 5); len(left) != 0 {
		t.Errorf("after 91 days %d entries are left, want none", len(left))
	}
}

// REQ-012-AC6: waiting sign-ups first, oldest first, then by name.
func TestUsersAreListedInPagesWithWaitingOnesFirst(t *testing.T) {
	s := openClean(t)
	ctx := context.Background()
	for _, n := range []string{"zoe", "Ben", "Maya", "arjun", "Late", "Early_100%"} {
		p := signUp(t, s, n)
		if n != "zoe" && n != "Ben" {
			mustDo(t, s.Accept(ctx, p.ID, "Admin"))
		}
	}
	want := []string{"zoe", "Ben", "arjun", "Early_100%", "Late", "Maya"}
	for limit := 1; limit <= 7; limit++ {
		var got []string
		after := ""
		for {
			users, next, err := s.Users(ctx, "", after, limit)
			mustDo(t, err)
			for _, u := range users {
				got = append(got, u.Name)
			}
			if after = next; next == "" {
				break
			}
		}
		if !reflect.DeepEqual(got, want) {
			t.Errorf("%d at a time: %q, want %q", limit, got, want)
		}
	}
	for search, want := range map[string]int{"MA": 1, "a": 4, "%": 1, "_": 1, "nobody": 0} {
		if users, _, err := s.Users(ctx, search, "", 50); err != nil || len(users) != want {
			t.Errorf("search %q found %d (%v), want %d", search, len(users), err, want)
		}
	}
	if n, err := s.WaitingCount(ctx); err != nil || n != 2 {
		t.Errorf("WaitingCount = %d, %v", n, err)
	}
	for _, bad := range []string{"x", "w", "wx", "7"} {
		if _, _, err := s.Users(ctx, "", bad, 5); !errors.Is(err, ErrCursor) {
			t.Errorf("cursor %q: %v, want ErrCursor", bad, err)
		}
	}
}

// REQ-013-AC1, AC3, REQ-012-AC11, AC12
func TestFeatureChangesAndEndedGamesAreInTheActivity(t *testing.T) {
	s := openClean(t)
	ctx := context.Background()
	at := time.Now().Truncate(time.Millisecond)
	for _, on := range []bool{false, true, false} {
		mustDo(t, s.SetFeatureFlag(ctx, feature.SignUps, "New sign-ups", feature.Change{On: on, By: "Maya", At: at}))
	}
	flags, err := s.FeatureFlags(ctx)
	if c := flags[feature.SignUps]; err != nil || len(flags) != 1 || c.On || c.By != "Maya" || !c.At.Equal(at) {
		t.Errorf("FeatureFlags = %+v, %v", flags, err)
	}
	mustDo(t, s.SaveCurrent(ctx, 1, []byte(`{}`)))
	mustDo(t, s.EndGameByAdmin(ctx, "Maya", "Arjun"))
	if _, _, ok, _ := s.LoadCurrent(ctx); ok {
		t.Error("the game is still saved")
	}
	want := []string{"Maya feature-off New sign-ups", "Maya feature-on New sign-ups", "Maya feature-off New sign-ups", "Maya end-game Arjun"}
	if got := did(t, s); !reflect.DeepEqual(got, want) {
		t.Errorf("activity %q, want %q", got, want)
	}
	page, more, err := s.AdminActivity(ctx, 0, 3)
	if err != nil || !more || len(page) != 3 {
		t.Fatalf("first page %v %v %v", page, more, err)
	}
	if rest, more, _ := s.AdminActivity(ctx, page[2].ID, 3); more || len(rest) != 1 {
		t.Errorf("second page %v %v", rest, more)
	}
}
