package store

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"testing"

	filingview "wingman.com/chopstick/internal/edgar/filing"
	dividendview "wingman.com/chopstick/internal/edgar/filing/dividend"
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
