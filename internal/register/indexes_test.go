package register

import (
	"bytes"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"testing"
	"wingmans/chopstick/internal/constituents"
)

func TestUnresolvedHoldingsWithSharedTickers(t *testing.T) {
	previous := []constituents.Member{
		{Ticker: "ADRO", Name: "Chinook"},
		{Ticker: "ADRO", Name: "Chinook CVR"},
		{Ticker: "-", Name: "Other right"},
		{Ticker: "-", Name: "Unlisted"},
	}
	current := []constituents.Member{previous[1], previous[0], previous[3]}

	changes := compareIndexMembers(previous, current)
	if len(changes.Added) != 0 || len(changes.Removed) != 1 || changes.Removed[0] != previous[2] {
		t.Fatalf("unexpected changes %+v", changes)
	}
}

func TestListedHoldingsWithSharedTickers(t *testing.T) {
	positions := []constituents.Member{
		{Ticker: "SYY", CIK: "0002134688", Name: "SYSCO HOLDINGS"},
		{Ticker: "SYY", CIK: "0002134688", Name: "SYSCO HOLDINGS CORP"},
	}

	changes := compareIndexMembers(positions, positions)
	if len(changes.Added) != 0 || len(changes.Removed) != 0 {
		t.Fatalf("unchanged positions reported as changes: %+v", changes)
	}

	changes = compareIndexMembers(positions, positions[1:])
	if len(changes.Added) != 0 || !slices.Equal(changes.Removed, positions[:1]) {
		t.Fatalf("wrong position removed: %+v", changes)
	}
}

