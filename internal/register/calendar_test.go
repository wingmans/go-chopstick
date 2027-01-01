package register

import (
	"bytes"
	"database/sql"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"
	"wingmans/chopstick/internal/edgar/calendar"
	"wingmans/chopstick/internal/platform/appdata"
	"wingmans/chopstick/internal/platform/sqlite"
	"wingmans/chopstick/internal/register/dbgen"
)

func TestCalendarCompanyFilterMatchesDisplayedCompany(t *testing.T) {
	entry := CalendarEntry{
		Company: "BERKSHIRE HATHAWAY INC",
		CIK:     "0001067983",
		Participants: []calendar.Participant{{
			Name: "LINDE PLC", CIK: "0001707925",
			Role: "party",
		}},
	}
	for _, test := range []struct {
		query string
		want  bool
	}{
		{query: " bErkshire ", want: true},
		{query: "1067983", want: true},
		{query: "Hathaway"},
		{query: "Linde"},
		{query: "1707925"},
	} {
		if got := matchesCalendarCompany(entry, test.query); got != test.want {
			t.Errorf("company filter %q matched = %t, want %t", test.query, got, test.want)
		}
	}
}

func TestCalendarReplayAndHistoricalCutoffs(t *testing.T) {
	ctx := t.Context()
	root := t.TempDir()

	r := At(root)
	if err := r.Setup(ctx); err != nil {
		t.Fatal(err)
	}

	scope := CalendarScope{
		From: "2026-08-01", MasterPath: filepath.Join(root, "master.tsv"),
		PollingDB: filepath.Join(root, "absent.db"), CacheDir: root, CIKs: []string{"0000000123"},
	}
	first := "0000000123-26-000001"
	revision := "0000000123-26-000002"

	const from = "2026-08-10"

	writeCalendarTestFile(t, scope.MasterPath, fmt.Sprintf(
		"123|Example Issuer|8-K|2026-08-01|edgar/data/123/%s.txt\n", first))
	submission := filepath.Join(root, first+".txt")
	writeCalendarTestFile(t, submission, testCalendarSubmission(first, "8-K",
		"The earnings conference call was scheduled for August 10, 2026 at 4:00 p.m. Eastern Time."))

	if err := r.ImportCalendar(ctx, scope, nil, io.Discard); err != nil {
		t.Fatal(err)
	}

	report, err := r.CalendarReport(ctx, CalendarFilter{Company: "example", Kind: "earnings_call", From: from}, 0, 10)
	if err != nil || len(report.Entries) != 1 {
		t.Fatalf("first report = %+v, %v", report, err)
	}

	initial := report.Entries[0]
	if initial.Date != from || initial.Time != "16:00" || initial.Accession != first {
		t.Fatalf("unexpected first call: %+v", initial)
	}

	cutoff := time.Now().UTC().Format(time.RFC3339Nano)
	// A completed filing must be skipped before any access to its raw path.
	if err := os.Remove(submission); err != nil {
		t.Fatal(err)
	}

	writeCalendarTestFile(t, scope.MasterPath, fmt.Sprintf(
		"123|Example Issuer|8-K|2026-08-01|edgar/data/123/%s.txt\n"+
			"123|Example Issuer|8-K/A|2026-08-02|edgar/data/123/%s.txt\n", first, revision))
	writeCalendarTestFile(t, filepath.Join(root, revision+".txt"), testCalendarSubmission(revision, "8-K/A",
		"The earnings conference call has been rescheduled to August 8, 2026 at 3:00 p.m. Eastern Time."))

	scope.From = "2026-07-01"

	var output bytes.Buffer
	if err := r.ImportCalendar(ctx, scope, nil, &output); err != nil {
		t.Fatal(err)
	}

	const summary = `  Form      Indexed  Cached  Missing  Processed  Empty  Review  Failed
  8-K             1       1        0          1      0       0       0
  8-K/A           1       1        0          1      0       0       0
Calendar: 2 filings, 1 attempted, 0 failed
`
	if output.String() != summary {
		t.Fatalf("calendar replay summary:\n%s\nwant:\n%s", &output, summary)
	}

	latest, err := r.CalendarReport(ctx, CalendarFilter{Company: "123", From: from}, 0, 10)
	if err != nil || len(latest.Entries) != 0 {
		t.Fatalf("latest report = %+v, %v", latest, err)
	}

	previous, err := r.CalendarReport(ctx, CalendarFilter{KnownAt: cutoff, From: from}, 0, 10)
	if err != nil || len(previous.Entries) != 1 || previous.Entries[0].EventID != initial.EventID {
		t.Fatalf("local cutoff report = %+v, %v", previous, err)
	}

	public, err := r.CalendarReport(ctx, CalendarFilter{AsOf: "2026-08-02"}, 0, 10)
	if err != nil || len(public.Entries) != 1 || public.Entries[0].Accession != revision || public.Entries[0].EventID != initial.EventID {
		t.Fatalf("public cutoff report = %+v, %v", public, err)
	}

	evidence, err := r.CalendarEvidence(ctx, CalendarFilter{}, initial.EventID)
	if err != nil || len(evidence) != 2 {
		t.Fatalf("event evidence = %+v, %v", evidence, err)
	}

	cancelled := "0000000123-26-000003"
	writeCalendarTestFile(t, scope.MasterPath, fmt.Sprintf(
		"123|Example Issuer|8-K|2026-08-03|edgar/data/123/%s.txt\n", cancelled))
	writeCalendarTestFile(t, filepath.Join(root, cancelled+".txt"), testCalendarSubmission(cancelled, "8-K",
		"The earnings conference call has been cancelled."))

	if err := r.ImportCalendar(ctx, scope, nil, io.Discard); err != nil {
		t.Fatal(err)
	}

	latest, err = r.CalendarReport(ctx, CalendarFilter{}, 0, 10)
	if err != nil || len(latest.Entries) != 1 || latest.Entries[0].EventID != initial.EventID ||
		latest.Entries[0].Status != "cancelled" || latest.Entries[0].Date != "2026-08-08" {
		t.Fatalf("cancelled report = %+v, %v", latest, err)
	}
}

