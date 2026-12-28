package constituents

import (
	"strings"
	"testing"
)

func TestSetWriteJSONNormalizesAndSortsMembers(t *testing.T) {
	t.Parallel()

	set := Set{
		Name: "sp500", AsOf: "2026-09-14", Source: "test",
		Members: []Member{
			{CIK: "789019", Ticker: "msft", Name: " Microsoft Corporation "},
			{CIK: "320193", Ticker: "aapl", Name: "Apple Inc."},
		},
	}

	var output strings.Builder
	if err := set.WriteJSON(&output); err != nil {
		t.Fatalf("WriteJSON returned error: %v", err)
	}

	if !strings.Contains(output.String(), `"cik": "0000320193"`) {
		t.Fatal("expected normalized CIK")
	}

	if strings.Index(output.String(), `"ticker": "AAPL"`) > strings.Index(output.String(), `"ticker": "MSFT"`) {
		t.Fatal("expected members sorted by ticker")
	}
}

func TestMembersByCIK(t *testing.T) {
	a := Member{CIK: "1", Ticker: "GOOGL", Name: "Alphabet", ISIN: "A"}
	c := Member{CIK: "1", Ticker: "GOOG", Name: "Alphabet", ISIN: "C"}
	only := Member{CIK: "2", Ticker: "AMZN", Name: "Amazon"}
	issuer := Member{CIK: "1", Name: "Alphabet"}

	for _, members := range [][]Member{{a, c, only}, {c, a, only}} {
		set := Set{Members: members}
		for query, want := range map[string]Member{"": issuer, "Alphabet": issuer, "goog": c, "GOOGL": a} {
			got := set.MembersByCIK(query)
			if got["1"] != want || got["2"] != only {
				t.Errorf("query %q: %+v", query, got)
			}
		}
	}
}

func TestSetValidateRejectsDuplicateTickers(t *testing.T) {
	t.Parallel()

	set := Set{
		Name: "sp500", AsOf: "2026-09-14", Source: "test",
		Members: []Member{
			{CIK: "1", Ticker: "AAA", Name: "A"},
			{CIK: "2", Ticker: "AAA", Name: "B"},
		},
	}
	if err := set.Validate(); err == nil || !strings.Contains(err.Error(), "duplicate ticker") {
		t.Fatalf("expected duplicate ticker error, got %v", err)
	}
}
