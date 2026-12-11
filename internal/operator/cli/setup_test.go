package cli

import (
	"path/filepath"
	"testing"
	"wingmans/chopstick/internal/platform/appdata"
	"wingmans/chopstick/internal/platform/sqlite"
)

func TestSetupInitializesOnlyTheSelectedEDGARDatabase(t *testing.T) {
	for _, target := range []struct {
		name, table string
	}{
		{"polling", "processed_accessions"},
		{"analysis", "filing_views"},
		{"ownership", "filings"},
	} {
		t.Run(target.name, func(t *testing.T) {
			root := t.TempDir()
			t.Setenv(appdata.EnvName, root)

			var model cli

			parser, err := newParser(&model, testDefaults())
			if err != nil {
				t.Fatal(err)
			}

			path := filepath.Join(root, "custom "+target.name+".db")

			parsed, err := parser.Parse([]string{
				"setup", "--" + target.name, "--" + target.name + "-db", path,
				"--nats-url", "nats://127.0.0.1:0",
			})
			if err != nil {
				t.Fatal(err)
			}

			if err := runCommand(parsed, t.Context(), &commandRuntime{}); err != nil {
				t.Fatal(err)
			}

			db, err := sqlite.OpenReadOnly(t.Context(), path, 1)
			if err != nil {
				t.Fatal(err)
			}

			t.Cleanup(func() { _ = db.Close() })

			var table string
			if err := db.QueryRowContext(t.Context(), `SELECT name FROM sqlite_schema WHERE type = 'table' AND name = ?`,
				target.table).Scan(&table); err != nil {
				t.Fatalf("missing expected table %s: %v", target.table, err)
			}

			databases, err := filepath.Glob(filepath.Join(root, "*.db"))
			if err != nil || len(databases) != 1 {
				t.Fatalf("created databases = %v, error = %v", databases, err)
			}
		})
	}
}
