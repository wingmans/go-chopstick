package store

import (
	"strings"
	"testing"
	"wingmans/chopstick/internal/edgar/parser"
)

func TestShareCountSelection(t *testing.T) {
	const period = "2026-09-30"

	exact := shareFact{"balance", period, "", "-5", 459700000}
	precise := shareFact{"cover", period, "", "INF", 459674889}
	conflict := shareFact{"different", period, "", "0", 450000000}
	first := shareFact{"first", "2026-07-02", "", "0", 50}
	older := shareFact{"older", "2026-07-01", "", "0", 60}
	near := shareFact{"near", "2026-09-26", "", "0", 70}
	later := shareFact{"later", "2026-10-01", "", "0", 80}
	classA := shareFact{"a", period, "CommonClassAMember", "-6", 5888000000}
	classC := shareFact{"c", period, "CommonClassCMember", "-6", 5578000000}

	for _, tc := range []struct {
		name   string
		facts  []shareFact
		splits []string
		want   shareFact
		reason string
	}{
		{"same day", []shareFact{near, exact, later}, nil, exact, ""},
		{"precision", []shareFact{exact, exact, precise}, nil, precise, ""},
		{"disagreement", []shareFact{precise, conflict, near}, nil, shareFact{}, "Conflicting"},
		{"inclusive", []shareFact{older, first}, []string{}, first, ""},
		{"outside window", []shareFact{older, later}, nil, shareFact{}, "90 days"},
		{"closest", []shareFact{near, later, first}, []string{near.instant, later.instant}, near, ""},
		{"split", []shareFact{near}, []string{period}, shareFact{}, "Split"},
		{"unknown split history", []shareFact{near}, nil, shareFact{}, "split history"},
		{"combined classes", []shareFact{exact, classA, classC}, nil, shareFact{}, "Ambiguous"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			got := selectShareCount(tc.facts, period, "COMMON STOCK", 1, tc.splits)
			if got.Shares != tc.want.shares || got.Accession != tc.want.accession || !strings.Contains(got.Reason, tc.reason) {
				t.Fatalf("unexpected share count: %+v", got)
			}
		})
	}

	count := selectShareCount([]shareFact{exact, classA, classC}, period, "CLASS C CAPITAL STOCK", 2, nil)
	if count.Shares != classC.shares {
		t.Fatalf("wrong class: %+v", count)
	}

	if c := selectShareCount([]shareFact{exact}, period, "COMMON STOCK", 2, nil); c.Reason == "" {
		t.Fatal("accepted unclassified shares for multiple identifiers")
	}

	s := HolderSecurity{Holders: []InstitutionalHolder{{Period: period, Classes: []string{"CAP STK CL A"}}}}
	if !s.scheduleConflict(period, "CLASS C CAPITAL STOCK") || s.scheduleConflict(period, "CLASS A COMMON STOCK") {
		t.Error("explicit class conflict did not match the dated Schedule")
	}
}

func TestPercentOutUsesPositionPeriod(t *testing.T) {
	s := HolderSecurity{Outstanding: []ShareCount{
		{Period: "2026-09-30", Date: "2026-09-30", Shares: 10811000000},
		{Period: "2026-06-30", Date: "2026-06-27", Shares: 10000},
	}}

	h := InstitutionalHolder{Period: "2026-09-30", Shares: 8505779}
	if got := s.PercentOut(h); got != "0.0787%" {
		t.Errorf("current = %q", got)
	}

	h.Shares = 1
	if got := s.PercentOut(h); got != "<0.0001%" {
		t.Errorf("tiny = %q", got)
	}

	h.Stale, h.Period = true, "2026-06-30"
	if got := s.PercentOut(h); got != "0.0100% est." {
		t.Errorf("stale = %q", got)
	}

	h.AmendmentOverlap = true
	if got := s.PercentOut(h); got != "—" {
		t.Errorf("overlap = %q", got)
	}

	h.Shares, h.AmendmentOverlap = 10001, false
	if s.PercentOut(h) != "—" || !strings.Contains(s.Flags(h), "exceeds") {
		t.Error("position larger than outstanding shares was not flagged")
	}
}

func TestShareFactsFilter(t *testing.T) {
	const gaap = "http://fasb.org/us-gaap/2026"

	fact := parser.Fact{
		Concept:    parser.QName{Namespace: gaap, Local: "CommonStockSharesOutstanding"},
		ContextRef: "issuer", UnitRef: "shares", Value: "15000.0", Decimals: "-3",
	}

	cover := fact
	cover.Concept = parser.QName{Namespace: "http://xbrl.sec.gov/dei/2026", Local: "EntityCommonStockSharesOutstanding"}
	cover.ContextRef = "cover"

	wrong, nilFact, currency, other, issued, fractional := fact, fact, fact, fact, fact, fact
	wrong.ContextRef, nilFact.Nil, currency.UnitRef, other.ContextRef = "foreign", true, "USD", "segment"
	issued.Concept.Local, fractional.Value = "CommonStockSharesIssued", "1.25"

	f := parser.ParsedFiling{
		Metadata: parser.FilingMetadata{CIK: "100", Accession: "file"},
		Instances: []parser.XBRLInstance{{
			Contexts: []parser.FactContext{
				{ID: "issuer", Entity: "100", Instant: "2026-06-30"},
				{ID: "cover", Entity: "100", Instant: "2026-07-15"},
				{ID: "foreign", Entity: "200", Instant: "2026-06-30"},
				{ID: "segment", Entity: "100", Instant: "2026-06-30", Dimensions: []parser.FactDimension{{}}},
			},
			Units: []parser.FactUnit{{ID: "shares", Measures: []parser.QName{{Namespace: "http://www.xbrl.org/2003/instance", Local: "shares"}}}},
			Facts: []parser.Fact{fact, cover, wrong, nilFact, currency, other, issued, fractional},
		}},
	}

	got := shareFacts(&f)
	if len(got) != 2 || got[0].shares != 15000 || got[1].instant != "2026-07-15" {
		t.Fatalf("unexpected share facts: %+v", got)
	}
}
