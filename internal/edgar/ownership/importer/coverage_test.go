package importer

import (
	"archive/zip"
	"fmt"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
	"wingmans/chopstick/internal/edgar/ownership"
	"wingmans/chopstick/internal/edgar/ownership/store"
	"wingmans/chopstick/internal/edgar/sec"
)

func TestHolderCoverageRequiresIndexEvidence(t *testing.T) {
	t.Parallel()

	const (
		accession = "0001536411-26-000006"
		start     = "100|Demo|8-K|2026-06-30|edgar/data/100/0000000100-26-000001.txt"
		holding   = "1536411|Duquesne|13F-HR|2026-08-14|edgar/data/1536411/" + accession + ".txt"
		middle    = "100|Demo|8-K|2026-08-17|edgar/data/100/0000000100-26-000002.txt"
		end       = "100|Demo|8-K|2026-09-30|edgar/data/100/0000000100-26-000003.txt"
	)

	for _, tc := range []struct {
		name     string
		rows     []string
		received string
		partial  bool
	}{
		{"truncated", []string{start, holding}, "September 30, 2026", true},
		{"missing publication", []string{start, holding, end}, "September 30, 2026", true},
		{"missing first day", []string{holding, middle, end}, "September 30, 2026", true},
		{"no archive", []string{start, holding, middle, end}, "", true},
		{"early cutoff", []string{start, holding, middle}, "August 17, 2026", true},
		{"complete", []string{start, holding, middle, end}, "September 30, 2026", false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			ctx := t.Context()
			root := t.TempDir()

			cfg := Config{
				MasterPath: filepath.Join(root, "indexes", "master.tsv"), DatabasePath: filepath.Join(root, "ownership.db"),
				FromDate: time.Date(2026, 6, 30, 0, 0, 0, 0, time.UTC), ToYear: 2026,
				Download: sec.FilingDownloadConfig{Directory: filepath.Join(root, "filings"), UserAgent: "test test@example.org"},
			}
			if err := os.Mkdir(filepath.Dir(cfg.MasterPath), 0o700); err != nil {
				t.Fatal(err)
			}

			writeMaster(t, cfg.MasterPath, tc.rows...)

			fixtures := filepath.Join("..", "..", "..", "web", "site", "testdata", "duquesne")
			if err := os.CopyFS(cfg.Download.Directory, os.DirFS(fixtures)); err != nil {
				t.Fatal(err)
			}

			writeQuarterArchive(t, root, "2026-QTR2", "June 30, 2026", start)

			if tc.received != "" {
				rows := []string{holding, middle, end}
				if tc.received == "August 17, 2026" {
					rows = rows[:2]
				}

				writeQuarterArchive(t, root, "2026-QTR3", tc.received, rows...)
			}

			db, err := store.Initialize(ctx, cfg.DatabasePath)
			if err != nil {
				t.Fatal(err)
			}

			t.Cleanup(func() { _ = db.Close() })

			result, err := Run(ctx, &http.Client{Transport: &rejectingTransport{}}, cfg)
			if err != nil || result.Processed != 1 {
				t.Fatalf("backfill: %+v, %v", result, err)
			}

			report, err := db.LoadInstitutionalHolders(ctx, "100", "2026-06-30")
			if err != nil || report.Partial != tc.partial {
				t.Fatalf("holder coverage partial=%t, want %t, error %v", report.Partial, tc.partial, err)
			}

			coverage, err := db.LatestCoverage(ctx, ownership.ParserVersion)
			if err != nil {
				t.Fatal(err)
			}

			for _, row := range coverage {
				if row.Family != ownership.FamilyInstitutional {
					continue
				}

				if row.ThroughDate > "2026-09-30" || (tc.received == "August 17, 2026" && row.ThroughDate != "2026-08-17") {
					t.Errorf("unexpected coverage cutoff: %+v", row)
				}

				return
			}

			t.Fatal("missing institutional coverage")
		})
	}
}

func writeQuarterArchive(t *testing.T, root, quarter, received string, rows ...string) {
	t.Helper()

	dir := filepath.Join(root, "index-zips")
	if err := os.MkdirAll(dir, 0o700); err != nil {
		t.Fatal(err)
	}

	f, err := os.Create(filepath.Join(dir, quarter+".zip"))
	if err != nil {
		t.Fatal(err)
	}

	w := zip.NewWriter(f)

	entry, err := w.Create("master.idx")
	if err != nil {
		t.Fatal(err)
	}

	_, err = fmt.Fprintf(entry, "Master Index\nLast Data Received: %s\n%s%s\n", received, strings.Repeat("\n", 9), strings.Join(rows, "\n"))
	if err != nil {
		t.Fatal(err)
	}

	if err := w.Close(); err != nil {
		t.Fatal(err)
	}

	if err := f.Close(); err != nil {
		t.Fatal(err)
	}
}
