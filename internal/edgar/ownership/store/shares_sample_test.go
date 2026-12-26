package store

import (
	"os"
	"path/filepath"
	"slices"
	"testing"
	"time"
	"wingmans/chopstick/internal/constituents"
	"wingmans/chopstick/internal/edgar/parser"

	filingstore "wingmans/chopstick/internal/edgar/filing/store"
)

// TestSharesOutstandingSample measures issuer-level availability only. A
// candidate does not establish which CUSIP a share count belongs to.
func TestSharesOutstandingSample(t *testing.T) {
	root := os.Getenv("CHOP_OWNERSHIP_SAMPLE")
	if root == "" {
		t.Skip("set CHOP_OWNERSHIP_SAMPLE to the retained data directory")
	}

	set, err := constituents.LoadJSON(filepath.Join(root, "sets", "sp500.json"))
	if err != nil {
		t.Fatal(err)
	}

	analysis, err := filingstore.OpenReadOnly(t.Context(), filepath.Join(root, "analysis.db"))
	if err != nil {
		t.Fatal(err)
	}

	t.Cleanup(func() { _ = analysis.Close() })

	ciks := set.CIKs()

	views, err := analysis.ListFilingSummaries(t.Context(), filingstore.FilingFilter{CIKs: ciks, DatePrefix: "2026"})
	if err != nil {
		t.Fatal(err)
	}

	byIssuer := make(map[string][]shareFact)
	files := 0

	for _, view := range views {
		m := view.Metadata
		if m.FilingDate < "20260401" || view.Status != parser.ParseComplete ||
			!slices.Contains([]string{"10-K", "10-K/A", "10-Q", "10-Q/A"}, m.FormType) {
			continue
		}

		f, err := parser.LoadParsedFiling(filepath.Join(root, "parsed", m.CIK, m.Accession, "filing.json"))
		if err != nil {
			t.Fatal(err)
		}

		if f.Metadata.CIK != m.CIK || f.Metadata.Accession != m.Accession || f.Status != parser.ParseComplete {
			t.Fatalf("unexpected parsed filing for %s", m.Accession)
		}

		byIssuer[m.CIK] = append(byIssuer[m.CIK], shareFacts(f)...)
		files++
	}

	t.Logf("%s set: %d issuers, %d with %d periodic filings", set.AsOf, len(ciks), len(byIssuer), files)
	checkShareCounts(t, byIssuer)

	db, err := OpenReadOnly(t.Context(), filepath.Join(root, "ownership.db"))
	if err != nil {
		t.Fatal(err)
	}

	t.Cleanup(func() { _ = db.Close() })

	for _, period := range []string{"2026-06-30", "2026-09-30"} {
		checkShareCoverage(t, db, ciks, byIssuer, period)
	}
}

func checkShareCounts(t *testing.T, byIssuer map[string][]shareFact) {
	t.Helper()

	// Check the class facts independently of Alphabet's consolidated total.
	for cik, expected := range map[string][]shareFact{
		"0000320193": {
			{"0000320193-26-000020", "2026-06-27", "", "-3", 14608963000},
			{"0000320193-26-000026", "2026-09-26", "", "-3", 14532259000},
		},
		"0000789019": {
			{"0001193125-26-323660", "2026-06-30", "", "-6", 7427000000},
			{"0001193125-26-436133", "2026-09-30", "", "-6", 7427000000},
		},
		"0001018724": {
			{"0001018724-26-000026", "2026-06-30", "", "-6", 10783000000},
			{"0001018724-26-000040", "2026-09-30", "", "-6", 10811000000},
		},
		"0001652044": {
			{"0001652044-26-000071", "2026-06-30", "CommonClassAMember", "-6", 5868000000},
			{"0001652044-26-000071", "2026-06-30", "CommonClassCMember", "-6", 5527000000},
			{"0001652044-26-000084", "2026-09-30", "CommonClassAMember", "-6", 5888000000},
			{"0001652044-26-000084", "2026-09-30", "CommonClassCMember", "-6", 5578000000},
		},
	} {
		for _, want := range expected {
			if !slices.Contains(byIssuer[cik], want) {
				t.Errorf("%s missing shares outstanding: %+v", cik, want)
			}
		}
	}
}

func checkShareCoverage(t *testing.T, db *Store, ciks []string, byIssuer map[string][]shareFact, period string) {
	t.Helper()

	end, err := time.Parse(time.DateOnly, period)
	if err != nil {
		t.Fatal(err)
	}

	from := end.AddDate(0, 0, -90).Format(time.DateOnly)

	var exact, earlier, holders, both int

	for _, cik := range ciks {
		latest := ""
		for _, c := range byIssuer[cik] {
			if c.instant >= from && c.instant <= period && c.instant > latest {
				latest = c.instant
			}
		}

		if latest == period {
			exact++
		} else if latest != "" {
			earlier++
		}

		report, err := db.LoadInstitutionalHolders(t.Context(), cik, period)
		if err != nil {
			t.Fatal(err)
		}

		if slices.ContainsFunc(report.Securities, func(s HolderSecurity) bool { return s.Managers > 0 }) {
			holders++

			if latest != "" {
				both++
			}
		}
	}

	t.Logf("%s issuers: exact=%d earlier_only=%d candidates=%d current_holders=%d both=%d",
		period, exact, earlier, exact+earlier, holders, both)
}
