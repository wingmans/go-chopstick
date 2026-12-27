package store

import (
	"strings"
	"testing"
	"wingmans/chopstick/internal/edgar/parser"
)

func TestScheduleTitle(t *testing.T) {
	for raw, want := range map[string]string{
		"Common Stock ($0.01 par value)":                   "COMMON STOCK",
		"Common Stock $0.25 par value":                     "COMMON STOCK",
		"Common Stock - par value $.001 per share":         "COMMON STOCK",
		"Common Stock $0.16 2/3 par value per share":       "COMMON STOCK",
		"Ordinary shares ($0.01 par value)":                "ORDINARY SHARES",
		"Class A Common Stock Par Value $.01 Per Share":    "CLASS A COMMON STOCK",
		"Class C Capital Stock, par value $0.01 per share": "CLASS C CAPITAL STOCK",
		"Common Stock, Class B":                            "",
		"Common Stock ($0.01 par value), Class A":          "",
		"Common Stock $0.01 par value Series A":            "COMMON STOCK $0.01 PAR VALUE SERIES A",
		"Common Stock (Class A par value $0.01)":           "COMMON STOCK (CLASS A PAR VALUE $0.01)",
		"Registered Shares":                                "REGISTERED SHARES",
	} {
		if got := scheduleTitle(raw); got != want {
			t.Errorf("scheduleTitle(%q) = %q, want %q", raw, got, want)
		}
	}
}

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
}

func TestClassConflictsAreLocalToHolderAndPeriod(t *testing.T) {
	const current, previous = "2026-09-30", "2026-06-30"

	for _, tc := range []struct {
		title string
		want  []string
	}{
		{"CLASS A COMMON STOCK", []string{"1.0000%", "1.0000%", "—", "2.0000%"}},
		{"COMMON STOCK", []string{"1.0000%", "—", "—", "2.0000%"}},
	} {
		s := HolderSecurity{
			Outstanding: []ShareCount{
				{Period: current, Date: current, Shares: 1000},
				{Period: previous, Date: previous, Shares: 500},
			},
			Holders: []InstitutionalHolder{
				{Period: current, Classes: []string{"COM"}},
				{Period: current, Classes: []string{"CAP STK CL A"}},
				{Period: current, Classes: []string{"CL B NEW"}},
				{Period: previous, Classes: []string{"Class B Common Stock"}, Stale: true},
			},
		}
		for i := range s.Holders {
			s.Holders[i].Shares = 10
			s.Holders[i].Change = new(int64)
		}

		s.flagClassConflicts(s.Outstanding[0], tc.title)
		s.flagClassConflicts(s.Outstanding[1], "COMMON STOCK")

		for i, h := range s.Holders {
			conflict := tc.want[i] == "—"
			if s.PercentOut(h) != tc.want[i] || h.ClassConflict != conflict || (h.Change == nil) != conflict || !s.ClassConflict {
				t.Errorf("%s row %d: %s, %+v", tc.title, i, s.PercentOut(h), h)
			}
		}
	}
}

