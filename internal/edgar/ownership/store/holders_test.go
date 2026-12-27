package store

import (
	"path/filepath"
	"strconv"
	"testing"
	"wingmans/chopstick/internal/edgar/ownership"
)

func holderStore(t *testing.T) *Store {
	t.Helper()

	s, err := Initialize(t.Context(), filepath.Join(t.TempDir(), "ownership.db"))
	if err != nil {
		t.Fatal(err)
	}

	t.Cleanup(func() { _ = s.Close() })

	return s
}

func saveHolderFiling(t *testing.T, s *Store, f ownership.Filing) {
	t.Helper()

	if err := s.Save(t.Context(), f); err != nil {
		t.Fatal(err)
	}
}

func scheduleIssuer(t *testing.T, s *Store, cusip, issuer, date string) {
	t.Helper()
	saveHolderFiling(t, s, ownership.Filing{
		Accession: cusip + "-" + issuer + "-" + date, FormType: "SCHEDULE 13G", Family: ownership.FamilyBeneficial,
		FilingDate: date, ParserVersion: ownership.ParserVersion,
		Parties:           []ownership.Party{{Key: "issuer", Role: "issuer", CIK: issuer}, {Key: "owner", Role: "owner", CIK: "500"}},
		Securities:        []ownership.Security{{Key: "security", IssuerKey: "issuer", CUSIP: cusip}},
		BeneficialReports: []ownership.BeneficialReport{{Row: 1, IssuerKey: "issuer", OwnerKey: "owner", SecurityKey: "security", CUSIP: cusip}},
	})
}

func holderFiling(id, manager, period string, positions ...ownership.InstitutionalPosition) ownership.Filing {
	f := new13FHR(id, "2026-02-02", "", positions...)
	f.Parties[0].CIK = manager

	f.ReportDate = period
	for i := range f.InstitutionalPositions {
		f.InstitutionalPositions[i].ReportPeriod = period
	}

	f.InstitutionalSummary = &ownership.InstitutionalSummary{
		EntryCount: strconv.Itoa(len(positions)), TotalValue: strconv.Itoa(100 * len(positions)),
	}

	return f
}

func TestInstitutionalHolders(t *testing.T) {
	const (
		now   = "2025-12-31"
		prior = "2025-09-30"
	)

	s := holderStore(t)
	a, b := position("123456789", "Issuer"), position("123456780", "Issuer")
	large := a
	large.Amount = "60"
	put := a
	put.PutCall = "Put"
	debt := a
	debt.AmountType = "PRN"
	shared := a
	shared.OtherManagers = "1,2"

	scheduleIssuer(t, s, a.CUSIP, "100", prior)
	// Class B cannot be attributed to this issuer in the prior quarter.
	scheduleIssuer(t, s, b.CUSIP, "100", now)

	for _, manager := range []string{"201", "202", "203", "204", "205", "206"} {
		saveHolderFiling(t, s, holderFiling("old-"+manager, manager, prior, large, b))
	}

	original := holderFiling("original", "201", now, large)
	original.FilingDate = "2026-01-30"
	restatement := holderFiling("revised", "201", now, a, shared, b, put, debt)
	restatement.FormType, restatement.AmendmentType = "13F-HR/A", "RESTATEMENT"
	restatement.InstitutionalSummary.TotalValue = "1"
	added := holderFiling("extra", "201", now, a)
	added.InstitutionalPositions[0].Amount = "5"
	added.FilingDate, added.FormType, added.AmendmentType = "2026-02-03", "13F-HR/A", "NEW HOLDINGS"
	// A newer complete portfolio omits A. A notice, on the other hand,
	// never adds a second copy of the reporting manager's holdings.
	omitted := holderFiling("omitted", "202", now, b)
	notice := holderFiling("notice", "203", now)
	notice.FormType = "13F-NT"
	notice.Parties = append(notice.Parties, ownership.Party{Key: "delegate", CIK: "201", Role: "reporting_manager"})
	orphan := holderFiling("orphan", "204", now, large)
	orphan.FormType, orphan.AmendmentType = "13F-HR/A", "NEW HOLDINGS"
	partial := holderFiling("partial", "205", now, a)
	partial.ReportKind = "13F COMBINATION REPORT"
	zero := holderFiling("zero", "206", now, a)

	zero.InstitutionalPositions[0].Amount = "0"
	for _, f := range []ownership.Filing{added, original, restatement, omitted, notice, orphan, partial, zero} {
		saveHolderFiling(t, s, f)
	}

	report, err := s.LoadInstitutionalHolders(t.Context(), "100", now)
	if err != nil || len(report.Securities) != 2 || !report.Partial || report.Previous != prior {
		t.Fatalf("report: %+v, %v", report, err)
	}

	classB, classA := report.Securities[0], report.Securities[1]
	if classB.Evidence.CUSIP != b.CUSIP || classB.Managers != 2 || classB.Shares != 20 || len(classB.Holders) != 2 ||
		classB.Holders[0].Change != nil || classB.Holders[1].Change != nil {
		t.Fatalf("class B attribution: %+v", classB)
	}

	if classA.Managers != 2 || classA.Shares != 35 || len(classA.Holders) != 4 {
		t.Fatalf("class A: %+v", classA)
	}

	for i, cik := range []string{"0000000203", "0000000204"} {
		h := classA.Holders[i]
		if !h.Stale || h.CIK != cik || h.Period != prior || h.Change != nil || h.Shares != 60 {
			t.Fatalf("stale: %+v", h)
		}
	}

	current := classA.Holders[2]
	if current.CIK != "0000000201" || current.Shares != 25 || current.ValueUSD != nil || !current.Shared ||
		current.Change == nil || *current.Change != -35 ||
		len(current.Filings) != 2 || current.Filings[0].Accession != "revised" || current.Filings[1].Accession != "extra" {
		t.Fatalf("restatement and addition: %+v", current)
	}

	last := classA.Holders[3]
	if !last.Partial || last.Change != nil || last.ValueUSD == nil || *last.ValueUSD != 100 {
		t.Fatalf("partial: %+v", last)
	}
}

