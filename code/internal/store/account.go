package store

import (
	"context"
	"errors"
	"fmt"
	"maps"
	"slices"

	"github.com/jackc/pgx/v5"
)

// AppAccount is the database account the server uses in the Compose stack. It
// can play the game, and no more (ADR-014).
const AppAccount = "uno_app"

// appRights is what the app's account may do with each table. New rows of the
// logs get their number and time from the database, so the app cannot choose
// them. Deleting from security_log is limited by migration 008.
var appRights = map[string]string{
	"players":           "SELECT, INSERT, UPDATE, DELETE",
	"sessions":          "SELECT, INSERT, UPDATE, DELETE",
	"current_game":      "SELECT, INSERT, UPDATE, DELETE",
	"feature_flags":     "SELECT, INSERT, UPDATE, DELETE",
	"games":             "SELECT, INSERT",
	"results":           "SELECT, INSERT",
	"admin_activity":    "SELECT, INSERT (actor, action, target)",
	"security_log":      "SELECT, DELETE, INSERT (event, player_id, name, address)",
	"schema_migrations": "SELECT",
}

// SetUpAccount creates the account called name, or gives an existing one this
// password, and gives it the rights the server needs and no others. The Store
// must be open with the database's owner.
func (s *Store) SetUpAccount(ctx context.Context, name, password string) error {
	if password == "" {
		return errors.New("store: the app's database account needs a password")
	}
	return s.inTx(ctx, func(tx pgx.Tx) error {
		var owner, database string
		var exists bool
		if err := tx.QueryRow(ctx, `SELECT current_user, current_database(), EXISTS (SELECT FROM pg_roles WHERE rolname = $1)`,
			name).Scan(&owner, &database, &exists); err != nil {
			return err
		}
		if owner == name {
			return fmt.Errorf("store: %s is the app's account, so it cannot also own the database", name)
		}
		// A command that fails is written to the database's log, and one
		// below holds the password.
		if _, err := tx.Exec(ctx, `SET LOCAL log_min_error_statement = 'panic'`); err != nil {
			return err
		}
		role := pgx.Identifier{name}.Sanitize()
		create := "ALTER ROLE "
		if !exists {
			create = "CREATE ROLE "
		}
		var setPassword string
		if err := tx.QueryRow(ctx, `SELECT format('ALTER ROLE %I PASSWORD %L', $1::text, $2::text)`, name, password).Scan(&setPassword); err != nil {
			return err
		}
		db := pgx.Identifier{database}.Sanitize()
		commands := []string{
			create + role + ` LOGIN NOSUPERUSER NOCREATEDB NOCREATEROLE NOREPLICATION NOBYPASSRLS`,
			setPassword,
			// Everyone may connect and make temporary tables unless told otherwise.
			`REVOKE ALL ON DATABASE ` + db + ` FROM PUBLIC, ` + role,
			`REVOKE ALL ON SCHEMA public FROM PUBLIC, ` + role,
			`REVOKE ALL ON ALL TABLES IN SCHEMA public FROM ` + role,
			`REVOKE ALL ON ALL SEQUENCES IN SCHEMA public FROM ` + role,
			`GRANT CONNECT ON DATABASE ` + db + ` TO ` + role,
			`GRANT USAGE ON SCHEMA public TO ` + role,
			`GRANT USAGE ON ALL SEQUENCES IN SCHEMA public TO ` + role, // for the numbers of new rows
		}
		for _, table := range slices.Sorted(maps.Keys(appRights)) {
			commands = append(commands, `GRANT `+appRights[table]+` ON `+table+` TO `+role)
		}
		for i, c := range commands {
			if _, err := tx.Exec(ctx, c); err != nil {
				return fmt.Errorf("store: set up the account %s, step %d: %w", name, i+1, err)
			}
		}
		return nil
	})
}
