package site

import (
	"maps"
	"net/http"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
	"wingmans/chopstick/internal/edgar/ownership"

	ownershipstore "wingmans/chopstick/internal/edgar/ownership/store"
)

func investorFixtures(t *testing.T, manager string) (*ownershipstore.Store, *Server) {
	t.Helper()

	root := t.TempDir()

	cache := filepath.Join(root, "cache", "filings")
	if err := os.CopyFS(cache, os.DirFS(filepath.Join("testdata", manager))); err != nil {
		t.Fatal(err)
	}

	database := filepath.Join(root, "ownership.db")

	store, err := ownershipstore.Initialize(t.Context(), database)
	if err != nil {
		t.Fatal(err)
	}

	t.Cleanup(func() { _ = store.Close() })

	initializeAnalysis(t, root)

	server := openFixtureServer(t, Config{
		DataDir: root, ParsedDir: filepath.Join(root, "parsed"), OwnershipDB: database,
	})

	return store, server
}

func loadInvestorFiling(t *testing.T, store *ownershipstore.Store, manager, accession string) ownership.Filing {
	t.Helper()

	filing, err := ownership.Parse(t.Context(), filepath.Join("testdata", manager, accession+".txt"))
	if err != nil {
		t.Fatal(err)
	}

	if err := store.Save(t.Context(), filing); err != nil {
		t.Fatal(err)
	}

	return filing
}

func TestPershingInvestorReport(t *testing.T) {
	t.Parallel()

	store, server := investorFixtures(t, "pershing")

	// Import the notice first, then load the reporting manager's disclosures.
	for _, suffix := range []string{"005462", "003790", "005426", "005427"} {
		loadInvestorFiling(t, store, "pershing", "0001172661-26-"+suffix)

		if suffix != "005427" {
			report, err := store.LoadInvestorReport(t.Context(), "1336528")
			if err != nil || report.Notice == nil || report.Current.Date != "" {
				t.Fatalf("notice matched without same-quarter report: %+v, %v", report, err)
			}
		}
	}

	report, err := store.LoadInvestorReport(t.Context(), "2026053")
	if err != nil {
		t.Fatal(err)
	}

	if report.Current.TotalUSD != 30_796_550_126 || report.Previous.TotalUSD != 25_521_452_281 ||
		len(report.Positions) != 16 || len(report.Previous.Filings) != 2 {
		t.Fatalf("unexpected portfolio: %+v", report)
	}

	counts := make(map[string]int)
	for i, p := range report.Positions {
		counts[p.Movement]++
		if i > 0 && report.Positions[i-1].ValueUSD < p.ValueUSD {
			t.Errorf("out of order: %s", p.Issuer)
		}

		if p.CUSIP == "44267T102" && (p.Amount != 27_852_064 || p.ValueUSD != 2_050_468_952 ||
			p.Movement != "Unchanged" || len(p.Accessions) != 1) {
			t.Errorf("Howard Hughes: %+v", p)
		}
	}

	if !maps.Equal(counts, map[string]int{"New": 2, "Increased": 1, "Reduced": 8, "Unchanged": 5}) ||
		len(report.NoLongerReported) != 1 || report.NoLongerReported[0].CUSIP != "42806J700" {
		t.Fatalf("movements: %v, no longer reported: %+v", counts, report.NoLongerReported)
	}

	viaNotice, err := store.LoadInvestorReport(t.Context(), "1336528")
	if err != nil || viaNotice.Notice == nil || viaNotice.Manager.CIK != "0002026053" ||
		!reflect.DeepEqual(viaNotice.Positions, report.Positions) {
		t.Fatalf("notice resolution: %+v, %v", viaNotice, err)
	}

	requireResponse(t, requestServer(t, server, "/ownership?q=pershing"),
		`href="/ownership/investors/0002026053"`, `href="/ownership/investors/0001336528"`)
	requireResponse(t, requestServer(t, server, "/ownership/investors/1336528"),
		"13F-NT", "30,796,550,126", "25,521,452,281", "33.48%", "27,852,064",
		"Reported USD assumes the filer used the required units.",
		"2,050,468,952", "-58,078", "-57,921", "No longer reported", "HERTZ",
		"NEW HOLDINGS", "2026-08-14", "2026-11-16",
		`href="/viewer/0002026053/0001172661-26-005426/"`)
	requireResponse(t, requestServer(t, server, "/viewer/0002026053/0001172661-26-005426/"), "infotable.xml")

	for _, cik := range []string{"bad", "999"} {
		if got := requestServer(t, server, "/ownership/investors/"+cik).Code; got != http.StatusNotFound {
			t.Errorf("%s status = %d", cik, got)
		}
	}
}