func TestCalendarReplayCorrectsEarlierParserWithoutRewritingHistory(t *testing.T) {
	ctx := t.Context()
	r, db := openCalendarTestDB(t)
	root := t.TempDir()
	scope := CalendarScope{
		From: "2026-08-01", MasterPath: filepath.Join(root, "master.tsv"),
		PollingDB: filepath.Join(root, "absent.db"), CacheDir: root, CIKs: []string{"0000000123"},
	}

	const accession = "0000000123-26-000001"

	writeCalendarTestFile(t, scope.MasterPath, "123|Example Issuer|8-K|2026-08-01|edgar/data/123/"+accession+".txt\n")
	path := filepath.Join(root, accession+".txt")
	raw := testCalendarSubmission(accession, "8-K",
		"The earnings conference call was scheduled for August 10, 2026 at 4:00 p.m. Eastern Time.")
	writeCalendarTestFile(t, path, raw)

	if err := r.ImportCalendar(ctx, scope, nil, io.Discard); err != nil {
		t.Fatal(err)
	}

	// An older parser read the call date one day late in the same filing.
	if _, err := db.ExecContext(ctx, `UPDATE event_extractions SET parser_version = '1';
		UPDATE event_observations SET local_date = '2026-08-11'`); err != nil {
		t.Fatal(err)
	}

	// A changed submission must leave the earlier evidence active for a retry.
	writeCalendarTestFile(t, path, testCalendarSubmission(accession, "8-K", "Different filing."))

	if err := r.ImportCalendar(ctx, scope, nil, io.Discard); err == nil {
		t.Fatal("accepted a different submission as a parser correction")
	}

	cutoff := time.Now().UTC().Format(time.RFC3339Nano)

	writeCalendarTestFile(t, path, raw)

	if err := r.ImportCalendar(ctx, scope, nil, io.Discard); err != nil {
		t.Fatal(err)
	}

	for _, test := range []struct{ knownAt, date string }{
		{cutoff, "2026-08-11"}, {"", "2026-08-10"},
	} {
		filter := CalendarFilter{KnownAt: test.knownAt}

		report, err := r.CalendarReport(ctx, filter, 0, 10)
		if err != nil || len(report.Entries) != 1 || report.Entries[0].Date != test.date {
			t.Fatalf("known at %q: got %+v, %v, want %s", test.knownAt, report, err, test.date)
		}
	}
}

