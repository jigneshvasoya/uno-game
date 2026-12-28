// Package store is the only package that uses the database (DES-001).
// It talks to PostgreSQL through pgx.
package store

import (
	"context"
	"errors"
	"fmt"

	"embed"
	"io/fs"
	"path"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
)

// Store holds the database connection pool.
type Store struct {
	pool *pgxpool.Pool
}

// connectTimeout is how long Open keeps retrying while the database starts.
const connectTimeout = 30 * time.Second

// Open connects to the database at url (a PostgreSQL connection string such
// as postgres://user:pass@host:5432/uno), retrying for up to 30 seconds while
// the database starts, then brings the schema up to date.
func Open(ctx context.Context, url string) (*Store, error) {
	if url == "" {
		return nil, errors.New("store: empty database URL")
	}
	pool, err := pgxpool.New(ctx, url)
	if err != nil {
		return nil, fmt.Errorf("store: %w", err)
	}
	s := &Store{pool: pool}
	if err := s.waitForDatabase(ctx, connectTimeout); err != nil {
		pool.Close()
		return nil, fmt.Errorf("store: connect: %w", err)
	}
	if err := s.migrate(ctx); err != nil {
		pool.Close()
		return nil, fmt.Errorf("store: migrate: %w", err)
	}
	return s, nil
}

// Ping checks that the database can be reached.
func (s *Store) Ping(ctx context.Context) error {
	return s.pool.Ping(ctx)
}

// waitForDatabase pings until the database answers or the timeout passes.
func (s *Store) waitForDatabase(ctx context.Context, timeout time.Duration) error {
	ctx, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()
	for {
		err := s.Ping(ctx)
		if err == nil {
			return nil
		}
		select {
		case <-ctx.Done():
			return err
		case <-time.After(time.Second):
		}
	}
}

// Close releases the connections.
func (s *Store) Close() {
	s.pool.Close()
}

// migrationFiles holds the schema changes, named NNN_description.sql and
// applied in order, each once. Never edit or renumber one that has shipped;
// add a new file instead.
//
//go:embed migrations/*.sql
var migrationFiles embed.FS

// loadMigrations returns the migrations in order and checks that they are
// numbered 1, 2, 3 and so on with no gaps.
func loadMigrations() ([]string, error) {
	names, err := fs.Glob(migrationFiles, "migrations/*.sql")
	if err != nil {
		return nil, err
	}
	sort.Strings(names)
	out := make([]string, 0, len(names))
	for i, name := range names {
		base := path.Base(name)
		num, _, ok := strings.Cut(base, "_")
		if n, err := strconv.Atoi(num); !ok || err != nil || n != i+1 {
			return nil, fmt.Errorf("migration %s: want number %03d", base, i+1)
		}
		b, err := migrationFiles.ReadFile(name)
		if err != nil {
			return nil, err
		}
		out = append(out, string(b))
	}
	return out, nil
}

// version returns how many migrations the database has, which must not be more
// than newest.
func version(ctx context.Context, conn *pgxpool.Conn, newest int) (done int, err error) {
	err = conn.QueryRow(ctx, `SELECT COALESCE(MAX(version), 0) FROM schema_migrations`).Scan(&done)
	if err == nil && done > newest {
		err = fmt.Errorf("database is at schema version %d, newer than this program (%d)", done, newest)
	}
	return done, err
}

// migrate applies the migrations not yet recorded in schema_migrations.
// An advisory lock keeps two starting servers from migrating at once. A
// database that is up to date needs no right to change it, which the app's own
// account does not have (ADR-014).
func (s *Store) migrate(ctx context.Context) error {
	migrations, err := loadMigrations()
	if err != nil {
		return err
	}
	conn, err := s.pool.Acquire(ctx)
	if err != nil {
		return err
	}
	defer conn.Release()

	var exists, may bool
	if err := conn.QueryRow(ctx, `SELECT to_regclass('schema_migrations') IS NOT NULL,
		has_schema_privilege('public', 'CREATE')`).Scan(&exists, &may); err != nil {
		return err
	}
	if exists {
		done, err := version(ctx, conn, len(migrations))
		if err != nil || done == len(migrations) {
			return err
		}
	}
	if !may {
		return errors.New("the database is older than this program, and this account may not change it: run uno-server migrate with the owner's account")
	}

	const lockID = 7_420_011 // arbitrary, fixed for this application
	if _, err := conn.Exec(ctx, `SELECT pg_advisory_lock($1)`, lockID); err != nil {
		return err
	}
	defer conn.Exec(context.WithoutCancel(ctx), `SELECT pg_advisory_unlock($1)`, lockID) //nolint:errcheck

	if _, err := conn.Exec(ctx, `CREATE TABLE IF NOT EXISTS schema_migrations (
		version    INTEGER PRIMARY KEY,
		applied_at TIMESTAMPTZ NOT NULL DEFAULT now()
	)`); err != nil {
		return err
	}
	// Another server may have applied them while this one waited.
	done, err := version(ctx, conn, len(migrations))
	if err != nil {
		return err
	}
	for i := done; i < len(migrations); i++ {
		tx, err := conn.Begin(ctx)
		if err != nil {
			return err
		}
		if _, err := tx.Exec(ctx, migrations[i]); err != nil {
			_ = tx.Rollback(ctx)
			return fmt.Errorf("migration %d: %w", i+1, err)
		}
		if _, err := tx.Exec(ctx, `INSERT INTO schema_migrations (version) VALUES ($1)`, i+1); err != nil {
			_ = tx.Rollback(ctx)
			return err
		}
		if err := tx.Commit(ctx); err != nil {
			return err
		}
	}
	return nil
}
