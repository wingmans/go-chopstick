package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"wingmans/chopstick/internal/platform/appdata"
	"wingmans/chopstick/internal/platform/sqlite"
)

func TestSetupInitializesOnlyTheSelectedEDGARDatabase(t *testing.T) {
	dir := t.TempDir()
	t.Setenv(appdata.EnvName, dir)

	if got := failedCommand(t, "setup", "--polling", "--analysis"); !strings.Contains(got, "--polling and --analysis") {
		t.Fatalf("ambiguous setup: %s", got)
	}

	if entries, err := os.ReadDir(dir); err != nil || len(entries) != 0 {
		t.Fatalf("ambiguous setup changed storage: %v, %v", entries, err)
	}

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

			path := filepath.Join(root, "custom "+target.name+".db")

			code, _, diag := captureCommand(t, "setup", "--"+target.name, "--"+target.name+"-db", path,
				"--nats-url", "nats://127.0.0.1:0")
			if code != 0 {
				t.Fatalf("setup exit %d: %s", code, diag)
			}

			db, err := sqlite.OpenReadOnly(t.Context(), path)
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
