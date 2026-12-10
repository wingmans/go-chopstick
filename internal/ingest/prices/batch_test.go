package prices

import (
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	pricestore "wingmans/chopstick/internal/ingest/prices/internal/store"
)

func TestCSVBatchStoreRoundTrip(t *testing.T) {
	store, err := newCSVBatchStore(t.TempDir())
	if err != nil {
		t.Fatalf("create CSV batch store: %v", err)
	}

	item := pricestore.WorkItem{
		Security: pricestore.Security{
			CIK: "0000789019", Symbol: "MSFT", Name: "Microsoft",
		},
		Kind:    pricestore.WorkBootstrap,
		From:    mustDate(t, "2024-01-01"),
		Through: mustDate(t, "2024-12-31"),
	}
	prices := []pricestore.Price{
		{
			Date:          mustDate(t, "2024-01-02"),
			Open:          new(10.25),
			High:          new(12.0),
			Low:           new(10.0),
			Volume:        new(int64(0)),
			Close:         11.5,
			AdjustedClose: 9.75,
		},
		{
			Date:          mustDate(t, "2024-01-03"),
			Close:         12,
			AdjustedClose: 10,
		},
	}
	actions := []pricestore.CorporateAction{
		{
			SourceID: "dividend:1",
			Date:     mustDate(t, "2024-02-14"),
			Type:     "dividend",
			Amount:   0.75,
		},
		{
			SourceID:    "split:1",
			Date:        mustDate(t, "2024-06-01"),
			Type:        "split",
			Numerator:   2,
			Denominator: 1,
		},
	}

	path, err := store.Write(t.Context(), item, prices, actions)
	if err != nil {
		t.Fatalf("write CSV batch: %v", err)
	}

	wantPath := filepath.Join(
		store.root, "MSFT", "bootstrap_2024-01-01_2024-12-31.csv",
	)
	if path != wantPath {
		t.Fatalf("batch path = %q, want %q", path, wantPath)
	}

	contents, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("read CSV batch file: %v", err)
	}

	if !strings.HasPrefix(string(contents),
		"record_type,symbol,date,currency,open,close,adjusted_close,") {
		t.Fatalf("unexpected CSV batch header: %q", contents)
	}

	gotPrices, gotActions, err := store.Read(t.Context(), item, path)
	if err != nil {
		t.Fatalf("read CSV batch: %v", err)
	}

	if !reflect.DeepEqual(gotPrices, prices) {
		t.Fatalf("round-trip prices = %+v", gotPrices)
	}

	if len(gotActions) != 2 || gotActions[0] != actions[0] ||
		gotActions[1] != actions[1] {
		t.Fatalf("round-trip actions = %+v", gotActions)
	}
}

func TestReadsRetainedPriceBatchWithoutBarDetails(t *testing.T) {
	store, err := newCSVBatchStore(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}

	path := filepath.Join(store.root, "old.csv")
	if err := os.WriteFile(path, []byte(
		"record_type,symbol,date,currency,open,close,adjusted_close,action_type,amount,numerator,denominator,source_id\n"+
			"price,MSFT,2024-01-02,USD,10.25,11.5,9.75,,,,,\n",
	), 0o600); err != nil {
		t.Fatal(err)
	}

	item := pricestore.WorkItem{Security: pricestore.Security{Symbol: "MSFT"}}

	rows, _, err := store.Read(t.Context(), item, path)
	if err != nil {
		t.Fatal(err)
	}

	if len(rows) != 1 || rows[0].Close != 11.5 ||
		rows[0].High != nil || rows[0].Low != nil || rows[0].Volume != nil {
		t.Fatalf("unexpected legacy prices: %+v", rows)
	}
}