func TestGenericScheduleDoesNotInvalidateMultiClassComparisons(t *testing.T) {
	const period = "2026-09-30"

	s := HolderSecurity{Holders: []InstitutionalHolder{
		{Period: period, Classes: []string{"CAP STK CL A"}, Change: new(int64)},
		{Period: period, Classes: []string{"CAP STK CL C"}, Change: new(int64)},
	}}
	count := ShareCount{Period: period, Reason: "Ambiguous share class"}
	s.Outstanding = []ShareCount{count}
	s.flagClassConflicts(count, "COMMON STOCK")

	for _, h := range s.Holders {
		if h.ClassConflict || h.Change == nil || s.PercentOut(h) != "—" {
			t.Errorf("ambiguous denominator changed the comparison: %+v", h)
		}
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

func TestEquityComponentShares(t *testing.T) {
	const (
		gaap   = "http://fasb.org/us-gaap/2026"
		period = "2026-09-30"
	)

	dimension := func(axis, member string) parser.FactDimension {
		return parser.FactDimension{
			Axis:   parser.QName{Namespace: gaap, Local: axis},
			Member: &parser.QName{Namespace: gaap, Local: member},
		}
	}

	common := dimension("StatementEquityComponentsAxis", "CommonStockMember")
	classA := dimension("StatementClassOfStockAxis", "CommonClassAMember")
	subsidiary := dimension("LegalEntityAxis", "SubsidiaryMember")
	extension := dimension("StatementEquityComponentsAxis", "CommonStockMember")
	extension.Member.Namespace = "https://issuer.example"

	f := parser.ParsedFiling{
		Metadata: parser.FilingMetadata{CIK: "100", Accession: "quarterly"},
		Instances: []parser.XBRLInstance{{
			Units: []parser.FactUnit{{ID: "shares", Measures: []parser.QName{{Namespace: "http://www.xbrl.org/2003/instance", Local: "shares"}}}},
		}},
	}
	x := &f.Instances[0]
	add := func(id, value string, dimensions ...parser.FactDimension) {
		x.Contexts = append(x.Contexts, parser.FactContext{ID: id, Entity: "100", Instant: period, Dimensions: dimensions})
		x.Facts = append(x.Facts, parser.Fact{
			Concept:    parser.QName{Namespace: gaap, Local: "CommonStockSharesOutstanding"},
			ContextRef: id, UnitRef: "shares", Value: value, Decimals: "0",
		})
	}

	add("issuer", "401900000", common)
	add("subsidiary", "3000", common, subsidiary)
	add("extension", "3000", extension)
	add("preferred", "3000", dimension("StatementEquityComponentsAxis", "PreferredStockMember"))

	facts := shareFacts(&f)

	title := scheduleTitle("Common Stock ($0.01 par value)")
	if len(facts) != 1 || selectShareCount(facts, period, title, 1, nil).Shares != 401900000 {
		t.Fatalf("unexpected issuer facts: %+v", facts)
	}

	named := scheduleTitle("Class A Common Stock par value $.01 per share")
	if c := selectShareCount(facts, period, named, 1, nil); c.Shares != 0 {
		t.Fatalf("generic component used for Class A: %+v", c)
	}

	add("balance", "400000000")

	if c := selectShareCount(shareFacts(&f), period, title, 1, nil); !strings.Contains(c.Reason, "Conflicting") {
		t.Fatalf("ignored conflicting balance: %+v", c)
	}

	// REGN also reports Class A under the common equity component.
	add("breakdown", "1800000", classA, common)

	if c := selectShareCount(shareFacts(&f), period, title, 1, nil); !strings.Contains(c.Reason, "Ambiguous") {
		t.Fatalf("ignored class breakdown: %+v", c)
	}

	if c := selectShareCount(shareFacts(&f), period, named, 1, nil); c.Shares != 0 {
		t.Fatalf("used a multi-axis count for Class A: %+v", c)
	}
}

func TestEquityComponentChecks(t *testing.T) {
	const period = "2026-09-30"

	current := shareFact{"quarterly", period, "CommonStockMember", "-3", 69367000}
	prior := shareFact{"quarterly", "2026-06-30", "CommonStockMember", "-3", 69351000}
	issued := map[string][]shareFact{period: {{shares: 70814894}}}
	treasury := map[string][]shareFact{period: {{shares: 1447918}}}

	// PODD reports the net count rounded to thousands. The prior instant
	// lacks an independent treasury balance and cannot reuse September's.
	got := verifiedComponents([]shareFact{prior, current}, nil, issued, treasury)
	if len(got) != 1 || got[0] != current {
		t.Fatalf("expected the original rounded fact, got %+v", got)
	}

	gross := current
	gross.shares = 70814894

	if got := verifiedComponents([]shareFact{gross}, nil, issued, treasury); len(got) != 0 {
		t.Fatalf("accepted issued shares as outstanding: %+v", got)
	}

	if got := verifiedComponents([]shareFact{current}, nil, nil, treasury); len(got) != 0 {
		t.Fatalf("accepted unverified component with treasury shares: %+v", got)
	}

	// A conflicting series is evidence of a discrepancy on this date.
	// It cannot fill an otherwise missing comparative period.
	cover := shareFact{"quarterly", period, "", "INF", 68000000}

	got = verifiedComponents([]shareFact{prior, current}, []shareFact{cover}, nil, nil)
	if len(got) != 1 || got[0] != current {
		t.Fatalf("expected only the conflicting observation, got %+v", got)
	}
}
