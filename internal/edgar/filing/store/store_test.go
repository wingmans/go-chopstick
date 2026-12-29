package store

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"wingmans/chopstick/internal/edgar/parser"

	filingview "wingmans/chopstick/internal/edgar/filing"
	dividendview "wingmans/chopstick/internal/edgar/filing/dividend"
)

func testStore(t *testing.T) *Store {
	t.Helper()

	store, err := Initialize(context.Background(), filepath.Join(t.TempDir(), "analysis.db"))
	if err != nil {
		t.Fatal(err)
	}

	t.Cleanup(func() { _ = store.Close() })

	return store
}

func TestFilingViewRoundTripAndReplacement(t *testing.T) {
	store := testStore(t)
	view := filingview.View{
		SchemaVersion: filingview.SchemaVersion,
		Metadata: filingview.Metadata{
			CIK: "789019", Accession: "0000000001", FormType: "10-Q",
			FilingDate: "2026-09-30", Company: "Example Corp.",
		},
		Counts: filingview.Counts{Facts: 3, Status: "complete"},
	}

	if err := store.SaveFilingView(t.Context(), view); err != nil {
		t.Fatal(err)
	}

	view.Counts.Facts = 4
	if err := store.SaveFilingView(t.Context(), view); err != nil {
		t.Fatal(err)
	}

	got, err := store.LoadFilingView(t.Context(), "0000789019", view.Metadata.Accession)
	if err != nil {
		t.Fatal(err)
	}

	if got.Metadata.CIK != "0000789019" || got.Counts.Facts != 4 {
		t.Fatalf("unexpected filing view: %+v", got)
	}

	exists, err := store.HasFilingView(t.Context(), "789019", view.Metadata.Accession)
	if err != nil || !exists {
		t.Fatalf("materialized filing view: exists=%v error=%v", exists, err)
	}

	exists, err = store.HasFilingView(t.Context(), "789019", "missing")
	if err != nil || exists {
		t.Fatalf("missing filing view: exists=%v error=%v", exists, err)
	}
}

func TestFilingViewStatusConstraint(t *testing.T) {
	store := testStore(t)
	ctx := t.Context()
	view := filingview.View{
		SchemaVersion: filingview.SchemaVersion,
		Metadata: filingview.Metadata{
			CIK: "789019", Accession: "0000000001", FormType: "10-Q", FilingDate: "2026-09-30",
		},
	}

	for _, status := range []string{parser.ParseComplete, parser.ParseNoXBRL, parser.ParseUnsupported, parser.ParsePartial} {
		view.Counts.Status = status
		if err := store.SaveFilingView(ctx, view); err != nil {
			t.Fatalf("save filing view with status %q: %v", status, err)
		}

		reusable, err := store.HasReusableFilingView(ctx, view.Metadata.CIK, view.Metadata.Accession, view.SourcePath)
		if want := status != parser.ParsePartial; err != nil || reusable != want {
			t.Errorf("reuse filing view with status %q = %t, %v, want %t", status, reusable, err, want)
		}
	}

	for _, status := range []string{"", "failed"} {
		view.Counts.Status = status

		err := store.SaveFilingView(ctx, view)
		if err == nil || !strings.Contains(err.Error(), "CHECK constraint failed: chk_filing_views_status") {
			t.Errorf("save filing view with status %q = %v, want status constraint failure", status, err)
		}
	}
}

func TestFilingListsReadOnlyTheRequiredData(t *testing.T) {
	store := testStore(t)
	ctx := t.Context()

	for _, item := range []filingview.Metadata{
		{CIK: "1", Accession: "annual", FormType: "10-K", FilingDate: "2026-02-01"},
		{CIK: "1", Accession: "amendment", FormType: "10-K/A", FilingDate: "2026-03-01"},
		{CIK: "1", Accession: "quarter", FormType: "10-Q", FilingDate: "2026-05-01"},
		{CIK: "2", Accession: "other", FormType: "10-K", FilingDate: "2026-04-01"},
		{CIK: "3", Accession: "older", FormType: "10-Q", FilingDate: "2025-05-01"},
	} {
		if err := store.SaveFilingView(ctx, filingview.View{
			Metadata: item, Counts: filingview.Counts{Facts: 4, Status: "complete"},
		}); err != nil {
			t.Fatal(err)
		}
	}

	if _, err := store.db.ExecContext(ctx, `UPDATE filing_views SET payload = ?
		WHERE accession IN ('quarter', 'other')`, []byte("broken")); err != nil {
		t.Fatal(err)
	}

	rows, err := store.ListFilingSummaries(ctx, FilingFilter{
		CIKs: []string{"1", "3"}, FormType: "10-q", DatePrefix: "2026",
	})
	if err != nil || len(rows) != 1 || rows[0].Metadata.Accession != "quarter" ||
		rows[0].Status != "complete" || rows[0].Facts != 4 {
		t.Fatalf("filing summaries = %+v, %v", rows, err)
	}

	views, err := store.ListAnnualFilingViews(ctx, "1")
	if err != nil || len(views) != 2 || views[0].Metadata.Accession != "amendment" ||
		views[1].Metadata.Accession != "annual" {
		t.Fatalf("annual filing views = %+v, %v", views, err)
	}
}

