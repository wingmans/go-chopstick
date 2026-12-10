package store

import (
	"strings"
	"testing"
)

func TestMarketValueConstraints(t *testing.T) {
	ctx := t.Context()
	store := testStore(t)

	_, err := store.db.ExecContext(ctx, `
INSERT INTO securities (provider, symbol, cik, name, updated_at)
VALUES ('yahoo', 'MSFT', '0000789019', 'Microsoft', '');
INSERT INTO prices (provider, symbol, observation_date, currency, open, high,
                    low, close, adjusted_close, volume, updated_at)
VALUES ('yahoo', 'MSFT', '2026-11-23', 'USD', 12, 14, 10, 11, 11, 0, '');
INSERT INTO prices (provider, symbol, observation_date, currency, close, adjusted_close, updated_at)
VALUES ('yahoo', 'MSFT', '2026-11-24', 'USD', 11, 11, '');
INSERT INTO corporate_actions (provider, symbol, source_id, action_date, action_type, amount, updated_at)
VALUES ('yahoo', 'MSFT', 'dividend', '2026-11-23', 'dividend', 1, '');
INSERT INTO corporate_actions (provider, symbol, source_id, action_date,
                               action_type, numerator, denominator, updated_at)
VALUES ('yahoo', 'MSFT', 'split', '2026-11-24', 'split', 2, 1, '');
INSERT INTO sync_states (provider, symbol, is_reconciliation_required, updated_at)
VALUES ('yahoo', 'MSFT', 1, '');
INSERT INTO repairs (provider, symbol, from_date, through_date, created_at)
VALUES ('yahoo', 'MSFT', '2026-11-23', '2026-11-23', '');`)
	if err != nil {
		t.Fatalf("store valid market rows: %v", err)
	}

	for _, check := range []struct {
		constraint string
		statement  string
	}{
		{"chk_prices_open", `UPDATE prices SET open = 0, low = NULL`},
		{"chk_prices_close", `UPDATE prices SET close = 0, low = NULL`},
		{"chk_prices_adjusted_close", `UPDATE prices SET adjusted_close = 1e999`},
		{"chk_prices_high", `UPDATE prices SET high = 11.5`},
		{"chk_prices_low", `UPDATE prices SET low = 11.5`},
		{"chk_prices_volume", `UPDATE prices SET volume = -1`},
		{"chk_corporate_actions_values", `UPDATE corporate_actions SET action_type = 'unknown'`},
		{"chk_corporate_actions_values", `UPDATE corporate_actions SET amount = NULL WHERE source_id = 'dividend'`},
		{"chk_corporate_actions_values", `UPDATE corporate_actions SET amount = 0 WHERE source_id = 'dividend'`},
		{"chk_corporate_actions_values", `UPDATE corporate_actions SET amount = 1 WHERE source_id = 'split'`},
		{"chk_corporate_actions_values", `UPDATE corporate_actions SET numerator = 1 WHERE source_id = 'dividend'`},
		{"chk_corporate_actions_values", `UPDATE corporate_actions SET numerator = NULL WHERE source_id = 'split'`},
		{"chk_corporate_actions_values", `UPDATE corporate_actions SET denominator = 0 WHERE source_id = 'split'`},
		{"chk_sync_states_is_bootstrap_complete", `UPDATE sync_states SET is_bootstrap_complete = 2`},
		{"chk_sync_states_is_reconciliation_required", `UPDATE sync_states SET is_reconciliation_required = -1`},
		{"chk_sync_states_failure_count", `UPDATE sync_states SET failure_count = -1`},
		{"chk_repairs_date_range", `UPDATE repairs SET through_date = '2026-11-22'`},
	} {
		_, err := store.db.ExecContext(ctx, check.statement)
		if err == nil || !strings.Contains(err.Error(), "CHECK constraint failed: "+check.constraint) {
			t.Errorf("%s = %v, want %s violation", check.statement, err, check.constraint)
		}
	}
}