func TestCalendarReconciliationUsesAnchors(t *testing.T) {
	ctx := t.Context()
	r, db := openCalendarTestDB(t)
	queries := dbgen.New(db)
	company := calendar.Company{CIK: "0000000123", Name: "Example Issuer"}

	for index, tc := range []struct {
		anchor, date, amount, status, outcome string
		revision                              bool
	}{
		{"regular", "2026-08-08", "0.25", "scheduled", "processed", false},
		{"special", "2026-08-08", "1.00", "scheduled", "processed", false},
		{"regular", "2026-08-09", "0.25", "scheduled", "processed", true},
		{"", "", "", "cancelled", "review", true},
	} {
		filing := calendarFiling{
			accession: fmt.Sprintf("0000000123-26-%06d", index+1),
			date:      fmt.Sprintf("2026-08-%02d", index+1), form: "8-K", company: company,
		}
		result := calendar.Extraction{Observations: []calendar.Observation{{
			Kind: calendar.CashDividend, Subject: company, Anchor: tc.anchor, Milestone: "payment",
			Date: tc.date, Status: tc.status, Terms: map[string]string{"amount": tc.amount}, Revision: tc.revision,
		}}}

		outcome, err := recordCalendarExtraction(ctx, db, queries, filing, "retained.txt", result, "processed", nil)
		if err != nil || outcome != tc.outcome {
			t.Fatalf("filing %s outcome = %q, %v, want %q", filing.accession, outcome, err, tc.outcome)
		}
	}

	report, err := r.CalendarReport(ctx, CalendarFilter{}, 0, 10)
	if err != nil || len(report.Entries) != 2 {
		t.Fatalf("dividend report = %+v, %v, want distinct events", report, err)
	}

	regular, special := report.Entries[0], report.Entries[1]
	if regular.Date != "2026-08-09" || regular.Terms["amount"] != "0.25" ||
		special.Date != "2026-08-08" || special.Terms["amount"] != "1.00" ||
		regular.Status != "scheduled" || special.Status != "scheduled" {
		t.Fatalf("unexpected dividend reconciliation: %+v", report.Entries)
	}

	evidence, err := r.CalendarEvidence(ctx, CalendarFilter{}, regular.EventID)
	if err != nil || len(evidence) != 2 || evidence[1].Date != "2026-08-08" {
		t.Fatalf("regular dividend evidence = %+v, %v, want original and revised dates", evidence, err)
	}
}

