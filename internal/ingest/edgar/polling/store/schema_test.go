package store

import (
	"database/sql"
	"errors"
	"os"
	"path/filepath"
	"testing"
	"wingmans/chopstick/internal/platform/sqlite"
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
		t.Fatalf("schema version = %d, want 1", version)
	}
}

func TestOutboxClearsLastErrorOnPublication(t *testing.T) {
	t.Parallel()

	ctx := t.Context()
	store, err := Initialize(ctx, filepath.Join(t.TempDir(), "polling.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = store.Close() })

	var id int64
	var lastError sql.NullString
	err = store.db.QueryRowContext(ctx, `INSERT INTO outbox_messages (event_id, subject, payload)
		VALUES ('event', 'subject', X'00') RETURNING id, last_error`).Scan(&id, &lastError)
	if err != nil || lastError.Valid {
		t.Fatalf("new outbox last_error = %v, %v, want NULL", lastError, err)
	}

	if err := store.RecordOutboxPublishFailure(ctx, id, "publish failed"); err != nil {
		t.Fatal(err)
	}
	err = store.db.QueryRowContext(ctx, `SELECT last_error FROM outbox_messages WHERE id = ?`, id).Scan(&lastError)
	if err != nil || !lastError.Valid || lastError.String != "publish failed" {
		t.Fatalf("failed outbox last_error = %v, %v, want publish failure", lastError, err)
	}

	if err := store.MarkOutboxPublished(ctx, id); err != nil {
		t.Fatal(err)
	}
	err = store.db.QueryRowContext(ctx, `SELECT last_error FROM outbox_messages WHERE id = ?`, id).Scan(&lastError)
	if err != nil || lastError.Valid {
		t.Fatalf("published outbox last_error = %v, %v, want NULL", lastError, err)
	}

	if err := store.MarkOutboxPublished(ctx, id+1); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("publish missing outbox message = %v, want os.ErrNotExist", err)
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
