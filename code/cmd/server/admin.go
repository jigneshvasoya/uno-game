package main

import (
	"bufio"
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"strings"

	"golang.org/x/term"

	"github.com/jigneshvasoya/uno-game/code/internal/password"
	"github.com/jigneshvasoya/uno-game/code/internal/store"
)

const adminUsage = `usage:
  uno-server admin set NAME      make a signed-up player an admin, or change an admin's password
  uno-server admin remove NAME   make an admin an ordinary player
  uno-server admin list          list the admins`

// adminStore is what the admin command needs from internal/store.
type adminStore interface {
	PlayerByName(ctx context.Context, name string) (store.Player, error)
	SetAdmin(ctx context.Context, name, hash string) error
	RemoveAdmin(ctx context.Context, name string) error
	Admins(ctx context.Context) ([]string, error)
}

// runAdmin is the only way to make an admin (REQ-012-AC1; DES-006, Making an
// admin). It works on the database, so it needs DATABASE_URL.
func runAdmin(ctx context.Context, args []string) error {
	if !validAdminArgs(args) {
		return errors.New(adminUsage)
	}
	url := os.Getenv("DATABASE_URL")
	if url == "" {
		return errors.New("DATABASE_URL is not set: give a PostgreSQL connection string")
	}
	db, err := store.Open(ctx, url)
	if err != nil {
		return err
	}
	defer db.Close()
	return admin(ctx, db, args, passwordPrompt(os.Stdin, os.Stderr), os.Stdout)
}

func validAdminArgs(args []string) bool {
	switch {
	case len(args) == 1:
		return args[0] == "list"
	case len(args) == 2:
		return args[0] == "set" || args[0] == "remove"
	}
	return false
}

func admin(ctx context.Context, db adminStore, args []string, prompt func(string) (string, error), out io.Writer) error {
	if args[0] == "list" {
		names, err := db.Admins(ctx)
		if err != nil {
			return err
		}
		if len(names) == 0 {
			names = []string{"There are no admins yet."}
		}
		_, err = fmt.Fprintln(out, strings.Join(names, "\n"))
		return err
	}

	p, err := db.PlayerByName(ctx, args[1])
	if errors.Is(err, store.ErrNotFound) {
		return fmt.Errorf("nobody called %q has signed up; sign up on the site first", args[1])
	}
	if err != nil {
		return err
	}
	if args[0] == "remove" {
		err := db.RemoveAdmin(ctx, p.Name)
		if errors.Is(err, store.ErrChanged) {
			return fmt.Errorf("%s is not an admin", p.Name)
		}
		if err != nil {
			return err
		}
		_, err = fmt.Fprintf(out, "%s is an ordinary player again and must sign in again.\n", p.Name)
		return err
	}

	pw, err := prompt(fmt.Sprintf("New password for %s (at least %d characters): ", p.Name, password.MinAdmin))
	if err != nil {
		return err
	}
	if problem := password.Problem(pw, p.Name, true); problem != "" {
		return errors.New(problem)
	}
	again, err := prompt("The same password again: ")
	if err != nil {
		return err
	}
	if again != pw {
		return errors.New("the passwords are not the same; nothing was changed")
	}
	hash, err := password.Hash(ctx, pw)
	if err != nil {
		return err
	}
	if err := db.SetAdmin(ctx, p.Name, hash); err != nil {
		return err
	}
	_, err = fmt.Fprintf(out, "%s is an admin and must sign in again with the new password.\n", p.Name)
	return err
}

// passwordPrompt reads a line without showing it on a terminal. Input that
// is not a terminal, as in a test, is read as it is.
func passwordPrompt(in *os.File, msgs io.Writer) func(string) (string, error) {
	lines := bufio.NewReader(in)
	return func(msg string) (string, error) {
		if _, err := fmt.Fprint(msgs, msg); err != nil {
			return "", err
		}
		fd := int(in.Fd()) //nolint:gosec // a file descriptor fits in an int
		if term.IsTerminal(fd) {
			b, err := term.ReadPassword(fd)
			fmt.Fprintln(msgs) //nolint:errcheck // only ends the line
			return string(b), err
		}
		line, err := lines.ReadString('\n')
		if err != nil && line == "" {
			return "", errors.New("no password was given")
		}
		return strings.TrimRight(line, "\r\n"), nil
	}
}
