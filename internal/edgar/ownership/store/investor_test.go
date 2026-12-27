package store

import (
	"path/filepath"
	"testing"
	"wingmans/chopstick/internal/edgar/ownership"
)

func TestInvestorReportSelectsEffectiveFilingsAndKeepsDistinctRows(t *testing.T) {
	t.Parallel()

	store, err := Initialize(t.Context(), filepath.Join(t.TempDir(), "ownership.db"))
	if err != nil {
		t.Fatal(err)
	}

	t.Cleanup(func() { _ = store.Close() })

	stock := position("111111111", "Issuer A")
	shared := stock
	shared.InvestmentDiscretion = "DFND"
	option := stock
	option.PutCall = "Call"
	otherClass := stock
	otherClass.Class = "CL B"
	principal := stock
	principal.AmountType = "PRN"
	original := new13FHR("original", "2026-02-01", "", position("222222222", "Old"))
	superseded := new13FHR("superseded", "2026-02-02", "NEW HOLDINGS", position("333333333", "Old addition"))
	restated := new13FHR("restated", "2026-02-03", "RESTATEMENT", stock, shared, option, otherClass, principal)
	restated.InstitutionalSummary = &ownership.InstitutionalSummary{EntryCount: "5", TotalValue: "500"}
	added := new13FHR("added", "2026-02-04", "NEW HOLDINGS", position("444444444", "Added"))
	added.InstitutionalSummary = &ownership.InstitutionalSummary{EntryCount: "1", TotalValue: "100"}

	for _, filing := range []ownership.Filing{added, superseded, original, restated} {
		if err := store.Save(t.Context(), filing); err != nil {
			t.Fatal(err)
		}
	}

	report, err := store.LoadInvestorReport(t.Context(), "300")
	if err != nil {
		t.Fatal(err)
	}

	if !report.Current.QuantitiesComplete || report.Current.TotalUSD != 600 || len(report.Current.Filings) != 2 ||
		len(report.Positions) != 5 || report.Positions[0].Amount != 20 || report.Positions[0].ValueUSD != 200 {
		t.Fatalf("unexpected effective holdings: %+v", report)
	}

	for _, row := range report.Positions {
		if row.Movement != "Unavailable" || row.Prior != nil {
			t.Fatalf("unexpected change without prior quarter: %+v", row)
		}
	}
}

func TestInvestorValueMismatchRequiresReconciledRestatement(t *testing.T) {
	const period = "2025-12-31"

	s := holderStore(t)
	a, b := position("111111111", "A"), position("222222222", "B")
	b.Value = "200"

	// The errors cancel across filings, but neither filing reconciles.
	base := holderFiling("base", "300", period, a)
	base.InstitutionalSummary.TotalValue = "101"
	added := holderFiling("extra", "300", period, b)
	added.FilingDate, added.FormType, added.AmendmentType = "2026-02-03", "13F-HR/A", "NEW HOLDINGS"
	added.InstitutionalSummary.TotalValue = "199"

	scheduleIssuer(t, s, a.CUSIP, "100", period)
	saveHolderFiling(t, s, base)
	saveHolderFiling(t, s, added)

	check := func(mismatch bool, first string) {
		t.Helper()

		report, err := s.LoadInvestorReport(t.Context(), "300")
		if err != nil || report.Current.ValueMismatch != mismatch || !report.Current.QuantitiesComplete ||
			len(report.Positions) != 2 || report.Positions[0].Issuer != first {
			t.Fatalf("investor valuation: %+v, %v", report, err)
		}

		company, err := s.LoadInstitutionalHolders(t.Context(), "100", period)
		if err != nil || len(company.Securities) != 1 || len(company.Securities[0].Holders) != 1 {
			t.Fatalf("company: %+v, %v", company, err)
		}

		holder := company.Securities[0].Holders[0]
		if holder.Shares != 10 || (holder.ValueUSD == nil) != mismatch || holder.ValueUSD != nil && *holder.ValueUSD != 100 {
			t.Fatalf("holder valuation: %+v", holder)
		}
	}
	check(true, "A")

	restated := holderFiling("revised", "300", period, a, b)
	restated.FilingDate, restated.FormType, restated.AmendmentType = "2026-02-04", "13F-HR/A", "RESTATEMENT"
	restated.InstitutionalSummary.TotalValue = "300"
	saveHolderFiling(t, s, restated)
	check(false, "B")
}

