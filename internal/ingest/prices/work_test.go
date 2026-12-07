package prices

import (
	"database/sql"
	"errors"
	"path/filepath"
	"testing"
	"time"

	pricestore "wingman.com/chopstick/internal/ingest/prices/internal/store"
)

func TestWorkLifecycle(t *testing.T) {
	store, _ := workTestStore(t)
	ctx := t.Context()
	now := time.Date(2026, 10, 26, 12, 0, 0, 0, time.UTC)
	from := mustDate(t, "2020-01-01")
	through := mustDate(t, "2026-10-23")
	security := pricestore.Security{
		CIK: "0000789019", Symbol: "MSFT", Name: "Microsoft Corporation",
	}

	if err := store.RegisterSecurities(
		ctx, "yahoo", []pricestore.Security{security}, now,
	); err != nil {
		t.Fatalf("register security: %v", err)
	}

	work := requireWork(t, store, security, from, through, pricestore.WorkBootstrap)

	claimed, err := store.Claim(ctx, work, now, now.Add(time.Hour))
	if err != nil || !claimed {
		t.Fatalf("claim bootstrap: claimed=%v error=%v", claimed, err)
	}

	prices := []pricestore.Price{
		{
			Date: mustDate(t, "2020-01-02"), Open: new(10.0),
			Close: 11, AdjustedClose: 9,
		},
		{
			Date: through, Open: new(20.0), Close: 21,
			AdjustedClose: 19,
		},
	}
	actions := []pricestore.CorporateAction{{
		SourceID: "dividend:1",
		Date:     mustDate(t, "2024-02-14"),
		Type:     "dividend",
		Amount:   0.75,
	}}

	changed, err := store.SaveSyncResult(ctx, work, prices, actions, now)
	if err != nil {
		t.Fatalf("save bootstrap: %v", err)
	}

	if !changed {
		t.Fatal("bootstrap did not report its corporate action")
	}

	if pending := readPendingWork(t, store, security, from, through); len(pending) != 0 {
		t.Fatalf("pending work after bootstrap = %+v", pending)
	}

	nextThrough := mustDate(t, "2026-10-26")

	work = requireWork(t, store, security, from, nextThrough, pricestore.WorkIncremental)
	if got := work.From.Format(dateLayout); got != "2026-10-23" {
		t.Fatalf("incremental start = %s, want 2026-10-23", got)
	}

	newAction := pricestore.CorporateAction{
		SourceID: "dividend:2",
		Date:     mustDate(t, "2026-10-26"),
		Type:     "dividend",
		Amount:   0.80,
	}

	changed, err = store.SaveSyncResult(ctx, work, []pricestore.Price{{
		Date: nextThrough, Open: new(21.0), Close: 22, AdjustedClose: 20,
	}}, []pricestore.CorporateAction{newAction}, now)
	if err != nil || !changed {
		t.Fatalf("save incremental: changed=%v error=%v", changed, err)
	}

	work = requireWork(t, store, security, from, nextThrough, pricestore.WorkReconcile)
	if !work.From.Equal(from) {
		t.Fatalf("reconciliation starts at %s, want %s", work.From, from)
	}

	if err := store.QueueRepair(
		ctx, "yahoo", security, mustDate(t, "2024-03-01"),
		mustDate(t, "2024-03-08"), now,
	); err != nil {
		t.Fatalf("queue covered repair: %v", err)
	}

	_, err = store.SaveSyncResult(ctx, work, prices, append(actions, newAction), now)
	if err != nil {
		t.Fatalf("save reconciliation: %v", err)
	}

	if pending := readPendingWork(t, store, security, from, nextThrough); len(pending) != 0 {
		t.Fatalf("pending work after reconciliation = %+v", pending)
	}

	olderFrom := mustDate(t, "2019-01-01")

	work = requireWork(
		t, store, security, olderFrom, nextThrough, pricestore.WorkBootstrap,
	)
	if !work.From.Equal(olderFrom) {
		t.Fatalf("historical backfill starts at %s, want %s", work.From, olderFrom)
	}
}

