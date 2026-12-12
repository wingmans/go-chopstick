package store

import (
	"database/sql"
	"errors"
	"math"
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

func TestForexRequiresFinitePositiveRate(t *testing.T) {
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

	const insert = `INSERT INTO rates
		(currency, denomination, observation_date, rate)
		VALUES ('USD', 'EUR', '2026-01-01', ?)`
	for _, rate := range []any{"invalid", 0, -1, math.Inf(1)} {
		if _, err := store.db.ExecContext(ctx, insert, rate); err == nil {
			t.Fatalf("invalid rate %v accepted", rate)
		}
	}

	if _, err := store.db.ExecContext(ctx, insert, 1.25); err != nil {
		t.Fatalf("valid rate rejected: %v", err)
	}
}
