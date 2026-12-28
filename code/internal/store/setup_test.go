package store

import (
	"context"
	"errors"
	"reflect"
	"testing"
)

// REQ-012-AC13
func TestNewAdminIsAcceptedAndRecorded(t *testing.T) {
	s := openClean(t)
	ctx := context.Background()
	mustDo(t, s.CreateAdmin(ctx, "Admin", "hash"))
	if p := byName(t, s, "admin"); !p.Admin || p.State != StateAccepted || p.PasswordHash != "hash" || p.MustChoosePassword() {
		t.Errorf("created %+v", p)
	}
	if err := s.CreateAdmin(ctx, "ADMIN", "other"); !errors.Is(err, ErrNameTaken) {
		t.Errorf("a taken name: %v", err)
	}
	if got, want := did(t, s), []string{"Server computer set-admin Admin"}; !reflect.DeepEqual(got, want) {
		t.Errorf("activity %v, want %v", got, want)
	}
}

// REQ-014-AC1, AC4, AC5
func TestSampleUsersNeverReplaceOrDeleteRealPlayers(t *testing.T) {
	s := openClean(t)
	ctx := context.Background()
	real := signUp(t, s, "Sample Ben")
	list := []SampleUser{
		{"Sample Asha", "a", StateAccepted}, {"sample ben", "b", StateAccepted},
		{"Sample Chloe", "c", StateAccepted}, {"Sample Dev", "d", StateWaiting}, {"Sample Elena", "e", StateWaiting},
	}
	if n, err := s.AddSampleUsers(ctx, list); n != 4 || err != nil {
		t.Fatalf("added %d, %v, want 4", n, err)
	}
	if n, err := s.SampleUsers(ctx); n != 4 || err != nil {
		t.Errorf("%d sample users, %v, want 4", n, err)
	}
	if p := byName(t, s, "Sample Ben"); p.ID != real.ID || p.PasswordHash != real.PasswordHash {
		t.Errorf("the real player became %+v", p)
	}
	if a, d := byName(t, s, "Sample Asha"), byName(t, s, "Sample Dev"); a.State != StateAccepted || d.State != StateWaiting || a.Admin {
		t.Errorf("states: %+v, %+v", a, d)
	}

	// A reset alone keeps the mark. Choosing a password or becoming an admin
	// makes an ordinary account.
	// REQ-014-AC6: only the real ones are marked.
	users, _, err := s.Users(ctx, "sample", "", 50)
	mustDo(t, err)
	for _, u := range users {
		if u.Sample != (u.Name != "Sample Ben") {
			t.Errorf("%s has the mark: %v", u.Name, u.Sample)
		}
	}
	asha, chloe := byName(t, s, "Sample Asha"), byName(t, s, "Sample Chloe")
	mustDo(t, s.ResetPassword(ctx, asha.ID, "temporary", "Admin"))
	session(t, s, "asha", asha.ID)
	mustDo(t, s.ResetPassword(ctx, chloe.ID, "temporary", "Admin"))
	mustDo(t, s.SetPassword(ctx, chloe.ID, "temporary", "chosen", NewToken{}))
	mustDo(t, s.SetAdmin(ctx, "Sample Elena", "new"))
	if n, err := s.DeleteSampleUsers(ctx); n != 2 || err != nil {
		t.Errorf("deleted %d, %v, want 2", n, err)
	}
	for _, name := range []string{"Sample Asha", "Sample Dev"} {
		if _, err := s.PlayerByName(ctx, name); !errors.Is(err, ErrNotFound) {
			t.Errorf("%s: %v, want deleted", name, err)
		}
	}
	for _, name := range []string{"Sample Ben", "Sample Chloe", "Sample Elena"} {
		byName(t, s, name)
	}
}
