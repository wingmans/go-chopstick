package normalize

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"wingmans/chopstick/internal/edgar/filing"
	"wingmans/chopstick/internal/edgar/parser"
)

func TestGolden10Q2026ParsedCorpus(t *testing.T) {
	var fixture struct {
		Filings map[string]struct {
			Ticker string `json:"ticker"`
			Period string `json:"period"`
			Assets string `json:"assets"`
		} `json:"filings"`
		Companies map[string]string `json:"companies"`
		Concepts  []string          `json:"concepts"`
	}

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

	// Periods come from the SEC headers. Assets are the unsegmented
	// us-gaap:Assets USD facts at those dates in the original submissions.
	paths, err := filepath.Glob(filepath.Join("..", "..", "..", "..", "golden", "10q-2026", "*.txt"))
	if err != nil {
		t.Fatal(err)
	}

	for _, path := range paths {
		accession := strings.TrimSuffix(filepath.Base(path), ".txt")

		want, ok := fixture.Filings[accession]
		if !ok {
			t.Errorf("unexpected filing %s", accession)

			continue
		}

		delete(fixture.Filings, accession)
		t.Run(want.Ticker+"/"+accession, func(t *testing.T) {
			submission, err := parser.ParseSubmission(t.Context(), path)
			if err != nil {
				t.Fatal(err)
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
