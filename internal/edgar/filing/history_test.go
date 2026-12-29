package filing

import (
	"testing"
	"wingmans/chopstick/internal/edgar/parser"
)

func TestBuildCompanyHistorySelectsNewestAnnualFact(t *testing.T) {
	views := []View{
		historyTestView("789019", "0000000001", "2025-08-01", "2024", "100"),
		historyTestView("789019", "0000000002", "2026-08-01", "2024", "110"),
		historyTestView("789019", "0000000003", "2025-08-01", "2023", "90"),
	}

	history, err := BuildCompanyHistory(views, "0000789019")
	if err != nil {
		t.Fatal(err)
	}

	if got, want := history.Years, []string{"2024", "2023"}; !equalStrings(got, want) {
		t.Fatalf("years = %v, want %v", got, want)
	}

	if len(history.Statements) != 3 {
		t.Fatalf("unexpected statements: %+v", history.Statements)
	}

	row := history.Statements[0].Rows[0]
	if row.Label != "Revenue" || row.Values["2024"].Value != "110" {
		t.Fatalf("unexpected 2024 history row: %+v", row)
	}

	if row.Sources["2024"] != "0000000002" {
		t.Fatalf("unexpected source: %+v", row.Sources)
	}

	if history.Statements[1].Title != "Balance sheet" || len(history.Statements[1].Rows) != 1 {
		t.Fatalf("unexpected balance history: %+v", history.Statements[1])
	}

	if history.Statements[2].Title != "Cash flow" {
		t.Fatalf("unexpected cash flow history: %+v", history.Statements[2])
	}
}

func TestHistoryChecksPartialFactsInEitherOrder(t *testing.T) {
	original := historyTestView("123", "older", "2025-01-31", "2024", "100")
	later := historyTestView("123", "newer", "2025-02-01", "2024", "110")
	later.Counts.Status = parser.ParsePartial

	later.Diagnostics = []parser.ParseDiagnostic{{Code: "xbrl_reference", Message: "another fact has a missing context"}}
	for _, views := range [][]View{{original, later}, {later, original}} {
		for unit, want := range map[string]string{"": "100", "u": "110"} {
			later.Statements.Income.Groups[0].Rows[0].Values["FY2024"] = FactValue{Value: "110", UnitRef: unit, ContextRef: "fy"}

			history, err := BuildCompanyHistory(views, "123")
			if err != nil {
				t.Fatal(err)
			}

			row := history.Statements[0].Rows[0]
			if got := row.Values["2024"].Value; got != want {
				t.Errorf("partial unit %q: got %s want %s", unit, got, want)
			}
		}
	}
}

func historyTestView(cik, accession, filingDate, year, value string) View {
	return View{
		SchemaVersion: SchemaVersion, ParserVersion: "test", TaxonomyVersion: "test",
		SourcePath: "", SourceSHA256: "", Metadata: Metadata{
			Accession: accession, CIK: cik, FormType: "10-K", FilingDate: filingDate,
			ReportDate: year + "-06-30", Company: "Microsoft Corporation",
		}, Documents: []parser.SubmissionDocument{}, Summary: []SummaryGroup{},
		Statements: Statements{
			Income: StatementView{Title: "Income statement", Groups: []SummaryGroup{{
				Title: "Fiscal year", Periods: []string{"FY" + year}, Rows: []FactSeries{{
					Key: "revenue", Label: "Revenue", Namespace: "us-gaap",
					Concept: "Revenues", Unit: "usd", Values: map[string]FactValue{
						"FY" + year: {
							Value: value, Nil: false, ContextRef: "c1",
							Decimals: "-3", UnitRef: "",
						},
					},
				}},
			}}},
			Balance: StatementView{Title: "Balance sheet", Groups: []SummaryGroup{{
				Title: "Instant", Periods: []string{year + "-06-30"}, Rows: []FactSeries{{
					Key: "assets", Label: "Assets", Namespace: "us-gaap",
					Concept: "Assets", Unit: "usd", Values: map[string]FactValue{
						year + "-06-30": {
							Value: value, Nil: false, ContextRef: "c2",
							Decimals: "-3", UnitRef: "",
						},
					},
				}},
			}}},
			CashFlow: StatementView{Title: "Cash flow", Groups: []SummaryGroup{}},
		}, Ratios: []RatioSeries{}, Quality: Quality{IdentityChecks: nil},
		Counts: Counts{
			Documents: 0, Instances: 0, Facts: 1, Contexts: 1,
			DimensionalFactsExcluded: 0, Status: "complete",
		}, Diagnostics: []parser.ParseDiagnostic{},
	}
}

// equalStrings checks if two string slices are equal.
func equalStrings(left, right []string) bool {
	if len(left) != len(right) {
		return false
	}

	for index := range left {
		if left[index] != right[index] {
			return false
		}
	}

	return true
}
