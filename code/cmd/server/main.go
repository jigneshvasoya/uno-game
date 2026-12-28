// Command server runs the UNO web application.
//
// Environment:
//
//	PORT             port to listen on (default 8080)
//	DATABASE_URL     PostgreSQL connection string (required)
//	TRUSTED_PROXIES  comma-separated proxy addresses or CIDRs whose
//	                 forwarding headers are trusted (default none)
//	ADMIN_NAME       the admin to set up at start (default Admin)
//	ADMIN_PASSWORD   that admin's password; without it, none is set up
//	SAMPLE_USERS     "true" adds sample users; otherwise they are deleted
//	GIN_MODE         "release" in production
//
// With -healthcheck, the program does not serve: it requests /healthz from
// the server on localhost:PORT and exits 0 on 200, 1 otherwise. Container
// images without curl use it as their health check.
//
// "admin set NAME", "admin remove NAME" and "admin list" manage the admins
// in the database and exit (DES-006, Making an admin).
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
		if args[0] != "admin" {
			log.Fatalf("unknown command %q\n%s", args[0], adminUsage)
		}
		if err := runAdmin(context.Background(), args[1:]); err != nil {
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
	go endPins(ctx, db)

	tb, err := table.New(ctx, db, table.RealClock{}, game.CryptoRand, game.DefaultSettings())
	if err != nil {
		return err
	}
	flags, err := feature.Load(ctx, db)
	if err != nil {
		return err
	}
	opts := server.Options{DB: db, Store: db, Table: tb, Features: flags, Client: web.Dist(), TrustedProxies: splitList(os.Getenv("TRUSTED_PROXIES"))}
	if opts.Client == nil {
		log.Print("web client not embedded: serving a placeholder page")
	}

	handler, err := server.New(opts)
	if err != nil {
		return err
	}
	srv := &http.Server{
		Addr:              ":" + port,
		Handler:           handler,
		ReadHeaderTimeout: 5 * time.Second,
	}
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

// pinStore is what endPins needs from internal/store.
type pinStore interface {
	EndPins(ctx context.Context, now time.Time) (int64, error)
}

// endPins deletes the PINs that have ended, now and once an hour, until ctx is
// done (DES-005, The end of PINs). A PIN is refused from its end on, so one
// that is deleted a little later does no harm.
func endPins(ctx context.Context, db pinStore) {
	tick := time.NewTicker(time.Hour)
	defer tick.Stop()
	for {
		n, err := db.EndPins(ctx, time.Now())
		if err != nil && ctx.Err() == nil {
			log.Printf("end PINs: %v", err)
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
