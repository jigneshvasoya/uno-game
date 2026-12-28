package store

import (
	"context"
	"os"
	"testing"
	"time"
)

// testURL returns the database for store tests. Set TEST_DATABASE_URL to a
// disposable PostgreSQL database to run them; they are skipped otherwise.
func testURL(t *testing.T) string {
	t.Helper()
	url := os.Getenv("TEST_DATABASE_URL")
	if url == "" {
		t.Skip("TEST_DATABASE_URL not set")
	}
	return url
}

func TestDatabaseNeedsAnAddress(t *testing.T) {
	if _, err := Open(context.Background(), ""); err == nil {
		t.Fatal("Open(\"\") succeeded, want error")
	}
}

func TestDatabaseUpdatesAreNumberedInOrder(t *testing.T) {
	m, err := loadMigrations()
	if err != nil {
		t.Fatal(err)
	}
	if len(m) == 0 {
		t.Fatal("no migrations embedded")
	}
}

func TestOpeningAnUnreachableDatabaseFails(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()
	if _, err := Open(ctx, "postgres://nobody:x@127.0.0.1:1/none?connect_timeout=1"); err == nil {
		t.Fatal("Open succeeded against a closed port, want error")
	}
}

func TestOpeningTheDatabaseTwiceUpdatesItOnce(t *testing.T) {
	url := testURL(t)
	ctx := context.Background()
	for i := 0; i < 2; i++ { // the second open must find nothing to do
		s, err := Open(ctx, url)
		if err != nil {
			t.Fatalf("open %d: %v", i+1, err)
		}
		var n int
		if err := s.pool.QueryRow(ctx, `SELECT COUNT(*) FROM schema_migrations`).Scan(&n); err != nil {
			t.Fatal(err)
		}
		if want, _ := loadMigrations(); n != len(want) {
			t.Errorf("open %d: %d migrations recorded, want %d", i+1, n, len(want))
		}
		for _, table := range []string{"players", "sessions", "games", "results", "current_game", "feature_flags", "admin_activity", "security_log"} {
			var ok bool
			if err := s.pool.QueryRow(ctx, `SELECT to_regclass($1) IS NOT NULL`, table).Scan(&ok); err != nil || !ok {
				t.Errorf("table %s missing (err %v)", table, err)
			}
		}
		s.Close()
	}
}

func TestPlayerNamesAreUniqueIgnoringCase(t *testing.T) {
	s := openClean(t) // other tests leave players behind
	ctx := context.Background()
	tx, err := s.pool.Begin(ctx)
	if err != nil {
		t.Fatal(err)
	}
	defer tx.Rollback(ctx) //nolint:errcheck
	if _, err := tx.Exec(ctx, `INSERT INTO players (name, password_hash) VALUES ('Maya', 'x')`); err != nil {
		t.Fatal(err)
	}
	if _, err := tx.Exec(ctx, `INSERT INTO players (name, password_hash) VALUES ('maya', 'x')`); err == nil {
		t.Error("second player named maya was accepted, want unique violation")
	}
}