func TestBerkshireInvestorReport(t *testing.T) {
	t.Parallel()

	store, server := investorFixtures(t, "berkshire")
	for _, accession := range []string{"0001193125-26-463399", "0001193125-26-352200"} {
		filing := loadInvestorFiling(t, store, "berkshire", accession)
		if len(filing.InstitutionalPositions) != 89 || len(filing.InstitutionalNotices) != 14 {
			t.Fatalf("%s: expected 89 rows and 14 included managers", accession)
		}
	}

	report, err := store.LoadInvestorReport(t.Context(), "1067983")
	if err != nil {
		t.Fatal(err)
	}

	if report.Notice != nil || len(report.Positions) != 30 || len(report.NoLongerReported) != 0 ||
		report.Current.TotalUSD != 304_196_581_325 || report.Previous.TotalUSD != 299_253_556_246 {
		t.Fatalf("Berkshire quarters: %+v, %+v", report.Current, report.Previous)
	}

	apple := report.Positions[0]
	if apple.CUSIP != "037833100" || apple.Amount != 227_917_808 || apple.ValueUSD != 75_901_188_420 ||
		apple.Movement != "Unchanged" || len(apple.Accessions) != 1 {
		t.Fatalf("12 Apple rows: %+v", apple)
	}

	counts := make(map[string]int)
	for _, p := range report.Positions {
		counts[p.Movement]++
	}

	if !maps.Equal(counts, map[string]int{"New": 1, "Increased": 4, "Reduced": 6, "Unchanged": 19}) {
		t.Fatalf("Berkshire movements: %v", counts)
	}

	page := requestServer(t, server, "/ownership/investors/1067983")
	requireResponse(t, page, "304,196,581,325", "299,253,556,246", "227,917,808", "75,901,188,420", "BENDING SPOONS")

	if strings.Count(page.Body.String(), "APPLE INC") != 1 {
		t.Error("expected one consolidated Apple position")
	}
}

func TestDuquesneInvestorReport(t *testing.T) {
	t.Parallel()

	store, server := investorFixtures(t, "duquesne")
	june := loadInvestorFiling(t, store, "duquesne", "0001536411-26-000006")
	september := loadInvestorFiling(t, store, "duquesne", "0001536411-26-000011")

	if len(june.InstitutionalPositions) != 95 || len(september.InstitutionalPositions) != 65 ||
		june.InstitutionalSummary.TotalValue != "5210860" || september.InstitutionalSummary.TotalValue != "4470866" {
		t.Fatal("unexpected Duquesne filing summaries")
	}

	report, err := store.LoadInvestorReport(t.Context(), "1536411")
	if err != nil {
		t.Fatal(err)
	}

	if !report.Current.ValueMismatch || !report.Previous.ValueMismatch ||
		report.Current.TotalUSD != 4_470_867 || report.Previous.TotalUSD != 5_210_856 {
		t.Fatalf("expected unreconciled row sums: %+v, %+v", report.Current, report.Previous)
	}

	for _, positions := range [][]ownershipstore.InvestorPosition{report.Positions, report.NoLongerReported} {
		for i, p := range positions {
			if i > 0 && positions[i-1].Issuer > p.Issuer {
				t.Errorf("withheld values affected issuer order at %s", p.Issuer)
			}
		}
	}

	counts := make(map[string]int)
	for _, p := range report.Positions {
		counts[p.Movement]++
	}

	if !maps.Equal(counts, map[string]int{"New": 18, "Increased": 16, "Reduced": 17, "Unchanged": 14}) ||
		len(report.NoLongerReported) != 48 {
		t.Fatalf("movements: %v, no longer reported: %d", counts, len(report.NoLongerReported))
	}

	page := requestServer(t, server, "/ownership/investors/1536411")
	requireResponse(t, page, "65 disclosed positions", "USD values and weights are withheld",
		"listed by issuer",
		"541,600", "772,600", "+231,000", "459,300", "Call",
		"Prior class label · ADS", "Prior class label · SPON ADR CL D", "-210,335", "+403,000",
		"0001536411-26-000006", "0001536411-26-000011")

	for _, unexpected := range []string{"4,470,867", "5,210,856", "1,306,335", "42,348", "29.22%", "Changes are unavailable"} {
		if strings.Contains(page.Body.String(), unexpected) {
			t.Errorf("unexpected %q in Duquesne report", unexpected)
		}
	}
}

