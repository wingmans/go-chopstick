package polling

import (
	"database/sql"
	"errors"
	"path/filepath"
	"testing"

	"wingman.com/chopstick/internal/platform/sqlite"
)

func TestPollingSchemaRecordsCurrentVersion(t *testing.T) {
	t.Parallel()

	databasePath := filepath.Join(t.TempDir(), "polling.db")

	store, err := Initialize(t.Context(), databasePath)
	if err != nil {
		t.Fatal(err)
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

	if version != 1 {
		t.Fatalf("schema version = %d, want %d", version,
			1)
	}
}

func TestPollingSchemaRejectsUnversionedDatabase(t *testing.T) {
	t.Parallel()

	databasePath := filepath.Join(t.TempDir(), "polling.db")

	database, err := sql.Open("sqlite3", databasePath)
	if err != nil {
		t.Fatal(err)
	}

	if _, err := database.ExecContext(t.Context(), `CREATE TABLE
		processed_accessions (accession_number TEXT PRIMARY KEY)`); err != nil {
		t.Fatal(err)
	}

	if err := database.Close(); err != nil {
		t.Fatal(err)
	}

	_, err = Initialize(t.Context(), databasePath)
	if err == nil {
		t.Fatal("Initialize() succeeded for old schema")
	}

	if mismatch, ok := errors.AsType[*sqlite.SchemaVersionError](err); !ok || mismatch.Found != 0 {
		t.Fatalf("error %q does not report the version mismatch", err)
	}
}
