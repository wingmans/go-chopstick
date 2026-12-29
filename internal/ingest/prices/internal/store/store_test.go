package store

import (
	"context"
	"database/sql"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestRegisterSecuritiesUpdatesIssuerMetadata(t *testing.T) {
	store := testStore(t)
	ctx := t.Context()
	now := time.Date(2026, 11, 23, 12, 0, 0, 0, time.UTC)
	from := testDate(t, "2020-01-01")
	through := testDate(t, "2026-11-20")
	original := Security{
		CIK: "0000034088", Symbol: "XOM", Name: "Exxon Mobil Corporation",
	}

	if err := store.RegisterSecurities(
		ctx, "yahoo", []Security{original}, now,
	); err != nil {
		t.Fatalf("register original security: %v", err)
	}

	work := WorkItem{
		Provider: "yahoo",
		Security: original,
		Kind:     WorkBootstrap,
		From:     from,
		Through:  through,
	}
	if _, err := store.SaveSyncResult(ctx, work, []Price{{
		Date: through, Open: new(10.0), Close: 11, AdjustedClose: 9,
	}}, nil, now); err != nil {
		t.Fatalf("save original security: %v", err)
	}

	transitioned := []Security{{
		CIK: "0002115436", Symbol: "XOM", Name: "ExxonMobil Holdings Corp",
	}}
	// Model a separately approved change already applied to the stored mapping.
	if _, err := store.db.ExecContext(ctx,
		"UPDATE securities SET cik = ? WHERE provider = 'yahoo' AND symbol = ?",
		transitioned[0].CIK, original.Symbol); err != nil {
		t.Fatal(err)
	}

	if err := store.RegisterSecurities(
		ctx, "yahoo", transitioned, now.Add(time.Hour),
	); err != nil {
		t.Fatalf("register transitioned security: %v", err)
	}

	state, err := store.ReadSyncState(ctx, "yahoo", original.Symbol)
	if err != nil {
		t.Fatal(err)
	}

	if !state.BootstrapComplete || !state.HasPrices || state.CoveredFrom != from.Format(dateLayout) ||
		state.CoveredThrough != through.Format(dateLayout) || state.ReconciliationRequired || state.RepairPending {
		t.Fatalf("sync state after issuer transition = %+v", state)
	}

	var cik, name string
	if err := store.db.QueryRowContext(ctx, `SELECT cik, name
		FROM securities
		WHERE provider = 'yahoo' AND symbol = ?`,
		original.Symbol,
	).Scan(&cik, &name); err != nil {
		t.Fatalf("read transitioned security: %v", err)
	}

	if cik != transitioned[0].CIK {
		t.Fatalf("transitioned security CIK = %q", cik)
	}

	if name != "ExxonMobil Holdings Corp" {
		t.Fatalf("transitioned security name = %q", name)
	}
}

func TestClaimExpiresLegacyAndCurrentLeases(t *testing.T) {
	store := testStore(t)
	ctx := t.Context()
	now := time.Date(2026, 11, 23, 12, 0, 0, 0, time.UTC)

	item := WorkItem{
		Provider: "yahoo",
		Security: Security{CIK: "0000034088", Symbol: "XOM", Name: "Exxon Mobil"},
	}
	if err := store.RegisterSecurities(ctx, item.Provider, []Security{item.Security}, now); err != nil {
		t.Fatal(err)
	}

	_, err := store.db.ExecContext(ctx, `INSERT INTO sync_states
		(provider, symbol, lease_expires_at, updated_at) VALUES (?, ?, ?, ?)`,
		item.Provider, item.Security.Symbol, now.Format(time.RFC3339Nano), now.Format(time.RFC3339Nano))
	if err != nil {
		t.Fatal(err)
	}

	state, err := store.ReadSyncState(ctx, item.Provider, item.Security.Symbol)
	if err != nil || !state.LeaseUntil.Equal(now) {
		t.Fatalf("legacy lease expiry = %v, %v", state.LeaseUntil, err)
	}

	for _, check := range []struct {
		elapsed time.Duration
		claimed bool
	}{
		{elapsed: time.Nanosecond, claimed: true},
		{elapsed: 2 * time.Nanosecond, claimed: false},
		{elapsed: 3 * time.Nanosecond, claimed: true},
	} {
		current := now.Add(check.elapsed)

		claimed, err := store.Claim(ctx, item, current, current.Add(2*time.Nanosecond))
		if err != nil || claimed != check.claimed {
			t.Fatalf("claim at +%s = %t, %v, want %t", check.elapsed, claimed, err, check.claimed)
		}
	}
}

func TestMarketSetupRejectsIncompatibleSchema(t *testing.T) {
	t.Parallel()

	path := filepath.Join(t.TempDir(), "market.db")

	database, err := sql.Open("sqlite3", path)
	if err != nil {
		t.Fatalf("open old database: %v", err)
	}

	if _, err := database.ExecContext(t.Context(), `CREATE TABLE
		sync_states (provider TEXT NOT NULL)`); err != nil {
		t.Fatalf("create old database: %v", err)
	}

	if err := database.Close(); err != nil {
		t.Fatalf("close old database: %v", err)
	}

	_, err = Initialize(t.Context(), path)
	if err == nil || !strings.Contains(err.Error(), "has no column named symbol") {
		t.Fatalf("initialize incompatible market database = %v, want missing symbol column", err)
	}
}

func TestMarketSchemaRecordsCurrentVersion(t *testing.T) {
	t.Parallel()

	path := filepath.Join(t.TempDir(), "market.db")

	store, err := Initialize(t.Context(), path)
	if err != nil {
		t.Fatal(err)
	}

	if err := store.Close(); err != nil {
		t.Fatal(err)
	}

	database, err := sql.Open("sqlite3", path)
	if err != nil {
		t.Fatal(err)
	}

	t.Cleanup(func() { _ = database.Close() })

	var version int
	if err := database.QueryRowContext(
		t.Context(),
		"PRAGMA user_version",
	).Scan(&version); err != nil {
		t.Fatal(err)
	}

	if version != 1 {
		t.Fatalf("schema version = %d, want 1", version)
	}
}

func TestSaveAllowsMissingPriceOpen(t *testing.T) {
	store := testStore(t)
	now := time.Date(2026, 10, 27, 0, 0, 0, 0, time.UTC)
	security := Security{CIK: "0000789019", Symbol: "MSFT", Name: "Microsoft"}

	if err := store.RegisterSecurities(
		t.Context(), "yahoo", []Security{security}, now,
	); err != nil {
		t.Fatal(err)
	}

	item := WorkItem{
		Provider: "yahoo",
		Security: security,
		Kind:     WorkBootstrap,
		From:     testDate(t, "2026-10-23"),
		Through:  testDate(t, "2026-10-26"),
	}

	if _, err := store.SaveSyncResult(t.Context(), item, []Price{{
		Date:          item.Through,
		Close:         12,
		AdjustedClose: 10,
	}}, nil, now); err != nil {
		t.Fatalf("save nullable open: %v", err)
	}

	var nullOpens int
	if err := store.db.QueryRowContext(t.Context(), `SELECT COUNT(*)
		FROM prices WHERE open IS NULL`).Scan(&nullOpens); err != nil {
		t.Fatal(err)
	}

	if nullOpens != 1 {
		t.Fatalf("null opens = %d, want 1", nullOpens)
	}
}

func testStore(t *testing.T) *Store {
	t.Helper()

	store, err := Initialize(
		context.Background(), filepath.Join(t.TempDir(), "market.db"),
	)
	if err != nil {
		t.Fatalf("open store: %v", err)
	}

	t.Cleanup(func() { _ = store.Close() })

	return store
}

func testDate(t *testing.T, value string) time.Time {
	t.Helper()

	parsed, err := time.Parse(dateLayout, value)
	if err != nil {
		t.Fatalf("parse date: %v", err)
	}

	return parsed
}
