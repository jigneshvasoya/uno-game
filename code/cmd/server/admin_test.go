package main

import (
	"bytes"
	"context"
	"errors"
	"os"
	"strings"
	"testing"

	"github.com/jigneshvasoya/uno-game/code/internal/password"
	"github.com/jigneshvasoya/uno-game/code/internal/store"
)

// answers returns a prompt that gives each answer in turn.
func answers(list ...string) func(string) (string, error) {
	return func(string) (string, error) {
		if len(list) == 0 {
			return "", errors.New("asked too often")
		}
		a := list[0]
		list = list[1:]
		return a, nil
	}
}

// fakeAdmins has one player, Maya.
type fakeAdmins struct {
	player store.Player
	hash   string
}

func (f *fakeAdmins) PlayerByName(_ context.Context, name string) (store.Player, error) {
	if !strings.EqualFold(name, f.player.Name) {
		return store.Player{}, store.ErrNotFound
	}
	return f.player, nil
}

func (f *fakeAdmins) SetAdmin(_ context.Context, _, hash string) error {
	f.player.Admin, f.hash = true, hash
	return nil
}

func (f *fakeAdmins) RemoveAdmin(context.Context, string) error {
	if !f.player.Admin {
		return store.ErrChanged
	}
	f.player.Admin = false
	return nil
}

func (f *fakeAdmins) Admins(context.Context) ([]string, error) {
	if f.player.Admin {
		return []string{f.player.Name}, nil
	}
	return nil, nil
}

// REQ-012-AC1, AC3
func TestAdminCommandMakesListsAndRemovesAdmins(t *testing.T) {
	ctx := context.Background()
	db := &fakeAdmins{player: store.Player{ID: 1, Name: "Maya"}}
	run := func(want string, args []string, typed ...string) {
		t.Helper()
		var out bytes.Buffer
		err := admin(ctx, db, args, answers(typed...), &out)
		got := out.String()
		if err != nil {
			got = err.Error()
		}
		if !strings.Contains(got, want) {
			t.Errorf("admin %v printed %q, want %q", args, got, want)
		}
	}
	const pw = "harbor mint 42"
	run("no admins yet", []string{"list"})
	run("has signed up", []string{"set", "Ben"}, pw, pw)
	run("at least 12", []string{"set", "maya"}, "11 letters!")
	run("not the same", []string{"set", "maya"}, pw, "harbor mint 43")
	run("not an admin", []string{"remove", "maya"})
	if db.player.Admin {
		t.Fatal("a refused command made Maya an admin")
	}
	run("Maya is an admin", []string{"set", "maya"}, pw, pw)
	if ok, err := password.Check(ctx, db.hash, pw); !ok || err != nil {
		t.Errorf("the saved password does not match: %v", err)
	}
	run("Maya\n", []string{"list"})
	run("ordinary player", []string{"remove", "maya"})
	run("no admins yet", []string{"list"})
}

func TestAdminCommandRefusesWrongArguments(t *testing.T) {
	for args, want := range map[string]bool{
		"list": true, "set Maya": true, "remove Maya": true,
		"": false, "set": false, "set Maya secret": false, "make Maya": false, "list Maya": false,
	} {
		if got := validAdminArgs(strings.Fields(args)); got != want {
			t.Errorf("admin %s: valid %v, want %v", args, got, want)
		}
	}
	t.Setenv("DATABASE_URL", "")
	if err := runAdmin(context.Background(), []string{"list"}); err == nil || !strings.Contains(err.Error(), "DATABASE_URL") {
		t.Errorf("without a database: %v", err)
	}
}

func TestPasswordPromptReadsOneLineAtATime(t *testing.T) {
	r, w, err := os.Pipe()
	if err != nil {
		t.Fatal(err)
	}
	defer r.Close()
	if _, err := w.WriteString("one two \r\nthree"); err != nil {
		t.Fatal(err)
	}
	w.Close()
	var msgs bytes.Buffer
	prompt := passwordPrompt(r, &msgs)
	for _, want := range []string{"one two ", "three"} {
		if got, err := prompt("Password: "); got != want || err != nil {
			t.Errorf("read %q, %v, want %q", got, err, want)
		}
	}
	if _, err := prompt("Password: "); err == nil {
		t.Error("read a password after the end")
	}
	if msgs.String() != strings.Repeat("Password: ", 3) {
		t.Errorf("printed %q", msgs.String())
	}
}
