package store

import (
	"database/sql"
	"errors"
	"path/filepath"
	"strings"
	"testing"

	"wingman.com/chopstick/internal/platform/sqlite"
)

func TestUnversionedForexRequiresTheKnownRateTable(t *testing.T) {
	for _, test := range []struct {
		name       string
		definition string
		compatible bool
	}{
		{name: "original table", definition: schema, compatible: true},
		{name: "different rate type", definition: strings.Replace(schema, "rate REAL", "rate TEXT", 1)},
	} {
		t.Run(test.name, func(t *testing.T) {
			ctx := t.Context()
			path := filepath.Join(t.TempDir(), "forex.db")

			db, err := sql.Open("sqlite3", path)
			if err != nil {
				t.Fatal(err)
			}

			_, err = db.ExecContext(ctx, test.definition)
			if closeErr := db.Close(); err != nil || closeErr != nil {
				t.Fatal(errors.Join(err, closeErr))
			}

			store, err := OpenExisting(ctx, path)
			if !test.compatible {
				if _, ok := errors.AsType[*sqlite.SchemaVersionError](err); !ok {
					t.Fatalf("incompatible legacy open = %v", err)
				}

				return
			}

			if err != nil {
				t.Fatal(err)
			}

			if err := store.Close(); err != nil {
				t.Fatal(err)
			}

			if err := Initialize(ctx, path); err != nil {
				t.Fatal(err)
			}
		})
	}
}
