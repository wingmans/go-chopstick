package importer

import (
	"errors"
	"fmt"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
	"wingmans/chopstick/internal/edgar/ownership"
	"wingmans/chopstick/internal/edgar/sec"

	ownershipstore "wingmans/chopstick/internal/edgar/ownership/store"
)

type rejectingTransport struct {
	called bool
}

func (transport *rejectingTransport) RoundTrip(
	*http.Request,
) (*http.Response, error) {
	transport.called = true

	return nil, errors.New("unexpected network request")
}

func TestRunReusesCacheDeduplicatesAndResumes(t *testing.T) {
	t.Parallel()

	root := t.TempDir()
	cache := filepath.Join(root, "cache")
	database := filepath.Join(root, "ownership.db")
	master := filepath.Join(root, "master.tsv")
	accession := "0000000001-26-000001"
	relative := "edgar/data/100/" + accession + ".txt"
	legacyAccession := "0000000003-23-000001"
	legacyRelative := "edgar/data/300/" + legacyAccession + ".txt"

	writeCachedSubmission(t, cache, relative, accession)
	writeCachedLegacySchedule(t, cache, legacyRelative, legacyAccession)
	writeMaster(t, master,
		"100|Issuer|4|2026-02-15|"+relative,
		"200|Owner|4|2026-02-15|"+relative,
		"300|Legacy Owner|SC 13G|2023-01-02|"+legacyRelative)

	transport := &rejectingTransport{}
	client := &http.Client{Transport: transport}
	config := Config{
		MasterPath: master, DatabasePath: database,
		Download: sec.FilingDownloadConfig{
			Directory: cache, UserAgent: "ownership-test test@example.com",
		},
		FromYear: 2022, ToYear: 2026,
	}

	db, err := ownershipstore.Initialize(t.Context(), database)
	if err != nil {
		t.Fatal(err)
	}

	// An unrelated failure in the same date range must not inflate this run.
	if err := db.RecordOutcome(t.Context(), ownershipstore.Outcome{
		Accession: "0000000002-26-000007", FormType: "4", FilingDate: "2026-02-15",
		Family: "insider", Status: "failed",
	}); err != nil {
		t.Fatal(err)
	}

	if err := db.Close(); err != nil {
		t.Fatal(err)
	}

	summary, err := Run(t.Context(), client, config)
	if err != nil {
		t.Fatal(err)
	}

	if summary.Selected != 3 || summary.Processed != 1 ||
		summary.Reused != 1 || summary.Unsupported != 1 ||
		summary.Failed != 0 {
		t.Fatalf("unexpected first summary: %+v", summary)
	}

	if transport.called {
		t.Fatal("cached import made a network request")
	}

	summary, err = Run(t.Context(), client, config)
	if err != nil {
		t.Fatal(err)
	}

	if summary.Processed != 0 || summary.Reused != 3 ||
		summary.Unsupported != 0 {
		t.Fatalf("unexpected resumed summary: %+v", summary)
	}

	store, err := ownershipstore.OpenReadOnly(t.Context(), database)
	if err != nil {
		t.Fatal(err)
	}

	t.Cleanup(func() { _ = store.Close() })

	count, err := store.RowCount(t.Context(), "filings")
	if err != nil {
		t.Fatal(err)
	}

	if count != 3 {
		t.Fatalf("ownership filing count = %d, want 3", count)
	}

	coverage, err := store.LatestCoverage(t.Context(), "1")
	if err != nil {
		t.Fatal(err)
	}

	if len(coverage) != 3 {
		t.Fatalf("coverage family count = %d, want 3", len(coverage))
	}

	for _, row := range coverage {
		switch row.Family {
		case "insider":
			if row.Expected != 1 || row.Processed != 1 || row.Failed != 0 || row.Status != "complete" {
				t.Fatalf("insider coverage %+v", row)
			}
		case "beneficial":
			if row.Expected != 1 || row.Unsupported != 1 {
				t.Fatalf("legacy coverage %+v", row)
			}
		}
	}
}

func TestNoopPlansUniqueAccessionsWithoutWritingDatabase(t *testing.T) {
	t.Parallel()

	root := t.TempDir()
	master := filepath.Join(root, "master.tsv")
	database := filepath.Join(root, "ownership.db")
	relative := "edgar/data/100/0000000001-26-000001.txt"
	writeMaster(t, master,
		"100|Issuer|SCHEDULE 13G|2026-02-15|"+relative,
		"200|Owner|SCHEDULE 13G|2026-02-15|"+relative)

	summary, err := Run(t.Context(), nil, Config{
		MasterPath: master, DatabasePath: database,
		FromYear: 2022, Noop: true,
	})
	if err != nil {
		t.Fatal(err)
	}

	if summary.Selected != 2 || summary.Planned != 1 {
		t.Fatalf("unexpected plan summary: %+v", summary)
	}

	if _, err := os.Stat(database); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("noop database stat error = %v", err)
	}
}

