package main

import (
	"bytes"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"wingman.com/chopstick/internal/platform/appdata"
	"wingman.com/chopstick/internal/prices"
	pricestore "wingman.com/chopstick/internal/prices/store"
)

func TestIngestStatusReadsLocalCoverage(t *testing.T) {
	root := t.TempDir()
	t.Setenv(appdata.EnvName, root)
	t.Setenv("EDGAR_SET", "test")
	t.Setenv("EDGAR_FORM_TYPES", "10-K")
	t.Setenv("CHOP_COMMAND_ADDRESS", "127.0.0.1:0")
	t.Setenv("EDGAR_NATS_URL", "nats://127.0.0.1:0")
	t.Setenv("CHOP_OUTBOUND_GATEWAY_URL", "http://127.0.0.1:0")

	manifest := filepath.Join(root, "sets", "test.json")
	writeIngestFixture(t, manifest, `{
		"name":"test", "as_of":"2026-10-01", "source":"fixture", "members":[
			{"cik":"0000000001", "ticker":"AAA", "name":"Current"},
			{"cik":"0000000001", "ticker":"BBB", "name":"Behind"},
			{"cik":"0000000001", "ticker":"CCC", "name":"No history"}
		]}`)

	master := filepath.Join(root, "cache", "indexes", "master.tsv")
	writeIngestFixture(t, master, `1|Acme|10-K|2026-09-30|edgar/data/1/old.txt
1|Acme|10-K|2026-10-01|edgar/data/1/found.txt
0000000001|Acme|10-K|2026-10-01|edgar/data/1/found.txt
1|Acme|SCHEDULE 13D|2026-10-02|edgar/data/1/missing.txt
1|Acme|S-1|2026-10-04|edgar/data/1/manual.txt
2|Other|10-K|2026-10-05|edgar/data/2/other.txt
1|Acme|10-K|2027-01-01|edgar/data/1/next.txt
`)
	quarter := filepath.Join(filepath.Dir(master), "quarterly", "2026-QTR4.tsv")
	writeIngestFixture(t, quarter, "")

	stamp := time.Date(2026, time.October, 30, 0, 0, 0, 0, time.UTC)
	if err := os.Chtimes(master, stamp, stamp); err != nil {
		t.Fatal(err)
	}

	if err := os.Chtimes(quarter, stamp.Add(time.Hour), stamp.Add(time.Hour)); err != nil {
		t.Fatal(err)
	}

	writeIngestFixture(t, filepath.Join(root, "cache", "filings", "edgar/data/1/found.txt"), "filing")

	command := ingestStatusCLI{Manifest: &manifest, MarketDB: filepath.Join(root, "market.db")}
	seedIngestPrices(t, command.MarketDB, stamp)

	now := time.Date(2026, time.November, 2, 23, 0, 0, 0, time.UTC) // Monday before the New York cutoff.

	var output bytes.Buffer
	if err := command.printStatus(t.Context(), &output, now, true); err != nil {
		t.Fatal(err)
	}

	for _, want := range []string{
		"Target 2026-10-30, latest stored 2026-10-30",
		"1 current, 1 behind, 1 without observations",
		"2 symbol-days (2026-10-19 through 2026-10-30, weekday estimate)",
		"2026-QTR4, automatic forms",
		"Master index stale relative to local cache, quarter file present",
		"2 indexed, 1 downloaded, 1 missing locally",
	} {
		if !strings.Contains(output.String(), want) {
			t.Errorf("missing %q in:\n%s", want, &output)
		}
	}

	if strings.Contains(output.String(), "Filing list") {
		t.Fatal("the verbose overview should list filings only when requested")
	}

	for _, test := range []struct {
		selection           string
		downloaded, missing int
	}{
		{selection: "missing", missing: 1},
		{selection: "downloaded", downloaded: 1},
		{selection: "all", downloaded: 1, missing: 1},
	} {
		output.Reset()

		listing := ingestStatusCLI{Filings: &test.selection}
		if err := listing.printEDGARCoverage(t.Context(), &output, now, true); err != nil {
			t.Fatal(err)
		}

		if strings.Count(output.String(), "edgar/data/1/found.txt") != test.downloaded ||
			strings.Count(output.String(), "edgar/data/1/missing.txt") != test.missing ||
			strings.Contains(output.String(), "manual.txt") || strings.Contains(output.String(), "other.txt") {
			t.Errorf("unexpected %s listing:\n%s", test.selection, &output)
		}
	}

	t.Run("named set", func(t *testing.T) {
		t.Setenv("EDGAR_SET", "other")

		var model cli

		parser, err := newParser(&model, testDefaults())
		if err != nil {
			t.Fatal(err)
		}

		if _, err := parser.Parse([]string{"ingest", "status", "--filings", "missing", "--set", "test", "--verbose"}); err != nil {
			t.Fatal(err)
		}

		var report bytes.Buffer
		if err := model.Ingest.Status.printStatus(t.Context(), &report, now, model.Verbose); err != nil {
			t.Fatal(err)
		}

		for _, text := range []string{"Yahoo prices (test)", "EDGAR local index coverage (test,", "edgar/data/1/missing.txt"} {
			if !strings.Contains(report.String(), text) {
				t.Errorf("missing %q in:\n%s", text, &report)
			}
		}

		report.Reset()

		if err := model.Ingest.Status.printStatus(t.Context(), &report, now, false); err != nil {
			t.Fatal(err)
		}

		const want = `Ingest status as of 2026-11-02
Yahoo prices (test):
  Latest 2026-10-30
  Weekday target 2026-10-30
  Current 1
  Behind 1
  Without observations 1

EDGAR (test, 2026-QTR4):
  Missing locally 1
  Downloaded 1 of 2
  Latest indexed 2027-01-01
  Master index stale
`
		if report.String() != want {
			t.Fatalf("summary:\n%s\nwant:\n%s", &report, want)
		}
	})

	writeIngestFixture(t, filepath.Join(root, "cache", "filings", "edgar/data/1/missing.txt"), "filing")

	command.MarketDB = filepath.Join(root, "missing.db")

	output.Reset()

	if err := command.printStatus(t.Context(), &output, now, true); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("missing market database error = %v", err)
	}

	if !strings.Contains(output.String(), "Yahoo prices unavailable:") ||
		!strings.Contains(output.String(), "Master index stale") ||
		!strings.Contains(output.String(), "2 indexed, 2 downloaded, 0 missing locally") {
		t.Fatalf("partial report:\n%s", &output)
	}

	if _, err := os.Stat(command.MarketDB); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("status created the missing database: %v", err)
	}

	command.MarketDB = filepath.Join(root, "market.db")

	if err := os.Remove(master); err != nil {
		t.Fatal(err)
	}

	output.Reset()

	if err := command.printStatus(t.Context(), &output, now.Add(3*time.Hour), true); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("missing index error = %v", err)
	}

	if !strings.Contains(output.String(), "Target 2026-11-02") ||
		!strings.Contains(output.String(), "EDGAR local index coverage unavailable:") {
		t.Fatalf("partial report after cutoff:\n%s", &output)
	}
}

