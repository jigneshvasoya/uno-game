package main

import (
	"context"
	"strings"
	"testing"
)

// ADR-014: without both settings, migrate stops before it touches a database.
func TestMigrateNeedsTheOwnerAndTheAppsPassword(t *testing.T) {
	for _, env := range []map[string]string{{}, {"DATABASE_URL": "postgres://db/uno?user=secret"}, {"APP_DB_PASSWORD": "secret"}} {
		err := runMigrate(context.Background(), func(k string) string { return env[k] })
		if err == nil || !strings.Contains(err.Error(), "APP_DB_PASSWORD") || strings.Contains(err.Error(), "secret") {
			t.Errorf("with %d settings: %v", len(env), err)
		}
	}
	for _, args := range [][]string{{"migrate", "now"}, {"nonsense"}, {"admin", "nonsense"}} {
		if err := runCommand(context.Background(), args); err == nil || !strings.Contains(err.Error(), "usage:") {
			t.Errorf("%v: %v, want the usage", args, err)
		}
	}
}
