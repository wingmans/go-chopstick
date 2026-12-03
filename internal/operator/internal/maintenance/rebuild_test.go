package maintenance

import (
	"os"
	"path/filepath"
	"testing"

	"wingman.com/chopstick/internal/platform/appdata"
)

func TestResetDerivedStatePreservesRetainedInputs(t *testing.T) {
	root := t.TempDir()
	t.Setenv(appdata.EnvName, root)

	removed := []string{
		"parsed/filing.json",
		"validation/report.json",
		"tmp/artifact.txt",
		"cache/indexes/master.tsv",
		"cache/indexes/import-state.json",
		"polling.db",
		"analysis.db-wal",
		"feed.db-shm",
	}
	preserved := []string{
		"cache/filings/submission.txt",
		"cache/indexes/quarterly/2026-QTR1.tsv",
		"cache/index-zips/2026-QTR1.zip",
		"sets/test.json",
		"ownership.db",
		"market.db",
	}

	for _, name := range append(removed, preserved...) {
		path := filepath.Join(root, name)
		if err := os.MkdirAll(filepath.Dir(path), 0o750); err != nil {
			t.Fatal(err)
		}

		if err := os.WriteFile(path, []byte("test"), 0o600); err != nil {
			t.Fatal(err)
		}
	}

	if err := resetDerivedState(); err != nil {
		t.Fatal(err)
	}

	for _, name := range removed {
		if _, err := os.Stat(filepath.Join(root, name)); !os.IsNotExist(err) {
			t.Errorf("expected %s to be removed, got %v", name, err)
		}
	}

	for _, name := range preserved {
		if _, err := os.Stat(filepath.Join(root, name)); err != nil {
			t.Errorf("expected %s to be preserved: %v", name, err)
		}
	}
}