func TestInvestorValueUnitsFollowFilingDate(t *testing.T) {
	const period = "2022-09-30"

	s := holderStore(t)
	base := holderFiling("base", "300", period, position("111111111", "A"))
	base.FilingDate = "2022-11-14"
	added := holderFiling("extra", "300", period, position("222222222", "B"))
	added.FilingDate, added.FormType, added.AmendmentType = "2023-01-03", "13F-HR/A", "NEW HOLDINGS"

	saveHolderFiling(t, s, base)
	saveHolderFiling(t, s, added)

	report, err := s.LoadInvestorReport(t.Context(), "300")
	if err != nil || report.Current.ValueMismatch || report.Current.TotalUSD != 100_100 ||
		len(report.Positions) != 2 || report.Positions[0].ValueUSD != 100_000 || report.Positions[1].ValueUSD != 100 {
		t.Fatalf("mixed filing units: %+v, %v", report, err)
	}
}

func TestInvestorReportWithholdsIncompleteComparisons(t *testing.T) {
	t.Parallel()

	store, err := Initialize(t.Context(), filepath.Join(t.TempDir(), "ownership.db"))
	if err != nil {
		t.Fatal(err)
	}

	t.Cleanup(func() { _ = store.Close() })

	prior := new13FHR("prior", "2025-11-10", "", position("111111111", "Prior"))
	prior.ReportDate = "2025-09-30"
	prior.InstitutionalPositions[0].ReportPeriod = prior.ReportDate
	prior.InstitutionalSummary = &ownership.InstitutionalSummary{EntryCount: "1", TotalValue: "100"}

	if err := store.Save(t.Context(), prior); err != nil {
		t.Fatal(err)
	}

	current := new13FHR("current", "2026-02-10", "", position("222222222", "Current"))
	current.AmendmentType = "NEW HOLDINGS"

	if err := store.Save(t.Context(), current); err != nil {
		t.Fatal(err)
	}

	report, err := store.LoadInvestorReport(t.Context(), "300")
	if err != nil || report.Current.Date != "" || len(report.Positions) != 0 {
		t.Fatalf("orphan amendment became baseline: %+v, %v", report, err)
	}

	current.AmendmentType = ""

	for _, summary := range []ownership.InstitutionalSummary{
		{EntryCount: "1", TotalValue: "100", ConfidentialOmitted: true},
		{EntryCount: "2", TotalValue: "100"},
	} {
		current.InstitutionalSummary = &summary
		if err := store.Save(t.Context(), current); err != nil {
			t.Fatal(err)
		}

		report, err := store.LoadInvestorReport(t.Context(), "300")
		if err != nil || report.Current.QuantitiesComplete || !report.Previous.QuantitiesComplete ||
			len(report.Positions) != 1 || report.Positions[0].Movement != "Unavailable" ||
			len(report.NoLongerReported) != 0 {
			t.Fatalf("incomplete report: %+v, %v", report, err)
		}
	}

	placeholder := position("000000000", "N/A")
	placeholder.Amount, placeholder.Value = "0", "0"
	current = new13FHR("current", "2026-02-10", "", placeholder)

	current.InstitutionalSummary = &ownership.InstitutionalSummary{
		EntryCount: "0", TotalValue: "0", ConfidentialOmitted: true,
	}
	if err := store.Save(t.Context(), current); err != nil {
		t.Fatal(err)
	}

	report, err = store.LoadInvestorReport(t.Context(), "300")
	if err != nil || report.Current.QuantitiesComplete || len(report.Positions) != 0 || len(report.NoLongerReported) != 0 {
		t.Fatalf("confidential placeholder: %+v, %v", report, err)
	}
}

