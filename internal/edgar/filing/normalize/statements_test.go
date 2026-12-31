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

func TestCurrentRatioRequiresTheSameEntity(t *testing.T) {
	const (
		scheme  = "http://www.sec.gov/CIK"
		instant = "2025-04-30"
	)

	for _, tc := range []struct {
		name, entity, scheme, want string
	}{
		{"same issuer in different contexts", "0000104169", scheme, "1.67x"},
		{"different issuer", "0000999999", scheme, ""},
		{"same number in another scheme", "0000104169", "urn:issuer", ""},
	} {
		t.Run(tc.name, func(t *testing.T) {
			instance := parser.XBRLInstance{
				Contexts: []parser.FactContext{
					{ID: "a", Instant: instant, Entity: "0000104169", Scheme: scheme},
					{ID: "b", Instant: instant, Entity: tc.entity, Scheme: tc.scheme},
				},
				Units: []parser.FactUnit{{ID: "usd", Measures: []parser.QName{{Local: "USD"}}}},
				Facts: []parser.Fact{
					{
						Concept:    parser.QName{Namespace: testUSGAAPNamespace, Local: "AssetsCurrent"},
						ContextRef: "a", UnitRef: "usd", Value: "150",
					},
					{
						Concept:    parser.QName{Namespace: testUSGAAPNamespace, Local: "LiabilitiesCurrent"},
						ContextRef: "b", UnitRef: "usd", Value: "90",
					},
				},
			}

			view, err := Build(&parser.ParsedFiling{Instances: []parser.XBRLInstance{instance}})
			if err != nil {
				t.Fatal(err)
			}

			var got string

			for _, ratio := range view.Ratios {
				if ratio.Key == "current_ratio" {
					got = ratio.Values["Instant:"+instant]
				}
			}

			if got != tc.want {
				t.Fatalf("current ratio = %q, want %q", got, tc.want)
			}
		})
	}
}

func TestFallbackMissingEquityUsesNCIInclusiveEquity(t *testing.T) {
	const instant = "2025-04-30"

	instance := parser.XBRLInstance{
		Contexts: []parser.FactContext{
			{ID: "balance", Instant: instant, Entity: "0000104169", Scheme: "http://www.sec.gov/CIK"},
		},
		Units: []parser.FactUnit{{ID: "usd", Measures: []parser.QName{{Local: "USD"}}}},
		Facts: []parser.Fact{
			{
				Concept:    parser.QName{Namespace: testUSGAAPNamespace, Local: "LiabilitiesAndStockholdersEquity"},
				ContextRef: "balance", UnitRef: "usd", Value: "150",
			},
			{
				Concept: parser.QName{
					Namespace: testUSGAAPNamespace,
					Local:     "StockholdersEquityIncludingPortionAttributableToNoncontrollingInterest",
				},
				ContextRef: "balance", UnitRef: "usd", Value: "90",
			},
		},
	}

	view, err := Build(&parser.ParsedFiling{Instances: []parser.XBRLInstance{instance}})
	if err != nil {
		t.Fatal(err)
	}

	rows := findSummaryGroup(view.Statements.Balance.Groups, "Instant").Rows
	fallback := findFactRow(t, rows, "equity")

	if fallback.Namespace != "derived" || fallback.Concept != "EquityIncludingNoncontrollingInterestFallback" {
		t.Fatalf("unexpected equity fallback: %+v", fallback)
	}

	if got := fallback.Values[instant].Value; got != "90" {
		t.Fatalf("equity fallback = %q, want 90", got)
	}

	if len(view.Ratios) != 1 || view.Ratios[0].Key != "debt_to_equity" ||
		view.Ratios[0].Values["Instant:"+instant] != "0.67x" {
		t.Fatalf("expected liabilities to equity of 0.67x, got %v", view.Ratios)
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
