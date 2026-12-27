package store

import (
	"maps"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"testing"
	"wingmans/chopstick/internal/edgar/ownership"
)

// TestCompanyOwnershipSample is an opt-in, read-only check against the retained
// two-quarter sample. Counts grow as more managers arrive, so compare each
// manager with the original submissions instead of freezing market totals.
func TestCompanyOwnershipSample(t *testing.T) {
	root := os.Getenv("CHOP_OWNERSHIP_SAMPLE")
	if root == "" {
		t.Skip("set CHOP_OWNERSHIP_SAMPLE to the data directory containing the cached filings and ownership.db")
	}

	ctx := t.Context()

	db, err := OpenReadOnly(ctx, filepath.Join(root, "ownership.db"))
	if err != nil {
		t.Fatal(err)
	}

	t.Cleanup(func() { _ = db.Close() })

	// Check historical issuer links for both Alphabet classes without using
	// the December Register snapshot.
	issuers := map[string]string{
		"037833100": "0000320193", "594918104": "0000789019", "023135106": "0001018724",
		"02079K305": "0001652044", "02079K107": "0001652044",
	}

	for _, period := range []string{"2026-06-30", "2026-09-30"} {
		checkSampleIssuers(t, db, issuers, period)
		checkSampleQuarter(t, db, root, issuers, period)
	}
}

func checkSampleQuarter(t *testing.T, db *Store, root string, issuers map[string]string, period string) {
	t.Helper()
	ctx := t.Context()

	managers, err := db.db.QueryContext(ctx, `
			SELECT DISTINCT fp.party_id FROM filing_parties fp JOIN filings f USING (accession)
			WHERE fp.role = 'manager' AND f.form_family = 'institutional'
			  AND f.status = 'processed' AND f.report_date = ?`, period)
	if err != nil {
		t.Fatal(err)
	}

	defer func() { _ = managers.Close() }()

	// Guard against a plausible-looking total calculated from the wrong
	// accessions, merged classes or options counted as ordinary shares.
	expected := map[string]map[string]int64{
		"cik:0001067983": {"02079K107": 27_188_433, "02079K305": 78_791_167, "037833100": 227_917_808},
	}
	if period == "2026-06-30" {
		// CalSTRS restated June again on November 13 (0001081019-26-000022).
		expected["cik:0001081019"] = map[string]int64{"037833100": 22_338_787}
		expected["cik:0002026053"] = map[string]int64{"594918104": 6_206_730}
	} else {
		expected["cik:0001536411"] = map[string]int64{"023135106": 772_600}
		expected["cik:0002026053"] = map[string]int64{"594918104": 4_064_779}
	}

	counts := make(map[string]int)
	totals := make(map[string]int64)

	var (
		peers                          unitPeers
		suspected, estimates, rounding int
	)

	for managers.Next() {
		var manager string
		if err := managers.Scan(&manager); err != nil {
			t.Fatal(err)
		}

		filings, err := db.queries.ListInvestorFilings(ctx, manager)
		if err != nil {
			t.Fatal(err)
		}

		selected := quarterFilings(filings, period)
		if len(selected) == 0 {
			continue
		}

		quarter, positions, err := readQuarter(ctx, db.queries, selected, &peers)
		if err != nil {
			t.Fatal(err)
		}

		if quarter.ScaleSuspect {
			suspected++
		}

		if quarter.EstimatedUSD {
			estimates++
		}

		if quarter.PossibleRounding {
			rounding++
		}

		got := make(map[string]int64)

		for key, position := range positions {
			if issuers[key.CUSIP] != "" && key.AmountType == "SH" && key.PutCall == "" {
				got[key.CUSIP] += position.Amount
			}
		}

		want := sampleShares(t, root, issuers, quarter)
		if !maps.Equal(got, want) {
			t.Fatalf("%s %s stored shares %v, source shares %v", manager, period, got, want)
		}

		for cusip, shares := range expected[manager] {
			if got[cusip] != shares {
				t.Errorf("%s %s %s got %d shares, expected %d", manager, period, cusip, got[cusip], shares)
			}
		}

		delete(expected, manager)

		for cusip, shares := range got {
			if shares > 0 {
				counts[cusip]++
				totals[cusip] += shares
			}
		}
	}

	if err := managers.Err(); err != nil {
		t.Fatal(err)
	}

	if len(expected) > 0 {
		t.Fatalf("%s missing sample managers: %v", period, expected)
	}

	t.Logf("%s suspected scale errors=%d including estimates=%d, possible rounding=%d", period, suspected, estimates, rounding)

	reports := make(map[string]HolderReport)
	for _, issuer := range issuers {
		if _, ok := reports[issuer]; ok {
			continue
		}

		report, err := db.LoadInstitutionalHolders(ctx, issuer, period)
		if err != nil {
			t.Fatal(err)
		}

		reports[issuer] = report
	}

	for _, cusip := range slices.Sorted(maps.Keys(issuers)) {
		if counts[cusip] == 0 {
			t.Fatalf("%s %s missing sample holdings", period, cusip)
		}

		report := reports[issuers[cusip]]

		i := slices.IndexFunc(report.Securities, func(s HolderSecurity) bool { return s.Evidence.CUSIP == cusip })
		if i < 0 || report.Securities[i].Managers != counts[cusip] || report.Securities[i].Shares != totals[cusip] {
			t.Fatalf("%s %s holder report disagrees with %d managers and %d reported shares", period, cusip, counts[cusip], totals[cusip])
		}

		t.Logf("%s %s managers=%d reported shares=%d", period, cusip, counts[cusip], totals[cusip])
	}
}

func checkSampleIssuers(t *testing.T, db *Store, issuers map[string]string, period string) {
	t.Helper()

	rows, err := db.MappingEvidence(t.Context(), period)
	if err != nil {
		t.Fatal(err)
	}

	seen := make(map[string]string)

	for _, row := range rows {
		if issuers[row.CUSIP] == "" || row.CIK == "" {
			continue
		}

		if row.FilingDate == "" || row.FilingDate > period || row.CIK != issuers[row.CUSIP] {
			t.Fatalf("%s conflicting or undated issuer evidence: %+v", period, row)
		}

		seen[row.CUSIP] = row.CIK
	}

	if !maps.Equal(issuers, seen) {
		t.Fatalf("%s incomplete Schedule 13D/G evidence: %v", period, seen)
	}
}

func sampleShares(t *testing.T, root string, issuers map[string]string, quarter InvestorQuarter) map[string]int64 {
	t.Helper()

	shares := make(map[string]int64)

	for _, source := range quarter.Filings {
		filing, err := ownership.Parse(t.Context(), filepath.Join(root, "cache", "filings", source.Accession+".txt"))
		if err != nil {
			t.Fatal(err)
		}

		if filing.Accession != source.Accession || filing.ReportDate != quarter.Date || filing.FilingDate != source.FilingDate {
			t.Fatalf("source does not match selected filing: %+v", source)
		}

		for _, row := range filing.InstitutionalPositions {
			if issuers[row.CUSIP] == "" || row.AmountType != "SH" || row.PutCall != "" {
				continue
			}

			amount, err := strconv.ParseInt(row.Amount, 10, 64)
			if err != nil {
				t.Fatal(err)
			}

			shares[row.CUSIP] += amount
		}
	}

	return shares
}