func TestCSVBatchStoreRejectsWrongIdentity(t *testing.T) {
	store, err := newCSVBatchStore(t.TempDir())
	if err != nil {
		t.Fatalf("create CSV batch store: %v", err)
	}

	item := pricestore.WorkItem{
		Security: pricestore.Security{
			CIK: "0000789019", Symbol: "MSFT", Name: "Microsoft",
		},
		Kind:    pricestore.WorkIncremental,
		From:    mustDate(t, "2024-01-02"),
		Through: mustDate(t, "2024-01-02"),
	}

	path, err := store.Write(t.Context(), item, []pricestore.Price{{
		Date:          item.From,
		Open:          new(10.0),
		Close:         11,
		AdjustedClose: 9,
	}}, nil)
	if err != nil {
		t.Fatalf("write CSV batch: %v", err)
	}

	wrongItem := item
	wrongItem.Security.Symbol = "AAPL"

	_, _, err = store.Read(t.Context(), wrongItem, path)
	if err == nil || !strings.Contains(err.Error(), "identity mismatch") {
		t.Fatalf("identity error = %v", err)
	}
}

func TestCSVBatchStoreRecoversContiguousPrefix(t *testing.T) {
	store, err := newCSVBatchStore(t.TempDir())
	if err != nil {
		t.Fatalf("create CSV batch store: %v", err)
	}

	security := pricestore.Security{
		CIK: "0000789019", Symbol: "MSFT", Name: "Microsoft",
	}
	bootstrap := pricestore.WorkItem{
		Security: security,
		Kind:     pricestore.WorkBootstrap,
		From:     mustDate(t, "2026-01-01"),
		Through:  mustDate(t, "2026-01-02"),
	}
	incremental := pricestore.WorkItem{
		Security: security,
		Kind:     pricestore.WorkIncremental,
		From:     mustDate(t, "2026-01-02"),
		Through:  mustDate(t, "2026-01-05"),
	}

	if _, err := store.Write(t.Context(), bootstrap, []pricestore.Price{{
		Date:          bootstrap.Through,
		Open:          new(10.0),
		Close:         11,
		AdjustedClose: 9,
	}}, nil); err != nil {
		t.Fatalf("write bootstrap: %v", err)
	}

	if _, err := store.Write(t.Context(), incremental, []pricestore.Price{{
		Date:          incremental.Through,
		Open:          new(12.0),
		High:          new(15.0),
		Low:           new(11.0),
		Volume:        new(int64(100)),
		Close:         13,
		AdjustedClose: 11,
	}}, nil); err != nil {
		t.Fatalf("write incremental: %v", err)
	}

	repair := incremental
	repair.Kind = pricestore.WorkRepair
	repair.From = repair.Through

	if _, err := store.Write(t.Context(), repair, []pricestore.Price{{
		Date: repair.Through, Close: 14, AdjustedClose: 12,
	}}, nil); err != nil {
		t.Fatalf("write repair: %v", err)
	}

	target := bootstrap
	target.Through = mustDate(t, "2026-01-10")

	recovery, err := store.Recover(t.Context(), target)
	if err != nil {
		t.Fatalf("recover CSV batches: %v", err)
	}

	if got := recovery.Through.Format(dateLayout); got != "2026-01-05" {
		t.Fatalf("recovered through = %s, want 2026-01-05", got)
	}

	if len(recovery.Paths) != 3 || len(recovery.Prices) != 2 {
		t.Fatalf("recovery = %+v", recovery)
	}

	if got := recovery.Prices[1]; got.Close != 14 || got.High != nil || got.Low != nil || got.Volume != nil {
		t.Fatalf("recovered repair = %+v, want the replacement observation", got)
	}

	replayed, err := store.readRetainedRows(t.Context(), repair)
	if err != nil || len(replayed.Prices) != 1 {
		t.Fatalf("reprocess date window = %+v, %v", replayed, err)
	}

	if got := replayed.Prices[0]; got.Close != 14 || got.High != nil || got.Low != nil || got.Volume != nil {
		t.Fatalf("reprocessed repair = %+v, want the replacement observation", got)
	}

	recovery, err = store.Recover(t.Context(), incremental)
	if err != nil || len(recovery.Paths) != 1 || !recovery.Through.Equal(incremental.Through) {
		t.Fatalf("incremental recovery = %+v, %v", recovery, err)
	}
}