func TestDividendViewRoundTripAndIndexes(t *testing.T) {
	store := testStore(t)
	view := dividendview.View{
		SchemaVersion: dividendview.SchemaVersion,
		CIK:           "789019",
		Company:       "Example Corp.",
		Events: []dividendview.Event{{
			ID: "event-1", PayableDate: "2026-10-01", AmountPerShare: "0.50",
			Type: "cash_common", Status: "announced", Confidence: "high",
		}},
		Observations: []dividendview.Observation{
			{
				Kind: "cash_paid", Period: "2026-09-30", ContextID: "ctx-1",
				ContextStart: "2026-01-01", ContextEnd: "2026-09-30", Value: "100",
				Accession: "0000000001", FormType: "10-Q", FilingDate: "2026-09-30",
			},
			{
				Kind: "cash_paid", Period: "2026-09-30", ContextID: "ctx-2",
				ContextStart: "2025-01-01", ContextEnd: "2026-09-30", Value: "200",
				Accession: "0000000001", FormType: "10-Q", FilingDate: "2026-09-30",
			},
		},
	}

	if err := store.SaveDividendView(t.Context(), view); err != nil {
		t.Fatal(err)
	}

	got, err := store.LoadDividendView(t.Context(), "0000789019")
	if err != nil {
		t.Fatal(err)
	}

	if got.CIK != "0000789019" || len(got.Events) != 1 || len(got.Observations) != 2 {
		t.Fatalf("unexpected dividend view: %+v", got)
	}
}

func TestDividendProjectionKeysAreScopedToIssuer(t *testing.T) {
	store := testStore(t)
	ctx := t.Context()

	view := dividendview.View{
		SchemaVersion: dividendview.SchemaVersion,
		Events:        []dividendview.Event{{ID: "event"}},
		Observations:  []dividendview.Observation{{Accession: "filing", Value: "1"}},
	}
	for _, cik := range []string{"1", "2"} {
		view.CIK = cik
		if err := store.SaveDividendView(ctx, view); err != nil {
			t.Fatal(err)
		}
	}

	if _, err := store.db.ExecContext(ctx, `DELETE FROM dividend_views WHERE cik = '0000000001'`); err != nil {
		t.Fatal(err)
	}

	var events, observations int
	if err := store.db.QueryRowContext(ctx, `SELECT
		(SELECT count(*) FROM dividend_events WHERE cik = '0000000002'),
		(SELECT count(*) FROM dividend_observations WHERE cik = '0000000002')`,
	).Scan(&events, &observations); err != nil {
		t.Fatal(err)
	}

	if events != 1 || observations != 1 {
		t.Fatalf("remaining issuer has %d events and %d observations", events, observations)
	}

	if err := store.db.QueryRowContext(ctx, `SELECT count(*) FROM dividend_events`).Scan(&events); err != nil {
		t.Fatal(err)
	}

	if err := store.db.QueryRowContext(ctx, `SELECT count(*) FROM dividend_observations`).Scan(&observations); err != nil {
		t.Fatal(err)
	}

	if events != 1 || observations != 1 {
		t.Fatalf("cascade left %d events and %d observations, want one of each", events, observations)
	}
}

func TestDividendViewFailureRollsBackAllRows(t *testing.T) {
	store := testStore(t)
	view := dividendview.View{
		SchemaVersion: dividendview.SchemaVersion,
		CIK:           "789019",
		Events: []dividendview.Event{
			{ID: "duplicate", Type: "cash_common", Status: "announced", Confidence: "high"},
			{ID: "duplicate", Type: "cash_common", Status: "announced", Confidence: "high"},
		},
	}

	if err := store.SaveDividendView(t.Context(), view); err == nil {
		t.Fatal("expected duplicate event failure")
	}

	if _, err := store.LoadDividendView(t.Context(), "0000789019"); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("failed transaction error = %v, want os.ErrNotExist", err)
	}

	if _, err := store.LoadDividendView(t.Context(), "0000789019"); err == nil {
		t.Fatal("failed transaction left a dividend view behind")
	}
}

func TestSaveViewsRollsBackDividendReplacementOnFilingError(t *testing.T) {
	store := testStore(t)
	ctx := t.Context()
	filing := filingview.View{
		Metadata: filingview.Metadata{CIK: "1", Accession: "filing"},
		Counts:   filingview.Counts{Status: "complete"},
	}

	dividends := dividendview.View{CIK: "1", Events: []dividendview.Event{{ID: "original"}}}
	if err := store.SaveViews(ctx, filing, &dividends); err != nil {
		t.Fatal(err)
	}

	filing.Counts.Status = "invalid"
	dividends.Events[0].ID = "replacement"

	if err := store.SaveViews(ctx, filing, &dividends); err == nil {
		t.Fatal("expected invalid filing status to fail")
	}

	got, err := store.LoadDividendView(ctx, "1")
	if err != nil || len(got.Events) != 1 || got.Events[0].ID != "original" {
		t.Fatalf("dividend view after failed replacement = %+v, %v", got, err)
	}

	var id string
	if err := store.db.QueryRowContext(ctx, `SELECT id FROM dividend_events`).Scan(&id); err != nil || id != "original" {
		t.Fatalf("queryable dividend event after failed replacement = %q, %v", id, err)
	}
}
