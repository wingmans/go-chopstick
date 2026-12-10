package store

import (
	"path/filepath"
	"strings"
	"testing"
	"wingmans/chopstick/internal/edgar/ownership"
)

func TestOwnershipBooleanConstraints(t *testing.T) {
	ctx := t.Context()

	store, err := Initialize(ctx, filepath.Join(t.TempDir(), "ownership.db"))
	if err != nil {
		t.Fatal(err)
	}

	t.Cleanup(func() { _ = store.Close() })

	institutional := new13FHR("0000000001-26-000001", "2026-02-15", "")
	institutional.InstitutionalSummary = &ownership.InstitutionalSummary{EntryCount: "0", TotalValue: "0"}

	if err := store.Save(ctx, institutional); err != nil {
		t.Fatal(err)
	}

	insider := ownership.Filing{
		Accession: "0000000001-26-000002", FormType: "4", Family: ownership.FamilyInsider,
		FilingDate: "2026-02-15", ParserVersion: ownership.ParserVersion,
		Parties: []ownership.Party{
			{Key: "issuer", CIK: "100", Name: "Issuer", Role: "issuer"},
			{Key: "owner", CIK: "200", Name: "Owner", Role: "reporting_owner"},
		},
		Securities: []ownership.Security{{
			Key: "stock", IssuerKey: "issuer", Title: "Common Stock", Kind: "non_derivative",
		}},
		InsiderHoldings: []ownership.InsiderHolding{{
			Row: 1, IssuerKey: "issuer", OwnerKey: "owner", SecurityKey: "stock", Amount: "10",
		}},
		InsiderTransactions: []ownership.InsiderTransaction{{
			Row: 1, IssuerKey: "issuer", OwnerKey: "owner", SecurityKey: "stock", EquitySwapInvolved: "Y",
		}},
	}
	if err := store.Save(ctx, insider); err != nil {
		t.Fatal(err)
	}

	for _, statement := range []string{
		"UPDATE filings SET is_amendment = ?",
		"UPDATE filing_parties SET is_director = ?",
		"UPDATE filing_parties SET is_officer = ?",
		"UPDATE filing_parties SET is_ten_percent_owner = ?",
		"UPDATE filing_parties SET is_other = ?",
		"UPDATE institutional_summaries SET has_confidential_omissions = ?",
		"UPDATE insider_holdings SET is_derivative = ?",
		"UPDATE insider_transactions SET is_derivative = ?",
	} {
		for _, flag := range []int{0, 1} {
			if _, err := store.db.ExecContext(ctx, statement, flag); err != nil {
				t.Errorf("%s with %d: %v", statement, flag, err)
			}
		}

		_, err := store.db.ExecContext(ctx, statement, 2)
		if err == nil || !strings.Contains(err.Error(), "CHECK constraint failed") {
			t.Errorf("%s with 2 = %v, want CHECK constraint failure", statement, err)
		}
	}
}
