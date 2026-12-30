package importer

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"wingmans/chopstick/internal/edgar/ownership"
	"wingmans/chopstick/internal/edgar/ownership/store"
)

func TestReplayRetainedFilings(t *testing.T) {
	t.Parallel()

	ctx := t.Context()
	cache := t.TempDir()

	db, err := store.Initialize(ctx, filepath.Join(t.TempDir(), "ownership.db"))
	if err != nil {
		t.Fatal(err)
	}

	t.Cleanup(func() { _ = db.Close() })

	const (
		current = "0000000003-26-000001"
		legacy  = "0000000002-23-000002"
		broken  = "0000000001-26-000003"
		other   = "0000000004-26-000004"
		damaged = "0000000005-26-000005"
	)

	writeCachedSubmission(t, cache, current+".txt", current)
	writeCachedLegacySchedule(t, cache, legacy+".txt", legacy)

	raw, err := os.ReadFile(filepath.Join(cache, current+".txt"))
	if err != nil {
		t.Fatal(err)
	}

	unrelated := strings.ReplaceAll(string(raw), current, other)
	unrelated = strings.Replace(unrelated, "SUBMISSION TYPE: 4", "SUBMISSION TYPE: 10-K", 1)
	partial, _, _ := strings.Cut(string(raw), "<DOCUMENT>")

	for name, contents := range map[string]string{
		other + ".txt":   unrelated,
		"notes.txt":      "unrelated",
		"index.json":     "{}",
		broken + ".txt":  "truncated",
		damaged + ".txt": strings.ReplaceAll(partial, current, damaged),
	} {
		if err := os.WriteFile(filepath.Join(cache, name), []byte(contents), 0o600); err != nil {
			t.Fatal(err)
		}
	}

	canceled, cancel := context.WithCancel(ctx)
	cancel()

	if p, err := Replay(canceled, db, cache, false, nil); !errors.Is(err, context.Canceled) || p.Scanned != 0 || p.Total != 7 {
		t.Fatalf("canceled replay: %+v, %v", p, err)
	}

	got, err := Replay(ctx, db, cache, false, nil)
	if failure, ok := errors.AsType[*BatchError](err); !ok || failure.Count != 2 ||
		got.Summary != (Summary{Selected: 3, Processed: 1, Unsupported: 1, Failed: 2}) {
		t.Fatalf("first replay: %+v, %v", got, err)
	}

	status, err := db.Status(ctx, damaged)
	if err != nil || status.Status != "failed" {
		t.Fatalf("failed submission: %+v, %v", status, err)
	}

	// A damaged filing must not stop later files or be treated as complete.
	writeCachedSubmission(t, cache, broken+".txt", broken)
	writeCachedSubmission(t, cache, damaged+".txt", damaged)

	// Completed and unsupported accessions must be reusable by filename
	// alone. An attempt to reopen either header would fail this pass.
	for _, accession := range []string{current, legacy} {
		if err := os.Truncate(filepath.Join(cache, accession+".txt"), 0); err != nil {
			t.Fatal(err)
		}
	}

	got, err = Replay(ctx, db, cache, false, nil)
	if err != nil || got.Scanned != 7 || got.Total != 7 || got.Summary != (Summary{Selected: 4, Processed: 2, Reused: 2}) {
		t.Fatalf("resumed replay: %+v, %v", got, err)
	}

	coverage, err := db.LatestCoverage(ctx, ownership.ParserVersion)
	if err != nil || len(coverage) != 0 {
		t.Fatalf("cache scan claimed index coverage: %+v, %v", coverage, err)
	}
}
