package store

import (
	"math"
	"strings"
	"testing"
)

func TestInvestorSplitComparison(t *testing.T) {
	const date = "2026-09-30"

	forward := InvestorAction{Symbol: "ACME", Date: date, Numerator: 10, Denominator: 1}
	reverse := InvestorAction{Symbol: "ACME", Date: "2026-07-01", Numerator: 1, Denominator: 5}

	for _, tt := range []struct {
		name          string
		prior, amount int64
		actions       []InvestorAction
		want          string
		baseline      int64
	}{
		{"hidden reduction", 100000, 800000, []InvestorAction{forward}, "Reduced", 1000000},
		{"split alone", 100, 1000, []InvestorAction{forward}, "Unchanged", 1000},
		{"reverse split", 100, 22, []InvestorAction{reverse}, "Increased", 20},
		{"two splits", 100, 200, []InvestorAction{reverse, forward}, "Unchanged", 200},
		{"fractional", 101, 20, []InvestorAction{reverse}, "Unresolved", 0},
		{"duplicate", 10, 100, []InvestorAction{forward, forward}, "Unresolved", 0},
		{"overflow", math.MaxInt64, 100, []InvestorAction{forward}, "Unresolved", 0},
		{"invalid", 10, 100, []InvestorAction{{Date: date, Numerator: 10}}, "Unresolved", 0},
		{"merger", 10, 100, []InvestorAction{forward, {Date: date, Review: "Merger"}}, "Unresolved", 0},
	} {
		t.Run(tt.name, func(t *testing.T) {
			p := InvestorPosition{Prior: &tt.prior, Amount: tt.amount, splitEligible: true}
			p.applyActions(tt.actions, "2026-06-30", date)

			if p.Movement != tt.want || p.ActionNote == "" {
				t.Fatalf("unexpected comparison: %+v", p)
			}

			if tt.want == "Unresolved" {
				if p.Change() != nil || p.AdjustedPrior != nil {
					t.Errorf("unsafe comparison: %+v", p)
				}

				return
			}

			if p.AdjustedPrior == nil || *p.AdjustedPrior != tt.baseline || p.Change() == nil || *p.Change() != tt.amount-tt.baseline {
				t.Errorf("unexpected adjusted quantity: %+v", p)
			}
		})
	}
}

func TestInvestorActionEvidence(t *testing.T) {
	const (
		old = "2025-09-30"
		now = "2025-12-31"
	)

	s := holderStore(t)
	a := position("111111111", "A")
	b := position("222222222", "B")
	c := position("333333333", "C")
	d := position("444444444", "D")
	e := position("555555555", "E")
	next := e
	next.CUSIP = "555555777"

	option := a
	option.PutCall = "Call"
	debt := a
	debt.AmountType = "PRN"
	saveHolderFiling(t, s, holderFiling("old", "300", old, a, b, c, d, e, option, debt))
	saveHolderFiling(t, s, holderFiling("now", "300", now, a, b, c, d, next, option, debt))

	scheduleIssuer(t, s, a.CUSIP, "100", old)
	scheduleIssuer(t, s, a.CUSIP, "999", "2026-01-01")
	scheduleIssuer(t, s, b.CUSIP, "101", now)
	scheduleIssuer(t, s, c.CUSIP, "102", old)
	scheduleIssuer(t, s, c.CUSIP, "103", now)
	scheduleIssuer(t, s, d.CUSIP, "104", old)
	scheduleIssuer(t, s, "444444555", "104", old)

	r, err := s.LoadInvestorReport(t.Context(), "300")
	if err != nil {
		t.Fatal(err)
	}

	split := InvestorAction{Symbol: "A", Date: now, Numerator: 2, Denominator: 1}
	r.ApplyActions(map[string][]InvestorAction{
		"0000000100": {split}, "0000000101": {split}, "0000000104": {split},
	})

	if len(r.Positions) != 7 || len(r.NoLongerReported) != 1 ||
		!strings.Contains(r.NoLongerReported[0].ActionNote, "identifier") {
		t.Fatalf("unexpected portfolio: %+v", r)
	}

	for _, p := range r.Positions {
		switch {
		case p.PutCall != "" || p.AmountType != "SH":
			if p.AdjustedPrior != nil || p.Movement != "Unchanged" {
				t.Errorf("adjusted derivative or principal: %+v", p)
			}
		case p.CUSIP == a.CUSIP:
			if p.Prior == nil || *p.Prior != 10 || p.Amount != 10 || p.ValueUSD != 100 ||
				p.AdjustedPrior == nil || *p.AdjustedPrior != 20 || p.Movement != "Reduced" {
				t.Errorf("incorrect comparison: %+v", p)
			}
		default:
			if p.Movement != "Unresolved" || p.Change() != nil {
				t.Errorf("unsafe comparison: %+v", p)
			}
		}
	}
}
