package store

import (
	"database/sql"
	"errors"
	"path/filepath"
	"testing"
	"wingmans/chopstick/internal/platform/sqlite"
)

func TestForexRequiresVersionedSchema(t *testing.T) {
	ctx := t.Context()
	path := filepath.Join(t.TempDir(), "forex.db")

	db, err := sql.Open("sqlite3", path)
	if err != nil {
		t.Fatal(err)
	}

	_, err = db.ExecContext(ctx, schema)
	if err := errors.Join(err, db.Close()); err != nil {
		t.Fatal(err)
	}

	store, err := OpenExisting(ctx, path)
	if store != nil {
		_ = store.Close()
	}

	mismatch, ok := errors.AsType[*sqlite.SchemaVersionError](err)
	if !ok || mismatch.Found != 0 || mismatch.Want != 1 {
		t.Fatalf("open unversioned forex database = %v", err)
	}
}

func TestForexRejectsNonNumericRate(t *testing.T) {
	ctx := t.Context()

	path := filepath.Join(t.TempDir(), "forex.db")
	if err := Initialize(ctx, path); err != nil {
		t.Fatal(err)
	}

	store, err := OpenExisting(ctx, path)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = store.Close() }()

	if _, err := store.db.ExecContext(ctx, `INSERT INTO rates
		(currency, denomination, observation_date, rate)
		VALUES ('USD', 'EUR', '2026-01-01', 'invalid')`); err == nil {
		t.Fatal("non-numeric rate accepted")
	}
}