func TestDuquesneHistoricalUnits(t *testing.T) {
	t.Parallel()

	store, server := investorFixtures(t, "duquesne")
	for _, tc := range []struct {
		accession string
		rows      int
		total     int64
		rounding  bool
	}{
		{"0001536411-22-000009", 65, 1_763_329_000, true},
		{"0001536411-23-000003", 58, 2_020_266_796, false},
		{"0001536411-23-000005", 48, 2_307_780, true},
		{"0001536411-24-000005", 73, 4_387_664, false},
	} {
		f := loadInvestorFiling(t, store, "duquesne", tc.accession)

		report, err := store.LoadInvestorReport(t.Context(), "1536411")
		if err != nil || len(f.InstitutionalPositions) != tc.rows || report.Current.TotalUSD != tc.total ||
			report.Current.PossibleRounding != tc.rounding || report.Current.EstimatedUSD {
			t.Fatalf("%s without peer evidence: %+v, %v", tc.accession, report.Current, err)
		}
	}

	// Synthetic peers quote five of the actual March 2024 CUSIPs. The
	// original table balances exactly even though its scale is suspect.
	for _, id := range []string{"301", "302", "303"} {
		saveUnitPeer(t, store, id)
	}

	path := "/ownership/investors/1536411"
	// Share prices alone cannot verify the value of the call in this filing.
	requireResponse(t, requestServer(t, server, path), "5 of 5 comparable securities",
		"USD values and weights are withheld", "0001536411-24-000005")

	// Reloading the same raw submission must not compound the multiplier.
	f := loadInvestorFiling(t, store, "duquesne", "0001536411-24-000005")
	if f.InstitutionalSummary.TotalValue != "4387664" || f.InstitutionalPositions[1].Value != "19669" {
		t.Fatal("filed values changed")
	}

	requireResponse(t, requestServer(t, server, path), "USD values and weights are withheld")

	// A synthetic shares-only restatement with the same filed total
	// qualifies for the estimate. Repeating it must be idempotent.
	f.Accession, f.FormType, f.AmendmentType = "revised", "13F-HR/A", "RESTATEMENT"
	for i := range f.InstitutionalPositions {
		f.InstitutionalPositions[i].PutCall = ""
	}

	for range 2 {
		if err := store.Save(t.Context(), f); err != nil {
			t.Fatal(err)
		}

		requireResponse(t, requestServer(t, server, path), "Estimated value USD 4,387,664,000",
			"Estimated USD", "Estimated weight", "19,669,000", "0.45%")
	}
}

func saveUnitPeer(t *testing.T, store *ownershipstore.Store, id string) {
	t.Helper()

	f := ownership.Filing{
		Accession: "peer-" + id, FormType: "13F-HR", Family: ownership.FamilyInstitutional,
		FilingDate: "2024-05-10", ReportDate: "2024-03-31", ParserVersion: ownership.ParserVersion,
		Parties:              []ownership.Party{{Key: "manager", Role: "manager", CIK: id, Name: "Peer"}},
		InstitutionalSummary: &ownership.InstitutionalSummary{EntryCount: "5", TotalValue: "59712"},
	}

	for i, row := range []struct{ cusip, value string }{
		{"00130H105", "1793"}, {"037833100", "17148"}, {"03940C100", "6955"}, {"040413106", "28998"}, {"05961W105", "4818"},
	} {
		f.Securities = append(f.Securities, ownership.Security{Key: "cusip:" + row.cusip, CUSIP: row.cusip})
		f.InstitutionalPositions = append(f.InstitutionalPositions, ownership.InstitutionalPosition{
			Row: i + 1, ManagerKey: "manager", ReportPeriod: f.ReportDate, CUSIP: row.cusip,
			Amount: "100", AmountType: "SH", Value: row.value,
		})
	}

	if err := store.Save(t.Context(), f); err != nil {
		t.Fatal(err)
	}
}