func TestNoopFiltersCIKWithYearsAndForms(t *testing.T) {
	t.Parallel()

	master := filepath.Join(t.TempDir(), "master.tsv")
	writeMaster(t, master,
		"1536411|Duquesne|13F-HR|2023-11-14|edgar/data/1536411/0001536411-23-000010.txt",
		"1536411|Duquesne|13F-HR|2024-02-14|edgar/data/1536411/0001536411-24-000002.txt",
		"0001536411|Duquesne|13F-HR/A|2024-02-15|edgar/data/1536411/0001536411-24-000003.txt",
		"1536411|Duquesne|13F-NT|2024-05-15|edgar/data/1536411/0001536411-24-000004.txt",
		"1536411|Duquesne|13F-NT/A|2024-05-16|edgar/data/1536411/0001536411-24-000005.txt",
		"1536411|Duquesne|4|2024-06-01|edgar/data/1536411/0001536411-24-000006.txt",
		"1536411|Duquesne|13F-HR|2025-02-14|edgar/data/1536411/0001536411-25-000002.txt",
		"100|Other|13F-HR|2024-02-14|edgar/data/100/0000000100-24-000001.txt")

	for cik, want := range map[string]int{"1536411": 4, "0001536411": 4, "999": 0, "": 5} {
		got, err := Run(t.Context(), nil, Config{
			MasterPath: master, CIK: cik, FromYear: 2024, ToYear: 2024, Noop: true,
			FormTypes: []string{"13F-HR", "13F-HR/A", "13F-NT", "13F-NT/A"},
		})
		if err != nil || got.Selected != want || got.Planned != want {
			t.Errorf("CIK %q: got %+v, %v, want %d filings", cik, got, err, want)
		}
	}
}

func TestRunWithCIKSkipsOtherFilingsAndMarketCoverage(t *testing.T) {
	t.Parallel()

	root := t.TempDir()
	config := Config{
		CIK: "0000000200", MasterPath: filepath.Join(root, "master.tsv"),
		DatabasePath: filepath.Join(root, "ownership.db"), FromYear: 2026,
		Download: sec.FilingDownloadConfig{Directory: root, UserAgent: "ownership-test test@example.com"},
	}
	accession := "0000000001-26-000001"
	relative := "edgar/data/100/" + accession + ".txt"
	writeCachedSubmission(t, root, relative, accession)
	writeMaster(t, config.MasterPath,
		"100|Issuer|4|2026-02-15|"+relative,
		"200|Owner|4|2026-02-15|"+relative,
		"300|Other|4|2026-02-15|edgar/data/300/0000000300-26-000001.txt")

	db, err := ownershipstore.Initialize(t.Context(), config.DatabasePath)
	if err != nil {
		t.Fatal(err)
	}

	t.Cleanup(func() { _ = db.Close() })

	transport := &rejectingTransport{}

	got, err := Run(t.Context(), &http.Client{Transport: transport}, config)
	if err != nil || got.Selected != 1 || got.Processed != 1 || transport.called {
		t.Fatalf("filtered import: %+v, %v, network called: %t", got, err, transport.called)
	}

	coverage, err := db.LatestCoverage(t.Context(), ownership.ParserVersion)
	if err != nil || len(coverage) != 0 {
		t.Fatalf("unexpected market coverage: %+v, %v", coverage, err)
	}
}