func TestRepairFailureAndDataLossRemainDetectable(t *testing.T) {
	store, path := workTestStore(t)
	ctx := t.Context()
	now := time.Date(2026, 10, 26, 12, 0, 0, 0, time.UTC)
	from := mustDate(t, "2020-01-01")
	through := mustDate(t, "2026-10-23")
	security := pricestore.Security{CIK: "0000320193", Symbol: "AAPL", Name: "Apple Inc."}

	if err := store.RegisterSecurities(
		ctx, "yahoo", []pricestore.Security{security}, now,
	); err != nil {
		t.Fatalf("register security: %v", err)
	}

	work := requireWork(t, store, security, from, through, pricestore.WorkBootstrap)
	if _, err := store.SaveSyncResult(ctx, work, []pricestore.Price{{
		Date: through, Open: new(10.0), Close: 11, AdjustedClose: 9,
	}}, nil, now); err != nil {
		t.Fatalf("save bootstrap: %v", err)
	}

	repairFrom := mustDate(t, "2024-03-01")
	repairThrough := mustDate(t, "2024-03-08")

	if err := store.QueueRepair(
		ctx, "yahoo", security, repairFrom, repairThrough, now,
	); err != nil {
		t.Fatalf("queue repair: %v", err)
	}

	work = requireWork(t, store, security, from, through, pricestore.WorkRepair)
	if !work.From.Equal(repairFrom) || !work.Through.Equal(repairThrough) {
		t.Fatalf("repair range = %s through %s", work.From, work.Through)
	}

	runner := syncRunner{Store: store, Now: func() time.Time { return now }}
	if err := runner.fail(ctx, work, errors.New("temporary failure"), &syncSummary{}); err != nil {
		t.Fatalf("record failure: %v", err)
	}

	work = requireWork(t, store, security, from, through, pricestore.WorkRepair)
	if work.FailureCount != 1 || !work.EligibleAt.Equal(now.Add(time.Minute)) {
		t.Fatalf("failed work = %+v", work)
	}

	connection, err := sql.Open("sqlite3", path)
	if err != nil {
		t.Fatal(err)
	}

	t.Cleanup(func() { _ = connection.Close() })

	if _, err := connection.ExecContext(ctx, `DELETE FROM market_prices
		WHERE provider = 'yahoo' AND symbol = ?`, security.Symbol); err != nil {
		t.Fatalf("delete prices: %v", err)
	}

	work = requireWork(t, store, security, from, through, pricestore.WorkBootstrap)
	if work.FailureCount != 1 {
		t.Fatalf("bootstrap after data loss lost failure state: %+v", work)
	}
}

func requireWork(
	t *testing.T,
	store *pricestore.Store,
	security pricestore.Security,
	from time.Time,
	through time.Time,
	kind pricestore.WorkKind,
) pricestore.WorkItem {
	t.Helper()

	items := readPendingWork(t, store, security, from, through)
	if len(items) != 1 || items[0].Kind != kind {
		t.Fatalf("pending work = %+v, want one %s item", items, kind)
	}

	return items[0]
}

func readPendingWork(
	t *testing.T,
	store *pricestore.Store,
	security pricestore.Security,
	from time.Time,
	through time.Time,
) []pricestore.WorkItem {
	t.Helper()

	items, err := pendingWork(
		t.Context(), store, "yahoo", []pricestore.Security{security}, from, through,
	)
	if err != nil {
		t.Fatalf("plan work: %v", err)
	}

	return items
}

func workTestStore(t *testing.T) (*pricestore.Store, string) {
	t.Helper()

	path := filepath.Join(t.TempDir(), "market.db")

	store, err := pricestore.Initialize(t.Context(), path)
	if err != nil {
		t.Fatal(err)
	}

	t.Cleanup(func() { _ = store.Close() })

	return store, path
}
