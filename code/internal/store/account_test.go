package store

import (
	"context"
	"errors"
	"net/url"
	"strings"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgconn"

	"github.com/jigneshvasoya/uno-game/code/internal/feature"
)

// Not AppAccount: accounts belong to the whole PostgreSQL server, where the
// stack's own app may be running.
const testAccount = "uno_app_test"

// openLimited opens the test database with a limited account, which it sets
// up with owner.
func openLimited(t *testing.T, owner *Store) *Store {
	t.Helper()
	ctx := context.Background()
	mustDo(t, owner.SetUpAccount(ctx, testAccount, "first"))
	const password = `it's a "new" one`
	mustDo(t, owner.SetUpAccount(ctx, testAccount, password)) // again, as at each start
	t.Cleanup(func() {
		if _, err := owner.pool.Exec(ctx, `DROP OWNED BY `+testAccount+`; DROP ROLE `+testAccount); err != nil {
			t.Error(err)
		}
	})
	u, err := url.Parse(testURL(t))
	mustDo(t, err)
	u.User = url.UserPassword(testAccount, password)
	s, err := Open(ctx, u.String())
	mustDo(t, err)
	t.Cleanup(s.Close)
	return s
}

// SEC-014, ADR-014: the limited account is enough for everything the server
// does.
func TestLimitedAccountCanRunTheGame(t *testing.T) {
	s := openLimited(t, openClean(t))
	ctx := context.Background()
	mustDo(t, s.CreateAdmin(ctx, "Admin", "hash"))
	mustDo(t, s.SetAdmin(ctx, "Admin", "new"))
	maya, ben := signUp(t, s, "Maya"), signUp(t, s, "Ben")
	if names, err := s.Names(ctx); err != nil || len(names) != 3 {
		t.Errorf("names %q, %v", names, err)
	}
	mustDo(t, s.Accept(ctx, maya.ID, "Admin"))
	mustDo(t, s.Decline(ctx, ben.ID, "Admin"))
	mustDo(t, s.Block(ctx, maya.ID, "Admin"))
	mustDo(t, s.Unblock(ctx, maya.ID, "Admin"))
	mustDo(t, s.ResetPassword(ctx, maya.ID, "temporary", "Admin"))
	mustDo(t, s.CreateSession(ctx, "tok", byName(t, s, "Maya"), time.Now().Add(time.Hour)))
	mustDo(t, s.SetPassword(ctx, maya.ID, "temporary", "chosen", NewToken{Old: "tok", New: "tok2", Expires: time.Now().Add(time.Hour)}))
	mustDo(t, s.OpenAdmin(ctx, "tok2", time.Now(), time.Now()))
	mustDo(t, s.DeleteSession(ctx, "tok2", time.Now()))
	_, err := s.EndPins(ctx, time.Now())
	mustDo(t, err)
	_, err = s.AddSampleUsers(ctx, []SampleUser{{"Sample Asha", "a", StateAccepted}})
	mustDo(t, err)
	_, err = s.DeleteSampleUsers(ctx)
	mustDo(t, err)
	mustDo(t, s.SetPlayerTheme(ctx, maya.ID, "classic"))
	mustDo(t, s.SetFeatureFlag(ctx, feature.SignUps, "New sign-ups", feature.Change{By: "Admin", At: time.Now()}))
	mustDo(t, s.SetFeatureFlag(ctx, feature.SignUps, "New sign-ups", feature.Change{On: true, By: "Admin", At: time.Now()}))
	mustDo(t, s.SaveCurrent(ctx, 1, []byte(`{}`)))
	mustDo(t, s.SaveCurrent(ctx, 2, []byte(`{}`)))
	id, err := s.FinishGame(ctx, FinishedGame{StartedAt: time.Now(), EndedAt: time.Now(), Results: []Result{{PlayerID: maya.ID, Won: true}}})
	mustDo(t, err)
	_, err = s.Game(ctx, id)
	mustDo(t, err)
	_, err = s.Ranking(ctx)
	mustDo(t, err)
	mustDo(t, s.LogSecurity(ctx, SecurityEvent{Event: EventSignIn, PlayerID: maya.ID, Name: "Maya", Address: "203.0.113.9"}))
	mustDo(t, s.TrimSecurityLog(ctx, time.Now()))
	if list, _, err := s.SecurityLog(ctx, 0, 5); err != nil || len(list) != 1 {
		t.Errorf("security log %v, %v", list, err)
	}
	if got := did(t, s); len(got) != 9 {
		t.Errorf("activity %q", got)
	}
}

