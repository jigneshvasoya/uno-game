// Command server runs the UNO web application.
//
// Environment:
//
//	PORT             port to listen on (default 8080)
//	DATABASE_URL     PostgreSQL connection string (required)
//	TRUSTED_PROXIES  comma-separated proxy addresses or CIDRs whose
//	                 forwarding headers are trusted (default none)
//	ADMIN_NAME       the admin to set up at start (default Admin)
//	ADMIN_PASSWORD   that admin's password
//	ADMIN_PASSWORD_HASH  its hash instead, from "admin hash"; without either,
//	                 no admin is set up
//	SIGN_UPS_PER_HOUR  new players allowed from one address (default 10)
//	SAMPLE_USERS     "true" adds sample users; otherwise they are deleted
//	GIN_MODE         "release" in production
//
// With -healthcheck, the program does not serve: it requests /healthz from
// the server on localhost:PORT and exits 0 on 200, 1 otherwise. Container
// images without curl use it as their health check.
//
// "migrate" updates the database and sets up the app's own account in it, with
// APP_DB_PASSWORD, and exits. Its DATABASE_URL names the owner (ADR-014).
//
// "admin set NAME", "admin remove NAME", "admin list" and "admin hash"
// manage the admins and exit (DES-006, Making an admin).
package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"log"
	"net/http"
	"os"
	"os/signal"
	"strconv"
	"strings"
	"syscall"
	"time"

	"github.com/jigneshvasoya/uno-game/code/internal/feature"
	"github.com/jigneshvasoya/uno-game/code/internal/game"
	"github.com/jigneshvasoya/uno-game/code/internal/server"
	"github.com/jigneshvasoya/uno-game/code/internal/store"
	"github.com/jigneshvasoya/uno-game/code/internal/table"
	"github.com/jigneshvasoya/uno-game/code/web"
)

func main() {
	healthcheck := flag.Bool("healthcheck", false, "check the running server's /healthz and exit")
	flag.Parse()

	if args := flag.Args(); len(args) > 0 {
		if err := runCommand(context.Background(), args); err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
		return
	}

	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}
	if *healthcheck {
		if err := checkHealth("http://localhost:" + port + "/healthz"); err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
		return
	}
	if err := run(port); err != nil {
		log.Fatal(err)
	}
}

func runCommand(ctx context.Context, args []string) error {
	switch {
	case args[0] == "admin":
		return runAdmin(ctx, args[1:])
	case args[0] == "migrate" && len(args) == 1:
		return runMigrate(ctx, os.Getenv)
	}
	return fmt.Errorf("unknown command %q\n%s\n  uno-server migrate             update the database, as its owner", strings.Join(args, " "), adminUsage)
}

// runMigrate updates the database and sets up the account that the server
// uses, so that the server never needs the owner's password (ADR-014).
func runMigrate(ctx context.Context, getenv func(string) string) error {
	url, password := getenv("DATABASE_URL"), getenv("APP_DB_PASSWORD")
	if url == "" || password == "" {
		return errors.New("migrate needs DATABASE_URL, for the database's owner, and APP_DB_PASSWORD, for the app's account")
	}
	db, err := store.Open(ctx, url)
	if err != nil {
		return err
	}
	defer db.Close()
	if err := db.SetUpAccount(ctx, store.AppAccount, password); err != nil {
		return err
	}
	log.Printf("the database is up to date, and %s has its rights", store.AppAccount)
	return nil
}

// checkHealth returns nil only when url answers 200.
func checkHealth(url string) error {
	client := &http.Client{Timeout: 3 * time.Second}
	resp, err := client.Get(url)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("healthcheck: %s returned %d", url, resp.StatusCode)
	}
	return nil
}

func run(port string) error {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	url := os.Getenv("DATABASE_URL")
	if url == "" {
		return errors.New("DATABASE_URL is not set: give a PostgreSQL connection string")
	}
	db, err := store.Open(ctx, url) // retries for up to 30 seconds
	if err != nil {
		return err
	}
	defer db.Close()

	if err := setup(ctx, db, os.Getenv); err != nil {
		return err
	}
	go cleanUp(ctx, db)

	tb, err := table.New(ctx, db, table.RealClock{}, game.CryptoRand, game.DefaultSettings())
	if err != nil {
		return err
	}
	flags, err := feature.Load(ctx, db)
	if err != nil {
		return err
	}
	signUps := 0 // the default
	if v := os.Getenv("SIGN_UPS_PER_HOUR"); v != "" {
		if signUps, err = strconv.Atoi(v); err != nil || signUps < 1 {
			return errors.New("SIGN_UPS_PER_HOUR must be a number from 1")
		}
	}
	opts := server.Options{SignUps: signUps, DB: db, Store: db, Table: tb, Features: flags, Client: web.Dist(), TrustedProxies: splitList(os.Getenv("TRUSTED_PROXIES"))}
	if opts.Client == nil {
		log.Print("web client not embedded: serving a placeholder page")
	}

	handler, err := server.New(opts)
	if err != nil {
		return err
	}
	srv := httpServer(handler)
	srv.Addr = ":" + port
	errc := make(chan error, 1)
	go func() {
		log.Printf("listening on %s", srv.Addr)
		errc <- srv.ListenAndServe()
	}()
	select {
	case err := <-errc:
		return err
	case <-ctx.Done():
	}
	shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	// Event streams never end on their own, so give up on them after the timeout.
	if err := srv.Shutdown(shutdownCtx); err != nil && !errors.Is(err, context.DeadlineExceeded) {
		return err
	}
	return nil
}

// httpServer sets how long a connection may take to send its headers, and may
// stay open unused (DES-005, Limits against floods).
func httpServer(h http.Handler) *http.Server {
	return &http.Server{Handler: h, ReadHeaderTimeout: 5 * time.Second, IdleTimeout: 2 * time.Minute}
}

// cleanStore is what cleanUp needs from internal/store.
type cleanStore interface {
	EndPins(ctx context.Context, now time.Time) (int64, error)
	TrimSecurityLog(ctx context.Context, now time.Time) error
}

// cleanUp deletes the PINs that have ended and the old entries of the
// security log, now and once an hour, until ctx is done (DES-005, The end of
// PINs; REQ-012-AC19). A PIN is refused from its end on, so one that is
// deleted a little later does no harm.
func cleanUp(ctx context.Context, db cleanStore) {
	tick := time.NewTicker(time.Hour)
	defer tick.Stop()
	for {
		n, err := db.EndPins(ctx, time.Now())
		if err != nil && ctx.Err() == nil {
			log.Printf("end PINs: %v", err)
		}
		if err := db.TrimSecurityLog(ctx, time.Now()); err != nil && ctx.Err() == nil {
			log.Printf("trim the security log: %v", err)
		}
		if n > 0 {
			log.Printf("deleted %d PINs that nobody replaced with a password", n) //nolint:gosec // n is a count from the database, not text
		}
		select {
		case <-ctx.Done():
			return
		case <-tick.C:
		}
	}
}

func splitList(s string) []string {
	var out []string
	for _, p := range strings.Split(s, ",") {
		if p = strings.TrimSpace(p); p != "" {
			out = append(out, p)
		}
	}
	return out
}
