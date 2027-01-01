package membership

import (
	"errors"
	"os"
	"path/filepath"
	"testing"
	"time"
	"wingmans/chopstick/internal/ingest/membership/internal/ishares"
	"wingmans/chopstick/internal/platform/appdata"
)

func TestRussellMembersUsesLatestVerifiedRevision(t *testing.T) {
	root := appdata.Dir(t.TempDir())

	const index = "russell1000"

	s := russellSnapshot{
		FormatVersion: 1, Index: index, Fund: "IWB", SourceURL: "https://example.org/iwb",
		AsOf: "2026-12-15", FetchedAt: time.Date(2026, 12, 16, 0, 0, 0, 0, time.UTC),
		RowCount: 4, Resolved: 3, Unresolved: 1, Unmatched: 1,
		Holdings: []ishares.Holding{
			{Ticker: "A", Name: "Additional", CIK: "0000000001", Exchange: "NYSE"},
			{Ticker: "A", Name: "First", CIK: "0000000001", Exchange: "NYSE", WeightPct: "0.06"},
			{Ticker: "B", Name: "Unknown", Exchange: "NASDAQ"},
			{Ticker: "C", Name: "Right", CIK: "0000000002", Exchange: "NO MARKET (E.G. UNLISTED)"},
		},
	}

	var latest string

	for i, name := range []string{"First", "Second", "Correction"} {
		if i > 0 {
			s.AsOf = "2026-12-16"
		}

		s.FetchedAt = s.FetchedAt.Add(time.Second)
		s.Holdings[1].Name = name

		digest, err := s.digest()
		if err != nil {
			t.Fatal(err)
		}

		s.SHA256 = digest

		path, written, err := s.publish(root)
		if err != nil || !written {
			t.Fatalf("publish %s: %v", name, err)
		}

		latest = path
	}

	set, count, err := RussellMembers(root, index)
	if err != nil || count != 4 || set.AsOf != s.AsOf || set.Benchmark != "IWB" ||
		len(set.Members) != 1 || set.Members[0].Name != "Correction" {
		t.Fatalf("set=%+v count=%d error=%v", set, count, err)
	}

	files, err := RussellSnapshots(root.Root(), index)
	if err != nil || len(files) != 2 || files[0].Date != "2026-12-16" || files[1].Date != "2026-12-15" {
		t.Fatalf("snapshot dates=%+v error=%v", files, err)
	}

	for i, want := range []string{"Correction", "First"} {
		holdings, err := files[i].Holdings()
		if err != nil || len(holdings.Members) != 4 || holdings.Members[0].Name != "Additional" ||
			holdings.Members[1].Name != want || holdings.Members[2].CIK != "" {
			t.Fatalf("holdings=%+v error=%v", holdings, err)
		}
	}

	listed, err := files[0].ListedMembers()
	if err != nil || len(listed.Members) != 1 || listed.Members[0] != set.Members[0] {
		t.Fatalf("profile tickers should use listed matches only: %+v, %v", listed, err)
	}

	if err := os.WriteFile(latest, []byte("{}"), 0o600); err != nil {
		t.Fatal(err)
	}

	if _, err := files[0].Holdings(); err == nil {
		t.Fatal("browser accepted corrupt latest revision")
	}

	if _, _, err := RussellMembers(root, index); err == nil {
		t.Fatal("ignored corrupt latest revision")
	}
}

func TestRussellWriteDoesNotReplaceExistingFile(t *testing.T) {
	dir := t.TempDir()

	path := filepath.Join(dir, "snapshot.json")
	if err := os.WriteFile(path, []byte("original"), 0o600); err != nil {
		t.Fatal(err)
	}

	var snapshot russellSnapshot
	if err := snapshot.write(path); !errors.Is(err, os.ErrExist) {
		t.Fatalf("expected collision, got %v", err)
	}

	if data, err := os.ReadFile(path); err != nil || string(data) != "original" {
		t.Fatalf("original changed: %s err=%v", data, err)
	}

	if entries, err := os.ReadDir(dir); err != nil || len(entries) != 1 {
		t.Fatalf("temporary file leaked: %v err=%v", entries, err)
	}
}
