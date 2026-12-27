package store

import (
	"errors"
	"os"
	"reflect"
	"slices"
	"testing"
	"wingmans/chopstick/internal/edgar/ownership"
)

func TestPortfolioReplayAndPeerRemoval(t *testing.T) {
	t.Parallel()
	ctx := t.Context()
	filings := []ownership.Filing{
		unitFiling("subject", "300", 100_000), unitFiling("peer1", "301", 100),
		unitFiling("peer2", "302", 100), unitFiling("peer3", "303", 100),
	}

	var want InvestorReport

	for iteration := range 2 {
		s := holderStore(t)
		scheduleIssuer(t, s, "111111111", "100", unitPeriod)

		for _, f := range filings {
			saveHolderFiling(t, s, f)
		}

		get := func() InvestorReport {
			t.Helper()

			r, err := s.LoadInvestorReport(ctx, "300")
			if err != nil {
				t.Fatal(err)
			}

			return r
		}

		got := get()
		if !got.Current.ScaleHigh || !got.Current.ValuesWithheld() || got.Current.EstimatedUSD || got.Current.ScaleMatches != 5 {
			t.Fatalf("reverse scale: %+v", got.Current)
		}

		checks, err := s.FilingChecks(ctx, "300", unitPeriod, true)
		if err != nil || len(checks) != 1 || len(checks[0].Evidence) != 5 {
			t.Fatalf("scale evidence: %+v %v", checks, err)
		}

		e := checks[0].Evidence[0]
		if e.Comparison != "high" || e.Median != 10 || len(e.Peers) != 3 || e.Price != 10_000 || e.ValueUSD != 100_000 {
			t.Fatalf("peer evidence: %+v", e)
		}

		if iteration == 0 {
			want = got
		} else if !reflect.DeepEqual(got, want) {
			t.Fatalf("replay order changed report: %+v", got)
		}

		company, err := s.LoadInstitutionalHolders(ctx, "100", unitPeriod)
		if err != nil || len(company.Securities) != 1 || len(company.Securities[0].Holders) != 4 {
			t.Fatalf("holder report %+v %v", company, err)
		}

		found := false

		for _, h := range company.Securities[0].Holders {
			if h.CIK == "0000000300" {
				found = h.ScaleHigh && h.ValueUSD == nil && h.Shares == 10
			}
		}

		if !found {
			t.Fatal("company failed to withhold reverse error")
		}

		// Fail after detaching the old portfolio. No stale eligibility or
		// half-written selection may escape the transaction.
		invalid := unitFiling("peer3", "303", 100)

		invalid.InstitutionalPositions[0].Value = "invalid"
		if err := s.Save(ctx, invalid); err == nil || !reflect.DeepEqual(got, get()) {
			t.Fatalf("rollback: %v", err)
		}

		err = s.RecordOutcome(ctx, Outcome{
			Accession: "peer3", Family: ownership.FamilyInstitutional, FormType: "13F-HR",
			ReportDate: unitPeriod, Status: "failed",
		})
		if err != nil {
			t.Fatal(err)
		}

		if get().Current.ScaleSuspect {
			t.Fatal("failed peer still counted")
		}

		if _, err := s.LoadInvestorReport(ctx, "303"); !errors.Is(err, os.ErrNotExist) {
			t.Fatalf("failed portfolio visible: %v", err)
		}

		saveHolderFiling(t, s, unitFiling("peer3", "303", 100))

		if !reflect.DeepEqual(got, get()) {
			t.Fatal("retry failed to restore previous result")
		}

		saveHolderFiling(t, s, unitFiling("peer3", "304", 100_000))

		if get().Current.ScaleSuspect {
			t.Fatal("old manager retained after accession moved")
		}

		slices.Reverse(filings)
	}
}

