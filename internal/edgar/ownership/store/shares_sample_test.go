package store

import (
	"math/big"
	"os"
	"path/filepath"
	"slices"
	"strings"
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

	byIssuer := make(map[string][]sampleCount)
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

		byIssuer[m.CIK] = append(byIssuer[m.CIK], sampleCounts(f)...)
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

type sampleCount struct {
	accession, instant, member, shares string
}

func sampleCounts(f *parser.ParsedFiling) []sampleCount {
	shares := parser.QName{Namespace: "http://www.xbrl.org/2003/instance", Local: "shares"}

	var counts []sampleCount

	for _, x := range f.Instances {
		for _, fact := range x.Facts {
			q := fact.Concept

			common := q.Local == "CommonStockSharesOutstanding" && strings.HasPrefix(q.Namespace, "http://fasb.org/us-gaap/")
			cover := q.Local == "EntityCommonStockSharesOutstanding" && strings.HasPrefix(q.Namespace, "http://xbrl.sec.gov/dei/")

			if fact.Nil || (!common && !cover) {
				continue
			}

			c, ok := x.Context(fact.ContextRef)
			if !ok || c.Entity != f.Metadata.CIK || c.Instant == "" || len(c.Dimensions) > 1 {
				continue
			}

			member := ""

			if len(c.Dimensions) == 1 {
				d := c.Dimensions[0]
				if d.Axis.Local != "StatementClassOfStockAxis" || d.Member == nil {
					continue
				}

				member = d.Member.Local
			}

			unit, ok := x.Unit(fact.UnitRef)
			if !ok || len(unit.Measures) != 1 || unit.Measures[0] != shares {
				continue
			}

			value, ok := new(big.Rat).SetString(fact.Value)
			if ok && value.IsInt() && value.Sign() > 0 {
				counts = append(counts, sampleCount{f.Metadata.Accession, c.Instant, member, value.Num().String()})
			}
		}
	}

	return counts
}

func checkShareCounts(t *testing.T, byIssuer map[string][]sampleCount) {
	t.Helper()

	// Check the class facts independently of Alphabet's consolidated total.
	for cik, expected := range map[string][]sampleCount{
		"0000320193": {
			{"0000320193-26-000020", "2026-06-27", "", "14608963000"},
			{"0000320193-26-000026", "2026-09-26", "", "14532259000"},
		},
		"0000789019": {
			{"0001193125-26-323660", "2026-06-30", "", "7427000000"},
			{"0001193125-26-436133", "2026-09-30", "", "7427000000"},
		},
		"0001018724": {
			{"0001018724-26-000026", "2026-06-30", "", "10783000000"},
			{"0001018724-26-000040", "2026-09-30", "", "10811000000"},
		},
		"0001652044": {
			{"0001652044-26-000071", "2026-06-30", "CommonClassAMember", "5868000000"},
			{"0001652044-26-000071", "2026-06-30", "CommonClassCMember", "5527000000"},
			{"0001652044-26-000084", "2026-09-30", "CommonClassAMember", "5888000000"},
			{"0001652044-26-000084", "2026-09-30", "CommonClassCMember", "5578000000"},
		},
	} {
		for _, want := range expected {
			if !slices.Contains(byIssuer[cik], want) {
				t.Errorf("%s missing shares outstanding: %+v", cik, want)
			}
		}
	}
}

func checkShareCoverage(t *testing.T, db *Store, ciks []string, byIssuer map[string][]sampleCount, period string) {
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
