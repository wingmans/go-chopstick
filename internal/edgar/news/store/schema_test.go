package store

import (
	"database/sql"
	"errors"
	"path/filepath"
	"testing"

	"wingman.com/chopstick/internal/platform/sqlite"
)

func TestNewsSchemaRecordsCurrentVersion(t *testing.T) {
	t.Parallel()

	databasePath := filepath.Join(t.TempDir(), "feed.db")

	store, created, err := Initialize(t.Context(), databasePath)
	if err != nil {
		t.Fatal(err)
	}

	if !created {
		t.Fatal("fresh news database was not reported as created")
	}

	if err := store.Close(); err != nil {
		t.Fatal(err)
	}

	database, err := sql.Open("sqlite3", databasePath)
	if err != nil {
		t.Fatal(err)
	}

	t.Cleanup(func() { _ = database.Close() })

	var version int
	if err := database.QueryRowContext(
		t.Context(),
		"PRAGMA user_version",
	).Scan(&version); err != nil {
		t.Fatal(err)
	}

	if version != newsSchemaVersion {
		t.Fatalf("schema version = %d, want %d", version,
			newsSchemaVersion)
	}
}

func TestNewsSchemaRejectsUnversionedDatabase(t *testing.T) {
	t.Parallel()

	databasePath := filepath.Join(t.TempDir(), "feed.db")

	database, err := sql.Open("sqlite3", databasePath)
	if err != nil {
		t.Fatal(err)
	}

	if _, err := database.ExecContext(t.Context(), `CREATE TABLE
		feed_items (stream_sequence INTEGER PRIMARY KEY)`); err != nil {
		t.Fatal(err)
	}

	if err := database.Close(); err != nil {
		t.Fatal(err)
	}

	_, _, err = Initialize(t.Context(), databasePath)
	if err == nil {
		t.Fatal("Initialize() succeeded for an unversioned news database")
	}

	if mismatch, ok := errors.AsType[*sqlite.SchemaVersionError](err); !ok || mismatch.Found != 0 {
		t.Fatalf("error %q does not report the version mismatch", err)
	}
}
