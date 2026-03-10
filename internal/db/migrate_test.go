package db

import (
	"context"
	"database/sql"
	"testing"
)

func TestMigrate_CreatesTables(t *testing.T) {
	db := openTestDB(t)
	t.Cleanup(func() { _ = db.Close() })

	if err := Migrate(db); err != nil {
		t.Fatalf("migrate: %v", err)
	}

	requireTableExists(t, db, "messages")
	requireTableExists(t, db, "feed_cache_state")
}

func openTestDB(t *testing.T) *sql.DB {
	t.Helper()

	db, err := Open(t.TempDir() + "/test.db")
	if err != nil {
		t.Fatalf("open db: %v", err)
	}
	return db
}

func requireTableExists(t *testing.T, db *sql.DB, name string) {
	t.Helper()

	var found string
	err := db.QueryRowContext(context.Background(),
		"SELECT name FROM sqlite_master WHERE type='table' AND name = ?", name).
		Scan(&found)
	if err != nil {
		t.Fatalf("query table %s: %v", name, err)
	}
	if found != name {
		t.Fatalf("table %s not found", name)
	}
}