func TestZeroEntryPlaceholderDoesNotEstablishExit(t *testing.T) {
	s := holderStore(t)
	stock := position("M46528101", "Prior issuer")
	scheduleIssuer(t, s, stock.CUSIP, "100", "2026-03-31")
	saveHolderFiling(t, s, holderFiling("prior", "300", "2026-03-31", stock))

	current := holderFiling("current", "300", "2026-06-30")
	current.Diagnostic = "incomplete 13F information table"
	saveHolderFiling(t, s, current)

	report, err := s.LoadInvestorReport(t.Context(), "300")
	if err != nil || report.Current.Date != current.ReportDate || report.Current.QuantitiesComplete ||
		!report.Previous.QuantitiesComplete || len(report.Positions) != 0 || len(report.NoLongerReported) != 0 {
		t.Fatalf("placeholder implied a change: %+v, %v", report, err)
	}

	company, err := s.LoadInstitutionalHolders(t.Context(), "100", current.ReportDate)
	if err != nil || len(company.Securities) != 1 || len(company.Securities[0].Holders) != 1 {
		t.Fatalf("missing prior holder: %+v, %v", company, err)
	}

	security := company.Securities[0]
	if !security.Holders[0].Stale || security.Holders[0].Change != nil || security.Managers != 0 || security.Shares != 0 {
		t.Fatalf("unexpected current holding: %+v", security)
	}

	// Reprocessing a genuinely empty table clears the diagnostic.
	current.Diagnostic = ""
	saveHolderFiling(t, s, current)

	report, err = s.LoadInvestorReport(t.Context(), "300")
	if err != nil || !report.Current.QuantitiesComplete || len(report.NoLongerReported) != 1 {
		t.Fatalf("empty portfolio: %+v, %v", report, err)
	}
}

func TestInvestorReportDoesNotMergeAmbiguousClassLabels(t *testing.T) {
	t.Parallel()

	first := InvestorSecurity{CUSIP: "123456789", Class: "CL A", AmountType: "SH"}
	second := first
	second.Class = "CL B"
	renamed := first
	renamed.Class = "COM"
	before := portfolio{
		first:  {InvestorSecurity: first, Amount: 20},
		second: {InvestorSecurity: second, Amount: 30},
	}
	after := portfolio{renamed: {InvestorSecurity: renamed, Amount: 50}}
	quarter := InvestorQuarter{QuantitiesComplete: true}
	report := InvestorReport{Previous: quarter, Current: quarter}
	report.compare(after, before)

	if len(report.Positions) != 1 || report.Positions[0].Prior != nil || len(report.NoLongerReported) != 2 {
		t.Fatalf("ambiguous class matched: %+v", report)
	}
}

func TestMultipleReportingManagersLeaveNoticeUnresolved(t *testing.T) {
	t.Parallel()

	store, err := Initialize(t.Context(), filepath.Join(t.TempDir(), "ownership.db"))
	if err != nil {
		t.Fatal(err)
	}

	t.Cleanup(func() { _ = store.Close() })

	holdings := new13FHR("holdings", "2026-02-01", "", position("111111111", "Issuer"))
	if err := store.Save(t.Context(), holdings); err != nil {
		t.Fatal(err)
	}

	notice := new13FHR("notice", "2026-02-02", "")
	notice.FormType = "13F-NT"

	notice.Parties = []ownership.Party{
		{Key: "manager", CIK: "301", Role: "manager"},
		{Key: "reporting_manager:1", CIK: "300", Role: "reporting_manager"},
		{Key: "reporting_manager:2", Role: "reporting_manager", Name: "Unidentified"},
	}
	if err := store.Save(t.Context(), notice); err != nil {
		t.Fatal(err)
	}

	report, err := store.LoadInvestorReport(t.Context(), "301")
	if err != nil || report.Notice == nil || report.Current.Date != "" || len(report.Positions) != 0 {
		t.Fatalf("ambiguous notice resolved: %+v, %v", report, err)
	}
}