func TestHolderEvidenceAndWarnings(t *testing.T) {
	const period = "2025-12-31"

	s := holderStore(t)
	stock := position("123456789", "Issuer")
	stock.Class = "CAP STK CL A"
	other := stock
	other.Class = "Class C"

	scheduleIssuer(t, s, stock.CUSIP, "100", period)
	scheduleIssuer(t, s, stock.CUSIP, "200", "2026-01-01")
	base := holderFiling("base", "300", period, stock)
	extra := holderFiling("extra", "300", period, other)
	extra.FormType, extra.AmendmentType = "13F-HR/A", "NEW HOLDINGS"

	saveHolderFiling(t, s, base)
	saveHolderFiling(t, s, extra)

	report, err := s.LoadInstitutionalHolders(t.Context(), "100", period)
	if err != nil || len(report.Securities) != 1 {
		t.Fatalf("dated evidence: %+v, %v", report, err)
	}

	sec := report.Securities[0]
	if sec.Shares != 20 || sec.Managers != 1 || !sec.ClassConflict || !sec.Holders[0].AmendmentOverlap || sec.Holders[0].Change != nil {
		t.Fatalf("flagged rows must stay visible: %+v", sec)
	}

	report, err = s.LoadInstitutionalHolders(t.Context(), "100", "2026-03-31")
	if err != nil || len(report.Securities) != 0 || len(report.Ambiguous) != 1 || report.Ambiguous[0] != stock.CUSIP {
		t.Fatalf("conflicting evidence: %+v, %v", report, err)
	}

	if _, err := s.LoadInstitutionalHolders(t.Context(), "100", "2026-03-30"); err == nil {
		t.Fatal("accepted non-quarter-end")
	}
}

func TestHolderChecksAcrossCompanies(t *testing.T) {
	const now, prior = "2025-12-31", "2025-09-30"

	s := holderStore(t)
	a, b := position("111111111", "A"), position("222222222", "B")
	scheduleIssuer(t, s, a.CUSIP, "100", prior)
	scheduleIssuer(t, s, b.CUSIP, "101", prior)

	old := holderFiling("old", "300", prior, a, b)
	old.InstitutionalSummary.TotalValue = "201"
	current := holderFiling("current", "300", now, a)
	current.ReportKind = "13F COMBINATION REPORT"

	saveHolderFiling(t, s, old)
	saveHolderFiling(t, s, current)

	load := func(cik string) InstitutionalHolder {
		t.Helper()

		r, err := s.LoadInstitutionalHolders(t.Context(), cik, now)
		if err != nil || len(r.Securities) != 1 || len(r.Securities[0].Holders) != 1 {
			t.Fatalf("report for %s: %+v, %v", cik, r, err)
		}

		return r.Securities[0].Holders[0]
	}

	// A only needs the prior quantity. B must validate the entire old
	// filing before displaying a stale position, including A's value.
	if h := load("100"); h.Stale || !h.Partial || h.ValueUSD == nil || h.Change != nil {
		t.Fatalf("current A: %+v", h)
	}

	if h := load("101"); !h.Stale || h.ValueUSD != nil {
		t.Fatalf("stale B: %+v", h)
	}

	// Reprocessing can change an unrelated line without changing the
	// accession, row count or filed summary.
	old.InstitutionalPositions[0].Value = "101"
	saveHolderFiling(t, s, old)

	for range 2 {
		if h := load("101"); !h.Stale || h.ValueUSD == nil || *h.ValueUSD != 100 {
			t.Fatalf("corrected B: %+v", h)
		}
	}
}

func TestHolderComparisonRequiresCompletePriorRows(t *testing.T) {
	const now, prior = "2025-12-31", "2025-09-30"

	s := holderStore(t)
	a := position("111111111", "A")
	scheduleIssuer(t, s, a.CUSIP, "100", prior)
	old := holderFiling("old", "300", prior, a)
	old.InstitutionalSummary.EntryCount = "2"
	saveHolderFiling(t, s, old)
	saveHolderFiling(t, s, holderFiling("current", "300", now, a))

	r, err := s.LoadInstitutionalHolders(t.Context(), "100", now)
	if err != nil || len(r.Securities) != 1 || len(r.Securities[0].Holders) != 1 || r.Securities[0].Holders[0].Change != nil {
		t.Fatalf("comparison with missing prior row: %+v, %v", r, err)
	}
}