func TestCalendarRetryRefreshesDisclosureMetadata(t *testing.T) {
	ctx := t.Context()
	r, db := openCalendarTestDB(t)
	queries := dbgen.New(db)

	filing := calendarFiling{
		accession: "0000000123-26-000001", date: "2026-08-01", form: "8-K",
		company: calendar.Company{CIK: "0000000124", Name: "Preliminary Issuer"},
	}
	if _, err := recordCalendarExtraction(ctx, db, queries, filing, "missing.txt", calendar.Extraction{},
		"failed", errors.New("unavailable")); err != nil {
		t.Fatal(err)
	}

	filing.date, filing.form = "2026-08-02", "8-K/A"
	filing.company = calendar.Company{CIK: "0000000123", Name: "Corrected Issuer"}

	result := calendar.Extraction{Observations: []calendar.Observation{{
		Kind: calendar.EarningsCall, Subject: filing.company, Milestone: "call", Status: "scheduled", Date: "2026-08-08",
	}}}
	if _, err := recordCalendarExtraction(ctx, db, queries, filing, "retained.txt", result, "processed", nil); err != nil {
		t.Fatal(err)
	}

	previous, err := r.CalendarReport(ctx, CalendarFilter{AsOf: "2026-08-01"}, 0, 10)
	if err != nil || len(previous.Entries) != 0 {
		t.Fatalf("report before corrected disclosure = %+v, %v", previous, err)
	}

	current, err := r.CalendarReport(ctx, CalendarFilter{AsOf: "2026-08-02"}, 0, 10)
	if err != nil || len(current.Entries) != 1 {
		t.Fatalf("report at corrected disclosure = %+v, %v", current, err)
	}

	entry := current.Entries[0]
	if entry.DisclosedOn != filing.date || entry.CIK != filing.company.CIK || entry.Company != filing.company.Name ||
		entry.Form != filing.form || entry.Terms == nil || len(entry.Terms) != 0 {
		t.Fatalf("unexpected corrected entry: %+v", entry)
	}

	if _, err := db.ExecContext(ctx, `UPDATE event_observations SET terms = '[]'`); err == nil {
		t.Fatal("stored a JSON array as calendar terms")
	}
}

func openCalendarTestDB(t *testing.T) (Register, *sql.DB) {
	t.Helper()

	r := At(t.TempDir())
	if err := r.Setup(t.Context()); err != nil {
		t.Fatal(err)
	}

	db, err := sqlite.OpenExisting(t.Context(), r.Database)
	if err != nil {
		t.Fatal(err)
	}

	t.Cleanup(func() { _ = db.Close() })

	return r, db
}

func writeCalendarTestFile(t *testing.T, path, content string) {
	t.Helper()

	if err := os.WriteFile(path, []byte(content), 0o600); err != nil {
		t.Fatal(err)
	}
}

func testCalendarSubmission(accession, form, content string) string {
	return fmt.Sprintf(`<SEC-DOCUMENT>%s.txt
<SEC-HEADER>submission
ACCESSION NUMBER: %s
CONFORMED SUBMISSION TYPE: %s
CENTRAL INDEX KEY: 0000000123
FILED AS OF DATE: 20260801
</SEC-HEADER>
<DOCUMENT>
<TYPE>%s
<SEQUENCE>1
<FILENAME>report.htm
<TEXT>
<html><body><p>%s</p></body></html>
</TEXT>
</DOCUMENT>
</SEC-DOCUMENT>
`, accession, accession, form, form, content)
}

func TestCalendarScopeKeepsSetMembersAndExplicitIssuers(t *testing.T) {
	dir := appdata.Dir(t.TempDir())
	if err := os.Mkdir(dir.Path("sets"), 0o750); err != nil {
		t.Fatal(err)
	}

	writeCalendarTestFile(t, dir.Path("sets", "example.json"), `{
 "name":"example","as_of":"2026-10-01","source":"fixture",
 "members":[{"cik":"0000000001","ticker":"AAA","name":"Example"}]
 }`)

	scope, err := NewCalendarScope(dir, "2026-01-01", "example", []string{"2", "3"})
	if err != nil || !slices.Equal(scope.CIKs, []string{"0000000001", "0000000002", "0000000003"}) {
		t.Fatalf("scope: %+v, %v", scope, err)
	}

	if _, err := NewCalendarScope(dir, "2026-01-01", "example", []string{"2", "bad"}); err == nil || !strings.Contains(err.Error(), "CIK") {
		t.Fatalf("invalid extra issuer: %v", err)
	}
}
