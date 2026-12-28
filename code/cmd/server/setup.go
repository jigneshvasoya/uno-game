package main

import (
	"context"
	"crypto/rand"
	"errors"
	"fmt"
	"log"
	"strings"

	"github.com/jigneshvasoya/uno-game/code/internal/password"
	"github.com/jigneshvasoya/uno-game/code/internal/server"
	"github.com/jigneshvasoya/uno-game/code/internal/store"
)

// defaultAdmin is the admin's name when ADMIN_NAME is not set.
const defaultAdmin = "Admin"

// setupStore is what setup needs from internal/store.
type setupStore interface {
	PlayerByName(ctx context.Context, name string) (store.Player, error)
	CreateAdmin(ctx context.Context, name, hash string) error
	SetAdmin(ctx context.Context, name, hash string) error
	SampleUsers(ctx context.Context) (int, error)
	AddSampleUsers(ctx context.Context, users []store.SampleUser) (int64, error)
	DeleteSampleUsers(ctx context.Context) (int64, error)
}

// setup creates the admin and the sample users that the settings ask for. It
// runs before the server answers requests, so that nobody can sign up with
// the admin's name first (DES-006). It fails only when the database does.
func setup(ctx context.Context, db setupStore, getenv func(string) string) error {
	msg, err := setupAdmin(ctx, db, getenv("ADMIN_NAME"), getenv("ADMIN_PASSWORD"), getenv("ADMIN_PASSWORD_HASH"))
	if err != nil {
		return fmt.Errorf("set up the admin: %w", err)
	}
	logSetup(msg)
	on := strings.EqualFold(strings.TrimSpace(getenv("SAMPLE_USERS")), "true")
	if msg, err = setupSamples(ctx, db, on); err != nil {
		return fmt.Errorf("set up the sample users: %w", err)
	}
	logSetup(msg)
	return nil
}

// logSetup logs with a prefix that scripts/stack.sh looks for.
func logSetup(msg string) {
	if msg != "" {
		log.Printf("setup: %s", msg) //nolint:gosec // holds only counts and names that passed server.CheckName
	}
}

// adminName returns the admin's name from the settings, or why it is refused.
func adminName(name string) (string, error) {
	if strings.TrimSpace(name) == "" {
		name = defaultAdmin
	}
	name, ok := server.CheckName(name)
	if !ok {
		return "", errors.New("no admin was set: ADMIN_NAME needs 1 to 20 letters, digits or spaces")
	}
	return name, nil
}

// checkAdminPassword returns why pw is refused for the admin called name
// (REQ-012-AC15). It never holds the password.
func checkAdminPassword(name, pw string) error {
	problem := password.Problem(pw, name, true)
	if problem == "" && strings.Contains(strings.ToLower(pw), strings.ToLower(name)) {
		problem = "The password can't contain the admin's name."
	}
	if problem != "" {
		return errors.New("the admin was not set: ADMIN_PASSWORD was refused. " + problem)
	}
	return nil
}

// hashAdminPassword returns the hash that scripts/stack.sh keeps in the
// settings file in place of the password (REQ-012-AC20, ADR-013), or "" when
// there is no password.
func hashAdminPassword(ctx context.Context, getenv func(string) string) (string, error) {
	pw := getenv("ADMIN_PASSWORD")
	if pw == "" {
		return "", nil
	}
	name, err := adminName(getenv("ADMIN_NAME"))
	if err != nil {
		return "", err
	}
	if err := checkAdminPassword(name, pw); err != nil {
		return "", err
	}
	return password.Hash(ctx, pw)
}

// setupAdmin gives the admin the password from the settings, or the one that
// a hash there was made from (REQ-012-AC13 to AC16, AC20), and returns what it
// did, never with either.
func setupAdmin(ctx context.Context, db setupStore, name, pw, hash string) (string, error) {
	if pw == "" && hash == "" {
		return "", nil
	}
	name, err := adminName(name)
	if err != nil {
		return err.Error(), nil
	}
	if pw != "" {
		if err := checkAdminPassword(name, pw); err != nil {
			return err.Error(), nil
		}
	} else if !password.Usable(hash) {
		return "the admin was not set: ADMIN_PASSWORD_HASH cannot be used. Set ADMIN_PASSWORD again and run scripts/stack.sh up", nil
	}

	p, err := db.PlayerByName(ctx, name)
	if err != nil && !errors.Is(err, store.ErrNotFound) {
		return "", err
	}
	exists := err == nil
	if exists && p.Admin && p.State == store.StateAccepted && p.SecretKind == store.SecretPassword {
		same := pw == "" && p.PasswordHash == hash
		if pw != "" {
			if same, err = password.Check(ctx, p.PasswordHash, pw); err != nil {
				return "", err
			}
		}
		if same {
			return p.Name + " is the admin", nil
		}
	}
	if pw != "" {
		if hash, err = password.Hash(ctx, pw); err != nil {
			return "", err
		}
	}
	if !exists {
		return "created the admin " + name, db.CreateAdmin(ctx, name, hash)
	}
	return p.Name + " is the admin, now with the password from the settings", db.SetAdmin(ctx, p.Name, hash)
}

// sampleUsers are the names from DES-006, Sample users.
var sampleUsers = []store.SampleUser{
	{Name: "Sample Asha", State: store.StateAccepted},
	{Name: "Sample Ben", State: store.StateAccepted},
	{Name: "Sample Chloe", State: store.StateAccepted},
	{Name: "Sample Dev", State: store.StateWaiting},
	{Name: "Sample Elena", State: store.StateWaiting},
	{Name: "Sample Farid", State: store.StateWaiting},
}

// setupSamples adds the sample users when there are none, or deletes them
// when they are off (REQ-014), and returns what it did.
func setupSamples(ctx context.Context, db setupStore, on bool) (string, error) {
	if !on {
		n, err := db.DeleteSampleUsers(ctx)
		if n == 0 {
			return "", err
		}
		return fmt.Sprintf("deleted %d sample users", n), err
	}
	if n, err := db.SampleUsers(ctx); n > 0 || err != nil {
		return "", err
	}
	users := make([]store.SampleUser, len(sampleUsers))
	for i, u := range sampleUsers {
		hash, err := password.Hash(ctx, rand.Text()) // the password is not kept (REQ-014-AC4)
		if err != nil {
			return "", err
		}
		u.Hash = hash
		users[i] = u
	}
	n, err := db.AddSampleUsers(ctx, users)
	return fmt.Sprintf("added %d sample users", n), err
}
