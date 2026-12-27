package store

import (
	"strconv"
	"strings"
	"testing"
	"wingmans/chopstick/internal/edgar/ownership"
)

const unitPeriod = "2025-12-31"

func unitFiling(id, manager string, value int) ownership.Filing {
	rows := make([]ownership.InstitutionalPosition, 0, 5)

	for _, cusip := range []string{"111111111", "222222222", "333333333", "444444444", "555555555"} {
		row := position(cusip, "Issuer")
		row.Value = strconv.Itoa(value)
		rows = append(rows, row)
	}

	f := holderFiling(id, manager, unitPeriod, rows...)
	f.InstitutionalSummary.TotalValue = strconv.Itoa(len(rows) * value)

	return f
}

func TestUnitEvidence(t *testing.T) {
	s := holderStore(t)
	base := unitFiling("base", "300", 100)
	saveHolderFiling(t, s, base)
	scheduleIssuer(t, s, "111111111", "100", unitPeriod)

	check := func(suspect, estimated, withheld bool) {
		t.Helper()

		r, err := s.LoadInvestorReport(t.Context(), "300")
		if err != nil || r.Current.ScaleSuspect != suspect || r.Current.EstimatedUSD != estimated || r.Current.ValuesWithheld() != withheld {
			t.Fatalf("quarter: %+v, %v", r.Current, err)
		}

		report, err := s.LoadInstitutionalHolders(t.Context(), "100", unitPeriod)
		if err != nil || len(report.Securities) != 1 {
			t.Fatalf("company: %+v, %v", report, err)
		}

		security := report.Securities[0]
		for _, h := range security.Holders {
			if h.CIK != "0000000300" {
				continue
			}

			if h.EstimatedUSD != estimated || (h.ValueUSD == nil) != withheld || h.Shares != 10 {
				t.Fatalf("holder: %+v", h)
			}

			if estimated && (*h.ValueUSD != 100_000 || !strings.Contains(security.Flags(h), "estimated USD") ||
				r.Current.TotalUSD != 500_000 || r.Positions[0].ValueUSD != 100_000) {
				t.Fatalf("wrong estimate: %+v, %+v", h, r.Current)
			}

			return
		}

		t.Fatal("missing manager")
	}

	for _, id := range []string{"301", "302"} {
		saveHolderFiling(t, s, unitFiling(id, id, 100_000))
	}
	// A third vote cannot come from another line, a different quarter,
	// an option, debt, an unreconciled filing or the subject itself.
	broken := unitFiling("broken", "303", 100_000)
	broken.InstitutionalSummary.TotalValue = "500001"
	saveHolderFiling(t, s, broken)

	other := unitFiling("other", "304", 100_000)

	other.ReportDate = "2025-09-30"
	for i := range other.InstitutionalPositions {
		other.InstitutionalPositions[i].ReportPeriod = other.ReportDate
	}

	saveHolderFiling(t, s, other)

	options := unitFiling("options", "305", 100_000)
	options.InstitutionalPositions[0].PutCall = "Call"
	options.InstitutionalPositions[1].AmountType = "PRN"
	saveHolderFiling(t, s, options)
	check(false, false, false)

	corrected := unitFiling("restated", "303", 100_000)
	corrected.FormType, corrected.AmendmentType, corrected.FilingDate = "13F-HR/A", "RESTATEMENT", "2026-02-04"
	saveHolderFiling(t, s, corrected)
	check(true, true, false)

	// A one-unit mismatch still blocks the estimate.
	base.InstitutionalSummary.TotalValue = "501"
	saveHolderFiling(t, s, base)
	check(true, false, true)

	// A same-scale restatement replaces the old reference. The fourth
	// manager has only three eligible securities.
	revised := unitFiling("later", "303", 100)
	revised.FormType, revised.AmendmentType, revised.FilingDate = "13F-HR/A", "RESTATEMENT", "2026-02-05"
	saveHolderFiling(t, s, revised)
	check(false, false, true)
}

func TestConflictingScaleWithholdsValues(t *testing.T) {
	s := holderStore(t)

	for _, id := range []string{"300", "301", "302", "303"} {
		f := unitFiling(id, id, 100_000)
		if id == "300" {
			f = unitFiling(id, id, 100)
		}

		last := position("666666666", "Another issuer")
		last.Value = "100000"
		rows := f.InstitutionalPositions
		rows = append(rows, last)
		f = holderFiling(id, id, unitPeriod, rows...)

		f.InstitutionalSummary.TotalValue = "600000"
		if id == "300" {
			f.InstitutionalSummary.TotalValue = "100500"
		}

		saveHolderFiling(t, s, f)
	}

	r, err := s.LoadInvestorReport(t.Context(), "300")
	if err != nil || !r.Current.ScaleSuspect || r.Current.EstimatedUSD || !r.Current.ValuesWithheld() ||
		r.Current.ScaleMatches != 5 || r.Current.ScaleComparisons != 6 {
		t.Fatalf("mixed values: %+v, %v", r.Current, err)
	}
}