func writeCachedSubmission(t *testing.T, cache, relative,
	accession string,
) {
	t.Helper()

	xml := `<ownershipDocument>
<documentType>4</documentType><periodOfReport>2026-02-10</periodOfReport>
<issuer><issuerCik>0000000100</issuerCik><issuerName>Example Inc</issuerName>
<issuerTradingSymbol>EXM</issuerTradingSymbol></issuer>
<reportingOwner><reportingOwnerId><rptOwnerCik>0000000200</rptOwnerCik>
<rptOwnerName>Owner One</rptOwnerName></reportingOwnerId>
<reportingOwnerRelationship><isDirector>1</isDirector>
</reportingOwnerRelationship></reportingOwner>
<nonDerivativeTable><nonDerivativeTransaction>
<securityTitle><value>Common Stock</value></securityTitle>
<transactionDate><value>2026-02-09</value></transactionDate>
<transactionCoding><transactionFormType>4</transactionFormType>
<transactionCode>S</transactionCode></transactionCoding>
<transactionAmounts><transactionShares><value>10</value></transactionShares>
<transactionAcquiredDisposedCode><value>D</value>
</transactionAcquiredDisposedCode></transactionAmounts>
<postTransactionAmounts><sharesOwnedFollowingTransaction><value>90</value>
</sharesOwnedFollowingTransaction></postTransactionAmounts>
<ownershipNature><directOrIndirectOwnership><value>D</value>
</directOrIndirectOwnership></ownershipNature>
</nonDerivativeTransaction></nonDerivativeTable></ownershipDocument>`

	var submission strings.Builder
	fmt.Fprintf(&submission, "<SEC-DOCUMENT>%s.txt\n", accession)
	fmt.Fprintln(&submission, "<SEC-HEADER>header")
	fmt.Fprintf(&submission, "ACCESSION NUMBER: %s\n", accession)
	fmt.Fprintln(&submission, "CONFORMED SUBMISSION TYPE: 4")
	fmt.Fprintln(&submission, "CENTRAL INDEX KEY: 0000000100")
	fmt.Fprintln(&submission, "FILED AS OF DATE: 20260215")
	fmt.Fprintln(&submission, "CONFORMED PERIOD OF REPORT: 20260210")
	fmt.Fprintln(&submission, "PUBLIC DOCUMENT COUNT: 1")
	fmt.Fprintln(&submission, "</SEC-HEADER>")
	fmt.Fprintln(&submission, "<DOCUMENT>")
	fmt.Fprintln(&submission, "<TYPE>4")
	fmt.Fprintln(&submission, "<SEQUENCE>1")
	fmt.Fprintln(&submission, "<FILENAME>form4.xml")
	fmt.Fprintln(&submission, "<TEXT>")
	fmt.Fprintln(&submission, "<XML>")
	fmt.Fprintln(&submission, xml)
	fmt.Fprintln(&submission, "</XML>")
	fmt.Fprintln(&submission, "</TEXT>")
	fmt.Fprintln(&submission, "</DOCUMENT>")
	fmt.Fprintln(&submission, "</SEC-DOCUMENT>")

	path, err := sec.LocalFilingPath(cache, relative)
	if err != nil {
		t.Fatal(err)
	}

	if err := os.MkdirAll(filepath.Dir(path), 0o750); err != nil {
		t.Fatal(err)
	}

	if err := os.WriteFile(path, []byte(submission.String()), 0o600); err != nil {
		t.Fatal(err)
	}
}

func writeCachedLegacySchedule(t *testing.T, cache, relative,
	accession string,
) {
	t.Helper()

	var submission strings.Builder
	fmt.Fprintf(&submission, "<SEC-DOCUMENT>%s.txt\n", accession)
	fmt.Fprintln(&submission, "<SEC-HEADER>header")
	fmt.Fprintf(&submission, "ACCESSION NUMBER: %s\n", accession)
	fmt.Fprintln(&submission, "CONFORMED SUBMISSION TYPE: SC 13G")
	fmt.Fprintln(&submission, "CENTRAL INDEX KEY: 0000000300")
	fmt.Fprintln(&submission, "FILED AS OF DATE: 20230102")
	fmt.Fprintln(&submission, "PUBLIC DOCUMENT COUNT: 1")
	fmt.Fprintln(&submission, "</SEC-HEADER>")
	fmt.Fprintln(&submission, "<DOCUMENT>")
	fmt.Fprintln(&submission, "<TYPE>SC 13G")
	fmt.Fprintln(&submission, "<SEQUENCE>1")
	fmt.Fprintln(&submission, "<FILENAME>schedule13g.htm")
	fmt.Fprintln(&submission, "<TEXT>")
	fmt.Fprintln(&submission, "<html/>")
	fmt.Fprintln(&submission, "</TEXT>")
	fmt.Fprintln(&submission, "</DOCUMENT>")
	fmt.Fprintln(&submission, "</SEC-DOCUMENT>")

	path, err := sec.LocalFilingPath(cache, relative)
	if err != nil {
		t.Fatal(err)
	}

	if err := os.MkdirAll(filepath.Dir(path), 0o750); err != nil {
		t.Fatal(err)
	}

	if err := os.WriteFile(path, []byte(submission.String()), 0o600); err != nil {
		t.Fatal(err)
	}
}

func writeMaster(t *testing.T, path string, rows ...string) {
	t.Helper()

	if err := os.WriteFile(path,
		[]byte(strings.Join(rows, "\n")+"\n"), 0o600); err != nil {
		t.Fatal(err)
	}
}