func TestIndexImportAndReplay(t *testing.T) {
	ctx := t.Context()
	root := t.TempDir()

	store := At(root)
	if err := store.Setup(ctx); err != nil {
		t.Fatal(err)
	}

	baseline := constituents.Set{Name: "sp500", AsOf: "2026-11-23", Source: "https://example.com/sp500", Members: []constituents.Member{
		{Ticker: "GOOG", CIK: "1652044", Name: "Alphabet", ISIN: "US02079K1079"},
		{Ticker: "GOOGL", CIK: "1652044", Name: "Alphabet", ISIN: "US02079K3059"},
		{Ticker: "OLD", CIK: "789019", Name: "Renamed", ISIN: "US5949181045"},
		{Ticker: "REUSE", CIK: "320193", Name: "Prior security", ISIN: "US0378331005"},
		{Ticker: "AMZN", CIK: "1018724", Name: "Amazon"},
	}}
	for i := len(baseline.Members); i < 500; i++ {
		baseline.Members = append(baseline.Members, constituents.Member{
			Ticker: fmt.Sprintf("T%03d", i), CIK: strconv.Itoa(i + 1), Name: fmt.Sprintf("Member %d", i),
		})
	}

	var output bytes.Buffer
	if err := store.ImportIndex(ctx, baseline, "", &output); err != nil {
		t.Fatal(err)
	}

	if !strings.Contains(output.String(), "500 securities (baseline)") {
		t.Fatal(output.String())
	}

	next := baseline
	next.AsOf = "2026-12-02"

	next.Members = slices.Clone(baseline.Members)
	for i, member := range next.Members {
		switch member.Ticker {
		case "GOOG":
			next.Members[i] = constituents.Member{Ticker: "JOIN", CIK: "911", Name: "New member"}
		case "OLD":
			next.Members[i].Ticker = "NEW"
		case "REUSE":
			next.Members[i].ISIN = "US88160R1014"
		case "AMZN":
			next.Members[i].ISIN, next.Members[i].MIC = "US0231351067", "XNAS"
		}
	}

	output.Reset()

	if err := store.ImportIndex(ctx, next, "", &output); err != nil {
		t.Fatal(err)
	}

	for _, marker := range []string{"2 added, 2 removed, 1 renamed", "Added JOIN", "Removed GOOG ", "Renamed OLD to NEW"} {
		if !strings.Contains(output.String(), marker) {
			t.Fatalf("missing %q in %s", marker, output.String())
		}
	}

	if err := store.ImportIndex(ctx, next, "", io.Discard); err != nil {
		t.Fatalf("repeat identical import: %v", err)
	}

	conflict := next

	conflict.Source = "https://example.com/conflict"
	if err := store.ImportIndex(ctx, conflict, "", io.Discard); err == nil || !strings.Contains(err.Error(), "conflicting") {
		t.Fatalf("conflicting date: %v", err)
	}

	short := next

	short.AsOf, short.Members = "2026-12-03", next.Members[:10]
	if err := store.ImportIndex(ctx, short, "", io.Discard); err == nil {
		t.Fatal("accepted an incomplete snapshot")
	}

	if _, err := os.Stat(filepath.Join(indexArchive(root, "sp500"), short.AsOf+".json")); !os.IsNotExist(err) {
		t.Fatalf("incomplete snapshot was retained: %v", err)
	}

	const snapshot = "../../golden/nasdaq100-2026-11-02.json"

	output.Reset()

	if err := store.ImportIndexFile(ctx, snapshot, true, &output); err != nil {
		t.Fatal(err)
	}

	if !strings.Contains(output.String(), "Would import 101 members of nasdaq100") {
		t.Fatal(output.String())
	}

	if _, err := os.Stat(indexArchive(root, "nasdaq100")); !os.IsNotExist(err) {
		t.Fatalf("preview retained a snapshot: %v", err)
	}

	ndx, err := constituents.LoadJSON(snapshot)
	if err != nil {
		t.Fatal(err)
	}

	if err := store.ImportIndexFile(ctx, snapshot, false, io.Discard); err != nil {
		t.Fatal(err)
	}

	// A fresh database can replay just one index and then restore the full Register.
	rebuilt := Register{Database: filepath.Join(root, "rebuilt.db")}
	if err := rebuilt.Setup(ctx); err != nil {
		t.Fatal(err)
	}

	if err := rebuilt.ReprocessIndexes(ctx, "sp500", false, io.Discard); err != nil {
		t.Fatal(err)
	}

	if history, err := rebuilt.IndexHistory(ctx, "nasdaq100", ""); err != nil || len(history.Dates) != 0 {
		t.Fatalf("targeted replay wrote Nasdaq-100: dates=%v err=%v", history.Dates, err)
	}

	for _, name := range []string{"sp500", "nasdaq100"} {
		if err := os.Remove(filepath.Join(root, "sets", name+".json")); err != nil {
			t.Fatal(err)
		}
	}

	if _, err := rebuilt.Reprocess(ctx, filepath.Join(root, "sec"), filepath.Join(root, "filings"), "", false, io.Discard); err != nil {
		t.Fatal(err)
	}

	for _, want := range []struct{ id, date, benchmark string }{
		{"sp500", next.AsOf, "^GSPC"},
		{"nasdaq100", ndx.AsOf, "^NDX"},
	} {
		current, err := constituents.LoadJSON(filepath.Join(root, "sets", want.id+".json"))
		if err != nil || current.AsOf != want.date {
			t.Fatalf("restore current %s: %v, %v", want.id, current, err)
		}

		if want.id == "nasdaq100" && !slices.Equal(current.Members, ndx.Members) {
			t.Fatal("Nasdaq replay changed the reviewed members")
		}

		if current.Benchmark != want.benchmark {
			t.Fatalf("%s benchmark = %q, want %q", want.id, current.Benchmark, want.benchmark)
		}

		history, err := rebuilt.IndexHistory(ctx, want.id, "")
		if err != nil || compareIndexSnapshots(history.Snapshot, *current) != nil {
			t.Fatalf("replayed %s database differs from exported set: %v", want.id, err)
		}
	}

	history, err := rebuilt.IndexHistory(ctx, "sp500", "")
	if err != nil || !slices.Equal(history.Dates, []string{next.AsOf, baseline.AsOf}) ||
		len(history.Changes.Added) != 2 || len(history.Changes.Removed) != 2 || len(history.Changes.Renamed) != 1 {
		t.Fatalf("replayed history: dates=%v changes=%+v err=%v", history.Dates, history.Changes, err)
	}

	member := history.Snapshot.Members[0]
	if member.Ticker != "AMZN" || member.MIC != "XNAS" || member.ISIN != "US0231351067" {
		t.Fatalf("replayed identifiers: %+v", member)
	}
}