func writeIngestFixture(t *testing.T, path, data string) {
	t.Helper()

	if err := os.MkdirAll(filepath.Dir(path), 0o750); err != nil {
		t.Fatal(err)
	}

	if err := os.WriteFile(path, []byte(data), 0o600); err != nil {
		t.Fatal(err)
	}
}

func seedIngestPrices(t *testing.T, path string, friday time.Time) {
	t.Helper()
	ctx := t.Context()

	store, err := pricestore.Open(ctx, path)
	if err != nil {
		t.Fatal(err)
	}

	defer func() { _ = store.Close() }()

	securities := []pricestore.Security{
		{CIK: "0000000001", Symbol: "AAA", Name: "Current"},
		{CIK: "0000000001", Symbol: "BBB", Name: "Behind"},
	}
	if err := store.RegisterSecurities(ctx, prices.Provider, securities, friday); err != nil {
		t.Fatal(err)
	}

	wednesday := friday.AddDate(0, 0, -2)

	observations := [][]pricestore.Price{
		{{Date: wednesday, Close: 1, AdjustedClose: 1}, {Date: friday, Close: 2, AdjustedClose: 2}},
		{{Date: friday.AddDate(0, 0, -1), Close: 1, AdjustedClose: 1}},
	}
	for index, security := range securities {
		item := pricestore.WorkItem{
			Provider: prices.Provider, Security: security, Kind: pricestore.WorkBootstrap,
			From: wednesday, Through: friday,
		}
		if _, err := store.Save(ctx, item, observations[index], nil, friday); err != nil {
			t.Fatal(err)
		}
	}
}