func TestIndexedOwnershipCoverage(t *testing.T) {
	t.Parallel()
	root := t.TempDir()
	ctx := t.Context()

	db, err := ownershipstore.Initialize(ctx, filepath.Join(root, "ownership.db"))
	if err != nil {
		t.Fatal(err)
	}

	t.Cleanup(func() { _ = db.Close() })

	const (
		included = "9|Manager|13F-HR|2026-06-30|edgar/data/9/0000000009-26-000001.txt"
		extra    = "2|Insider|5/A|2026-11-30|edgar/data/2/0000000002-26-000002.txt"
	)

	master := filepath.Join(root, "master.tsv")
	writeMaster(t, master, included, strings.ReplaceAll(included, "data/9", "data/1"),
		"9|Manager|13F-HR|2026-06-29|edgar/data/9/0000000009-26-000003.txt",
		"9|Manager|13F-HR/A|2026-09-30|edgar/data/9/0000000009-26-000004.txt",
		"9|Owner|SCHEDULE 13G|2026-08-15|edgar/data/9/0000000009-26-000005.txt",
		"9|Owner|SC 13G|2026-08-15|edgar/data/9/0000000009-26-000006.txt")

	if err := os.Mkdir(filepath.Join(root, "daily"), 0o750); err != nil {
		t.Fatal(err)
	}

	writeMaster(t, filepath.Join(root, "daily", "master.20261201.idx"),
		"CIK|Company Name|Form Type|Date Filed|File Name", "-----", included, extra)

	if err := os.WriteFile(filepath.Join(root, "0000000009-26-000001.txt"), []byte("cached"), 0o600); err != nil {
		t.Fatal(err)
	}

	for _, result := range []ownershipstore.Outcome{
		{Accession: "0000000009-26-000004", FormType: "13F-HR/A", Family: "institutional", Status: "failed"},
		{Accession: "0000000009-26-000005", FormType: "SCHEDULE 13G", Family: "beneficial", Status: "failed", ParserVersion: "old"},
	} {
		if err := db.RecordOutcome(ctx, result); err != nil {
			t.Fatal(err)
		}
	}

	today := time.Date(2026, 12, 19, 0, 0, 0, 0, time.UTC)

	from := time.Date(2026, 6, 30, 0, 0, 0, 0, time.UTC)

	rows, err := InspectCoverage(ctx, db, master, root, from, today)
	if err != nil {
		t.Fatal(err)
	}

	if len(rows) != 3 || rows[0].Expected != 2 || rows[0].Cached != 1 || rows[0].Bytes != 6 || rows[0].Failed != 1 ||
		rows[1].Expected != 1 || rows[1].Failed != 0 || rows[2].Expected != 1 || rows[2].ThroughDate != "2026-11-30" {
		t.Fatalf("unexpected local index coverage %+v", rows)
	}

	all, err := InspectCoverage(ctx, db, master, root, time.Time{}, today)
	if err != nil || all[0].FromDate != "2026-06-29" || all[0].Expected != 3 {
		t.Fatalf("unfiltered coverage: %+v, %v", all, err)
	}

	for _, row := range rows {
		if row.Status != "partial" {
			t.Errorf("coverage should be partial: %+v", row)
		}
	}
}

func TestOwnershipBackfillFromDate(t *testing.T) {
	t.Parallel()

	root := t.TempDir()
	cfg := Config{
		MasterPath: filepath.Join(root, "master.tsv"), DatabasePath: filepath.Join(root, "ownership.db"),
		FromDate: time.Date(2026, 2, 15, 0, 0, 0, 0, time.UTC),
		Download: sec.FilingDownloadConfig{Directory: root, UserAgent: "test test@example.org"},
		Noop:     true,
	}

	const (
		accession = "0000000001-26-000001"
		relative  = "edgar/data/100/" + accession + ".txt"
	)

	writeCachedSubmission(t, root, relative, accession)
	writeMaster(t, cfg.MasterPath,
		"100|Issuer|4|2026-02-14|edgar/data/100/0000000001-26-000002.txt",
		"100|Issuer|4|2026-02-15|"+relative)

	ctx := t.Context()

	db, err := ownershipstore.Initialize(ctx, cfg.DatabasePath)
	if err != nil {
		t.Fatal(err)
	}

	t.Cleanup(func() { _ = db.Close() })

	transport := &rejectingTransport{}
	client := &http.Client{Transport: transport}

	plan, err := Run(ctx, client, cfg)
	if err != nil || plan.Selected != 1 || plan.Planned != 1 {
		t.Fatalf("preview: %+v, %v", plan, err)
	}

	cfg.Noop = false

	result, err := Run(ctx, client, cfg)
	if err != nil || result.Selected != 1 || result.Processed != 1 || transport.called {
		t.Fatalf("import: %+v, %v, network called: %t", result, err, transport.called)
	}

	rows, err := db.LatestCoverage(ctx, ownership.ParserVersion)
	if err != nil || len(rows) != 3 {
		t.Fatalf("coverage: %+v, %v", rows, err)
	}

	for _, row := range rows {
		if row.FromDate != "2026-02-15" {
			t.Errorf("wrong coverage start: %+v", row)
		}
	}
}
