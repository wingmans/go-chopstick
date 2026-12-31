package normalize

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
	"wingmans/chopstick/internal/edgar/filing"
	"wingmans/chopstick/internal/edgar/parser"
	"wingmans/chopstick/internal/edgar/sec"
	"wingmans/chopstick/internal/platform/outbound"
)

func TestQuarterlyAssetsUseCompanyTotalAtReportDate(t *testing.T) {
	for _, want := range []struct{ accession, date, assets string }{
		{"0000104169-25-000090", "2025-04-30", "262372000000"}, // Also reports a US segment.
		{"0000104169-25-000137", "2025-07-31", "270837000000"}, // Also reports the prior year.
	} {
		t.Run(want.accession, func(t *testing.T) {
			submission, err := parser.ParseSubmission(t.Context(), filepath.Join("testdata", want.accession+".txt"))
			if err != nil {
				t.Fatal(err)
			}

			view, err := Build(submission)
			if err != nil {
				t.Fatal(err)
			}

			instant := findSummaryGroup(view.Summary, "Instant")
			assets := findFactRow(t, instant.Rows, "assets")
			value := assets.Values[want.date]

			if view.Metadata.ReportDate != strings.ReplaceAll(want.date, "-", "") {
				t.Errorf("report date = %q, want %s", view.Metadata.ReportDate, want.date)
			}

			if assets.Unit != "USD" || value.Value != want.assets {
				t.Errorf("assets at %s = %s %s, want %s USD", want.date, value.Value, assets.Unit, want.assets)
			}

			context, ok := submission.Instances[0].Context(value.ContextRef)
			if !ok || context.Entity != "0000104169" {
				t.Errorf("asset context %q has issuer %q, want Walmart (0000104169)", value.ContextRef, context.Entity)
			}
		})
	}
}

type quarterlyCorpus struct {
	Filings map[string]struct {
		Ticker string `json:"ticker"`
		Period string `json:"period"`
		Assets string `json:"assets"`
		SHA256 string `json:"sha256"`
	} `json:"filings"`
	Companies map[string]string `json:"companies"`
	Concepts  []string          `json:"concepts"`
}

func TestGolden10Q2026ParsedCorpus(t *testing.T) {
	cache := os.Getenv("CHOP_10Q_CORPUS")
	if cache == "" {
		t.Skip("set CHOP_10Q_CORPUS to the directory of pinned 10-Q submissions")
	}

	var fixture quarterlyCorpus

	data, err := os.ReadFile(filepath.Join("..", "..", "..", "..", "golden", "golden-10-Q-2026-results.json"))
	if err != nil {
		t.Fatal(err)
	}

	if err := json.Unmarshal(data, &fixture); err != nil {
		t.Fatal(err)
	}

	if len(fixture.Filings) != 24 {
		t.Fatalf("expected 24 quarterly references, got %d", len(fixture.Filings))
	}

	if os.Getenv("CHOP_10Q_DOWNLOAD") == "1" {
		fixture.downloadMissing(t, cache)
	}

	// Periods come from the SEC headers. Assets are the unsegmented
	// us-gaap:Assets USD facts at those dates in the original submissions.
	entries, err := os.ReadDir(cache)
	if err != nil {
		t.Fatal(err)
	}

	for _, entry := range entries {
		if filepath.Ext(entry.Name()) != ".txt" {
			continue
		}

		accession := strings.TrimSuffix(entry.Name(), ".txt")

		want, ok := fixture.Filings[accession]
		if !ok {
			t.Errorf("unexpected filing %s", accession)

			continue
		}

		delete(fixture.Filings, accession)
		t.Run(want.Ticker+"/"+accession, func(t *testing.T) {
			submission, err := parser.ParseSubmission(t.Context(), filepath.Join(cache, entry.Name()))
			if err != nil {
				t.Fatal(err)
			}

			if submission.SourceSHA256 != want.SHA256 {
				t.Fatalf("SHA-256 = %s, want %s", submission.SourceSHA256, want.SHA256)
			}

			view, err := Build(submission)
			if err != nil {
				t.Fatal(err)
			}

			cik := fixture.Companies[want.Ticker]
			if cik == "" || submission.Metadata.CIK != cik || submission.Metadata.FormType != "10-Q" ||
				view.Metadata.CIK != cik || view.Metadata.Accession != accession ||
				view.Metadata.FormType != "10-Q" || view.Metadata.ReportDate != strings.ReplaceAll(want.Period, "-", "") {
				t.Fatalf("unexpected metadata %+v, want 10-Q for %s at %s", view.Metadata, cik, want.Period)
			}

			instant := findSummaryGroup(view.Summary, "Instant")
			assets := findFactRow(t, instant.Rows, "assets")

			if got := assets.Values[want.Period].Value; got != want.Assets {
				t.Errorf("assets at %s = %q, want %q", want.Period, got, want.Assets)
			}

			for _, concept := range fixture.Concepts {
				if concept == "gross_profit" && (want.Ticker == "COST" || want.Ticker == "WMT") {
					continue
				}

				if concept == "liabilities" && want.Ticker == "WMT" {
					continue
				}

				if !viewHasConcept(view, concept) {
					t.Errorf("missing concept %q", concept)
				}
			}
		})
	}

	for accession, want := range fixture.Filings {
		t.Errorf("missing %s 10-Q %s for %s", want.Ticker, accession, want.Period)
	}
}

func (fixture quarterlyCorpus) downloadMissing(t *testing.T, cache string) {
	t.Helper()

	var downloader *sec.FilingDownloader

	for accession, want := range fixture.Filings {
		_, err := os.Lstat(filepath.Join(cache, accession+".txt"))
		if err == nil {
			continue
		}

		if !os.IsNotExist(err) {
			t.Fatal(err)
		}

		if downloader == nil {
			client := outbound.NewClient(outbound.Config{
				GatewayURL: os.Getenv(outbound.GatewayURLEnv),
				Username:   os.Getenv(outbound.GatewayUserEnv),
				Password:   os.Getenv(outbound.GatewayPassEnv),
			}, time.Minute)

			downloader, err = sec.NewFilingDownloader(client, sec.FilingDownloadConfig{
				Directory: cache, UserAgent: os.Getenv("CHOP_SEC_USER_AGENT"),
			})
			if err != nil {
				t.Fatalf("configure CHOP_SEC_USER_AGENT for downloads: %v", err)
			}
		}

		cik := strings.TrimLeft(fixture.Companies[want.Ticker], "0")
		record := sec.EdgarIndex{FilingPath: "edgar/data/" + cik + "/" + accession + ".txt"}

		if err := downloader.Download(t.Context(), record); err != nil {
			t.Fatalf("download %s: %v", accession, err)
		}
	}
}

func viewHasConcept(view filing.View, key string) bool {
	if key == "cash_and_cash_equivalents" {
		key = "cash"
	}

	for _, group := range view.Summary {
		for _, row := range group.Rows {
			if row.Key == key && len(row.Values) > 0 {
				return true
			}
		}
	}

	return false
}
