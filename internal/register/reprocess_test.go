package register

import (
	"fmt"
	"io"
	"os"
	"path/filepath"
	"testing"
)

func TestReprocessReplaysCachedFilingProfiles(t *testing.T) {
	ctx := t.Context()
	store := At(t.TempDir())

	if err := store.Setup(ctx); err != nil {
		t.Fatal(err)
	}

	cache, filings := t.TempDir(), t.TempDir()
	writeSubmissionsZIP(t, filepath.Join(cache, "submissions-2025-06-01.zip"), `{"cik":"1","name":"Example"}`)

	for _, sample := range []struct{ accession, form, body string }{
		{"0000000001-25-000001", "10-K", "Our Internet address is www.example.com. Our Investor Relations website is ir.example.com."},
		{"0000000001-25-000002", "8-K/A", "Current report."},
		{"0000000001-25-000003", "424B4", "After pricing its initial public offering, the company expects its shares to begin trading on May 5, 2025."},
	} {
		filing := fmt.Sprintf(`<SEC-DOCUMENT>%s.txt
<SEC-HEADER>
ACCESSION NUMBER: %s
CONFORMED SUBMISSION TYPE: %s
FILED AS OF DATE: 20250501
FILER:
	COMPANY DATA:
		CENTRAL INDEX KEY: 0000000001
		FISCAL YEAR END: 0630
</SEC-HEADER>
<DOCUMENT>
<TYPE>%s
<SEQUENCE>1
<FILENAME>report.htm
<TEXT>
<p>%s</p>
</TEXT>
</DOCUMENT>
</SEC-DOCUMENT>
`, sample.accession, sample.accession, sample.form, sample.form, sample.body)

		if err := os.WriteFile(filepath.Join(filings, sample.accession+".txt"), []byte(filing), 0o600); err != nil {
			t.Fatal(err)
		}
	}

	filter := SearchFilter{AsOf: "2025-06-01"}

	if _, err := store.Reprocess(ctx, cache, filings, submissionsSource, false, io.Discard); err != nil {
		t.Fatal(err)
	}

	rows, err := store.SearchPage(ctx, filter, 0, 25)
	if err != nil || len(rows) != 1 || rows[0].Filer.Website.Value != "" || rows[0].Filer.FiscalYearEnd.Value != "" {
		t.Fatalf("submissions replay: rows=%+v, err=%v", rows, err)
	}

	report, err := store.CalendarReport(ctx, CalendarFilter{Kind: "ipo"}, 0, 10)
	if err != nil || len(report.Entries) != 0 {
		t.Fatalf("source-only calendar replay: report=%+v, err=%v", report, err)
	}

	if _, err := store.Reprocess(ctx, cache, filings, "", false, io.Discard); err != nil {
		t.Fatal(err)
	}

	rows, err = store.SearchPage(ctx, filter, 0, 25)
	if err != nil || len(rows) != 1 {
		t.Fatalf("full replay: rows=%+v, err=%v", rows, err)
	}

	filer := rows[0].Filer
	if filer.Website.Value != "https://www.example.com" || filer.IRWebsite.Value != "https://ir.example.com" ||
		filer.FiscalYearEnd.Value != "06-30" {
		t.Fatalf("full replay did not populate the profile: %+v", filer)
	}

	report, err = store.CalendarReport(ctx, CalendarFilter{Kind: "ipo"}, 0, 10)
	if err != nil || len(report.Entries) != 1 || report.Entries[0].Date != "2025-05-05" ||
		report.Entries[0].Milestone != "first_trading" ||
		report.Entries[0].SourceURL != "https://www.sec.gov/Archives/edgar/data/1/0000000001-25-000003.txt" {
		t.Fatalf("full replay did not populate the IPO calendar: report=%+v, err=%v", report, err)
	}
}