// SEC-014, ADR-014: someone who breaks into the app cannot hide it in the logs,
// remove finished games, or change tables and accounts.
func TestLimitedAccountCannotRewriteTheRecords(t *testing.T) {
	owner := openClean(t)
	s := openLimited(t, owner)
	ctx := context.Background()
	mustDo(t, s.CreateAdmin(ctx, "Admin", "hash"))
	for name, query := range map[string]string{
		"change the activity":         `UPDATE admin_activity SET actor = 'x'`,
		"delete the activity":         `DELETE FROM admin_activity`,
		"date an activity itself":     `INSERT INTO admin_activity (at, actor, action) VALUES (now(), 'x', 'x')`,
		"change the security log":     `UPDATE security_log SET name = 'x'`,
		"date a security entry":       `INSERT INTO security_log (at, event, name) VALUES (now(), 'x', 'x')`,
		"empty the security log":      `TRUNCATE security_log`,
		"change a finished game":      `UPDATE games SET played_ms = 0`,
		"delete a finished game":      `DELETE FROM games`,
		"change a result":             `UPDATE results SET won = true`,
		"delete a result":             `DELETE FROM results`,
		"change the version":          `DELETE FROM schema_migrations`,
		"create a table":              `CREATE TABLE x (id INT)`,
		"create a temporary table":    `CREATE TEMP TABLE x (id INT)`,
		"drop a table":                `DROP TABLE sessions`,
		"switch the log's rules off":  `ALTER TABLE security_log DISABLE ROW LEVEL SECURITY`,
		"create an account":           `CREATE ROLE x`,
		"make itself a superuser":     `ALTER ROLE ` + testAccount + ` SUPERUSER`,
		"read the account passwords":  `SELECT * FROM pg_authid`,
		"run a program":               `COPY (SELECT 1) TO PROGRAM 'true'`,
		"read a file of the database": `SELECT pg_read_file('PG_VERSION')`,
	} {
		_, err := s.pool.Exec(ctx, query)
		var pg *pgconn.PgError
		if !errors.As(err, &pg) || pg.Code != "42501" { // insufficient_privilege
			t.Errorf("%s: %v, want it refused", name, err)
		}
	}
	// Old entries of the security log go, and newer ones stay whatever the app asks.
	_, err := owner.pool.Exec(ctx, `INSERT INTO security_log (event, name, at) VALUES
		('old', 'x', now() - interval '91 days'), ('new', 'x', now() - interval '89 days')`)
	mustDo(t, err)
	mustDo(t, s.TrimSecurityLog(ctx, time.Now().AddDate(1, 0, 0)))
	if list, _, err := s.SecurityLog(ctx, 0, 5); err != nil || len(list) != 1 || list[0].Event != "new" {
		t.Errorf("left %v, %v, want the newer entry", list, err)
	}
}

// Every table needs a decision on what the app may do with it.
func TestEveryTableHasRightsForTheApp(t *testing.T) {
	s := openClean(t)
	rows, err := s.pool.Query(context.Background(), `SELECT tablename FROM pg_tables WHERE schemaname = 'public'`)
	mustDo(t, err)
	defer rows.Close()
	n := 0
	for rows.Next() {
		var table string
		mustDo(t, rows.Scan(&table))
		if n++; appRights[table] == "" {
			t.Errorf("appRights does not name the table %s", table)
		}
	}
	if n != len(appRights) {
		t.Errorf("%d tables, and rights for %d", n, len(appRights))
	}
}

func TestLimitedAccountNeedsAPasswordAndIsNotTheOwner(t *testing.T) {
	s := openClean(t)
	ctx := context.Background()
	if err := s.SetUpAccount(ctx, testAccount, ""); err == nil {
		t.Error("an account without a password was made")
	}
	var owner string
	mustDo(t, s.pool.QueryRow(ctx, `SELECT current_user`).Scan(&owner))
	if err := s.SetUpAccount(ctx, owner, "x"); err == nil || !strings.Contains(err.Error(), "own the database") {
		t.Errorf("the owner as the app's account: %v", err)
	}
}

// A limited account that finds an old database says what to do.
func TestLimitedAccountCannotUpdateTheDatabase(t *testing.T) {
	owner := openClean(t)
	s := openLimited(t, owner)
	ctx := context.Background()
	want, err := loadMigrations()
	mustDo(t, err)
	_, err = owner.pool.Exec(ctx, `DELETE FROM schema_migrations WHERE version = $1`, len(want))
	mustDo(t, err)
	defer func() {
		_, err := owner.pool.Exec(ctx, `INSERT INTO schema_migrations (version) VALUES ($1)`, len(want))
		mustDo(t, err)
	}()
	if err := s.migrate(ctx); err == nil || !strings.Contains(err.Error(), "uno-server migrate") {
		t.Errorf("migrate: %v, want advice", err)
	}
}