func TestPortfolioQualityAndReconciliation(t *testing.T) {
	t.Parallel()
	s := holderStore(t)
	ctx := t.Context()
	base := unitFiling("original", "300", 100)
	base.AcceptedAt = "20260202110000"
	base.InstitutionalSummary.TotalValue = "501"
	saveHolderFiling(t, s, base)

	revised := unitFiling("revised", "300", 100)
	revised.AcceptedAt = "20260202100000"
	revised.FormType, revised.AmendmentType = "13F-HR/A", "RESTATEMENT"
	saveHolderFiling(t, s, revised)

	checks, err := s.FilingChecks(ctx, "300", unitPeriod, true)
	if err != nil || len(checks) != 2 || checks[0].ResolvedBy != "revised" || checks[0].Difference() != "-1" ||
		checks[0].State != "superseded" || !slices.Contains(checks[1].Issues, "order") || len(checks[1].Evidence) != 5 {
		t.Fatalf("restatement: %+v %v", checks, err)
	}

	revised.InstitutionalSummary = nil
	saveHolderFiling(t, s, revised)

	r, err := s.LoadInvestorReport(ctx, "300")
	if err != nil || r.Current.QuantitiesComplete || !r.Current.ValuesWithheld() || len(r.Positions) != 5 {
		t.Fatalf("missing summary: %+v %v", r, err)
	}

	checks, err = s.FilingChecks(ctx, "300", unitPeriod, false)
	if err != nil || len(checks) != 2 || checks[0].ResolvedBy != "" || !slices.Contains(checks[1].Issues, "gap") {
		t.Fatalf("missing summary %+v %v", checks, err)
	}

	if _, err := s.FilingChecks(ctx, "", "2026-06-12", false); !errors.Is(err, ErrQuarterEnd) {
		t.Fatalf("invalid quarter: %v", err)
	}
}

func TestPortfolioExcludesNamedZeroEntryLine(t *testing.T) {
	s := holderStore(t)
	row := position("037833100", "Apple")
	row.Value, row.Amount = "0", "0"
	f := holderFiling("empty", "300", unitPeriod, row)
	f.InstitutionalSummary = &ownership.InstitutionalSummary{EntryCount: "0", TotalValue: "0"}
	saveHolderFiling(t, s, f)

	r, err := s.LoadInvestorReport(t.Context(), "300")
	if err != nil || r.Current.QuantitiesComplete || len(r.Positions) != 0 {
		t.Fatalf("placeholder %+v %v", r, err)
	}

	n, err := s.RowCount(t.Context(), "institutional_positions")
	if err != nil || n != 1 {
		t.Fatal("original placeholder lost")
	}

	f.InstitutionalSummary.EntryCount = "1"
	saveHolderFiling(t, s, f)

	r, err = s.LoadInvestorReport(t.Context(), "300")
	if err != nil || !r.Current.QuantitiesComplete || len(r.Positions) != 1 {
		t.Fatalf("explicit zero %+v %v", r, err)
	}
}

func TestNoticeQualityUsesSameQuarterHoldings(t *testing.T) {
	t.Parallel()
	s := holderStore(t)
	notice := holderFiling("notice", "301", unitPeriod)
	notice.FormType = "13F-NT"
	notice.Parties = append(notice.Parties, ownership.Party{Key: "reporting_manager:1", CIK: "300", Role: "reporting_manager"})
	saveHolderFiling(t, s, notice)
	saveHolderFiling(t, s, holderFiling("prior", "300", "2025-09-30"))

	check := func(accession string) {
		t.Helper()

		rows, err := s.FilingChecks(t.Context(), "301", unitPeriod, false)
		if err != nil || len(rows) != 1 || rows[0].ReportingAccession != accession ||
			!slices.Contains(rows[0].Issues, "disclosure") || slices.Contains(rows[0].Issues, "gap") != (accession == "") {
			t.Fatalf("notice evidence %+v, %v", rows, err)
		}
	}

	check("")
	saveHolderFiling(t, s, unitFiling("holdings", "300", 100))
	check("holdings")
}
