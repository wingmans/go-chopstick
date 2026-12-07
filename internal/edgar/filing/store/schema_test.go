package store

import (
	"database/sql"
	"errors"
	"path/filepath"
	"testing"

	"wingman.com/chopstick/internal/platform/sqlite"
)

func TestAnalysisSchemaRecordsCurrentVersion(t *testing.T) {
	t.Parallel()

	databasePath := filepath.Join(t.TempDir(), "analysis.db")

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

	if version != analysisSchemaVersion {
		t.Fatalf("schema version = %d, want %d", version,
			analysisSchemaVersion)
	}
}

func TestAnalysisSchemaRejectsUnversionedDatabase(t *testing.T) {
	t.Parallel()

	databasePath := filepath.Join(t.TempDir(), "analysis.db")

	database, err := sql.Open("sqlite3", databasePath)
	if err != nil {
		t.Fatal(err)
	}

	if _, err := database.ExecContext(t.Context(), `CREATE TABLE
		filing_views (cik TEXT NOT NULL)`); err != nil {
		t.Fatal(err)
	}

	if err := database.Close(); err != nil {
		t.Fatal(err)
	}

	_, err = Initialize(t.Context(), databasePath)
	if err == nil {
		t.Fatal("Initialize() succeeded for an unversioned analysis database")
	}

	if mismatch, ok := errors.AsType[*sqlite.SchemaVersionError](err); !ok || mismatch.Found != 0 {
		t.Fatalf("error %q does not report the version mismatch", err)
	}
}
