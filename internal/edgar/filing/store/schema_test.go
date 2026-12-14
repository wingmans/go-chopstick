package store

import (
	"database/sql"
	"path/filepath"
	"strings"
	"testing"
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

	if version != 1 {
		t.Fatalf("schema version = %d, want 1", version)
	}
}

func TestAnalysisSetupRejectsIncompatibleSchema(t *testing.T) {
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
	if err == nil || !strings.Contains(err.Error(), "no such") {
		t.Fatalf("initialize incompatible analysis database = %v, want missing table or column", err)
	}
}
