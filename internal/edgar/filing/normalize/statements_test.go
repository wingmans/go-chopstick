package normalize

import (
	"testing"
	"wingmans/chopstick/internal/edgar/filing"
	"wingmans/chopstick/internal/edgar/parser"
)

func TestLiabilitiesRequireOneInstanceAndContext(t *testing.T) {
	balance := parser.FactContext{
		ID: "balance", Instant: "2025-04-30", Entity: "0000104169", Scheme: "http://www.sec.gov/CIK",
	}
	restated := balance
	restated.ID = "restated"

	other := balance
	other.Entity = "0000999999"

	units := []parser.FactUnit{{ID: "usd", Measures: []parser.QName{{Local: "USD"}}}}
	total := parser.Fact{
		Concept:    parser.QName{Namespace: testUSGAAPNamespace, Local: "LiabilitiesAndStockholdersEquity"},
		ContextRef: balance.ID, UnitRef: "usd", Value: "150",
	}
	equity := parser.Fact{
		Concept:    parser.QName{Namespace: testUSGAAPNamespace, Local: "StockholdersEquity"},
		ContextRef: balance.ID, UnitRef: "usd", Value: "90",
	}
	restatedEquity := equity
	restatedEquity.ContextRef = restated.ID

	for _, tc := range []struct {
		name      string
		instances []parser.XBRLInstance
		want      string
	}{
		{"same context", []parser.XBRLInstance{
			{Contexts: []parser.FactContext{balance}, Units: units, Facts: []parser.Fact{total, equity}},
		}, "60"},
		{"different contexts", []parser.XBRLInstance{
			{Contexts: []parser.FactContext{balance, restated}, Units: units, Facts: []parser.Fact{total, restatedEquity}},
		}, ""},
		{"another issuer reuses the context ID", []parser.XBRLInstance{
			{Contexts: []parser.FactContext{balance}, Units: units, Facts: []parser.Fact{total}},
			{DocumentIndex: 1, Contexts: []parser.FactContext{other}, Units: units, Facts: []parser.Fact{equity}},
		}, ""},
	} {
		t.Run(tc.name, func(t *testing.T) {
			view, err := Build(&parser.ParsedFiling{Instances: tc.instances})
			if err != nil {
				t.Fatal(err)
			}

			rows := findSummaryGroup(view.Statements.Balance.Groups, "Instant").Rows
			values := make(map[string]string)

			for _, row := range rows {
				values[row.Key] = row.Values[balance.Instant].Value
			}

			if values["liabilities_and_equity"] != "150" || values["equity"] != "90" {
				t.Fatalf("lost reported values: %v", values)
			}

			if got, present := values["liabilities"]; got != tc.want || present != (tc.want != "") {
				t.Fatalf("liabilities = %q, want %q", got, tc.want)
			}
		})
	}
}

func TestFallbackMissingEquityUsesNCIInclusiveEquity(t *testing.T) {
	accumulator := &statementAccumulator{Rows: map[string]map[string]*filing.FactSeries{
		"Instant": {
			"equity_including_noncontrolling_interest\x00USD": {
				Key: "equity_including_noncontrolling_interest", Label: "Equity including noncontrolling interest",
				Namespace: "us-gaap", Concept: "StockholdersEquityIncludingPortionAttributableToNoncontrollingInterest", Unit: "USD",
				Values: map[string]filing.FactValue{
					"2025-12-31": testFactValue("90", "balance"),
				},
			},
		},
	}}

	fallbackMissingEquity(accumulator)

	fallback := accumulator.Rows["Instant"]["equity\x00USD"]
	if fallback == nil || fallback.Namespace != "derived" || fallback.Concept != "EquityIncludingNoncontrollingInterestFallback" {
		t.Fatalf("unexpected equity fallback: %+v", fallback)
	}

	if got := fallback.Values["2025-12-31"].Value; got != "90" {
		t.Fatalf("equity fallback = %q, want 90", got)
	}
}

func TestFallbackMissingEquityKeepsPlainEquity(t *testing.T) {
	accumulator := &statementAccumulator{Rows: map[string]map[string]*filing.FactSeries{
		"Instant": {
			"equity\x00USD": {
				Key: "equity", Label: "Shareholders' equity",
				Namespace: "us-gaap", Concept: "StockholdersEquity", Unit: "USD",
				Values: map[string]filing.FactValue{
					"2025-12-31": testFactValue("80", "balance"),
				},
			},
			"equity_including_noncontrolling_interest\x00USD": {
				Key: "equity_including_noncontrolling_interest", Label: "Equity including noncontrolling interest",
				Namespace: "us-gaap", Concept: "StockholdersEquityIncludingPortionAttributableToNoncontrollingInterest", Unit: "USD",
				Values: map[string]filing.FactValue{
					"2025-12-31": testFactValue("90", "balance"),
				},
			},
		},
	}}

	fallbackMissingEquity(accumulator)

	if got := accumulator.Rows["Instant"]["equity\x00USD"].Values["2025-12-31"].Value; got != "80" {
		t.Fatalf("plain equity changed to %q, want 80", got)
	}
}

func testFactValue(value, context string) filing.FactValue {
	return filing.FactValue{
		Value: value, Nil: false, ContextRef: context, Decimals: "", UnitRef: "usd",
	}
}
