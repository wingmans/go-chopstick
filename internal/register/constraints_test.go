package register

import (
	"strings"
	"testing"
	"wingmans/chopstick/internal/platform/sqlite"
)

func TestRegisterListingAndAssociationConstraints(t *testing.T) {
	ctx := t.Context()

	store := At(t.TempDir())
	if err := store.Setup(ctx); err != nil {
		t.Fatal(err)
	}

	db, err := sqlite.OpenExisting(ctx, store.Database)
	if err != nil {
		t.Fatal(err)
	}

	t.Cleanup(func() { _ = db.Close() })

	_, err = db.ExecContext(ctx, `
INSERT INTO entities (id, name, lei, source) VALUES ('issuer', 'Company', '', 'source');
INSERT INTO securities (id, isin, cusip, figi, kind, share_class, first_seen_on,
                        source, underlying_units, depositary_units, underlying_source)
VALUES ('security', 'US02079K3059', '', '', 'common stock', '', '2024-02-29', 'source', 0, 0, '');
INSERT INTO listings (id, security_id, ticker, mic, figi, valid_from, valid_to, source)
VALUES ('listing', 'security', 'GOOGL', 'XNAS', '', '2024-02-29', '', 'source');
INSERT INTO associations (id, security_id, entity_id, cik, role, status, valid_from, valid_to, verified_on, source)
VALUES ('association', 'security', 'issuer', '0001652044', 'issuer', 'candidate', '2024-02-29', '', '', 'source');
UPDATE associations SET status = 'confirmed';`)
	if err != nil {
		t.Fatalf("store valid Register rows: %v", err)
	}

	var summaryType string

	err = db.QueryRowContext(ctx, "SELECT typeof(summary) FROM securities WHERE id = 'security'").Scan(&summaryType)
	if err != nil || summaryType != "null" {
		t.Fatalf("new security summary should be NULL: type=%q err=%v", summaryType, err)
	}

	for _, change := range []struct {
		statement  string
		constraint string
	}{
		{"UPDATE listings SET valid_from = ?, valid_to = ?", "chk_listings_valid_period"},
		{"UPDATE associations SET valid_from = ?, valid_to = ?", "chk_associations_valid_period"},
	} {
		for _, period := range []struct {
			from, to string
			valid    bool
		}{
			{"2024-02-29", "2024-03-01", true},
			{"2024-02-29", "", true},
			{"2024-02-29", "2024-02-29", false},
			{"2024-03-01", "2024-02-29", false},
			{"", "", false},
			{"0000-01-01", "", false},
			{"2024-02-30", "", false},
			{"2024-02-29", "2024-03-01T00:00:00Z", false},
		} {
			_, err := db.ExecContext(ctx, change.statement, period.from, period.to)
			if period.valid {
				if err != nil {
					t.Errorf("%s with %q, %q: %v", change.statement, period.from, period.to, err)
				}

				continue
			}

			if err == nil || !strings.Contains(err.Error(), "CHECK constraint failed: "+change.constraint) {
				t.Errorf("%s with %q, %q = %v, want %s violation", change.statement, period.from, period.to, err, change.constraint)
			}
		}
	}

	_, err = db.ExecContext(ctx, `UPDATE associations SET status = 'unresolved'`)
	if err == nil || !strings.Contains(err.Error(), "CHECK constraint failed: chk_associations_status") {
		t.Fatalf("store unresolved association = %v, want status constraint failure", err)
	}
}
