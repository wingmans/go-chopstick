package store

import (
	"database/sql"
	"fmt"
	"path/filepath"
	"testing"
	"time"
	"wingmans/chopstick/internal/edgar/ownership"
)

func TestLatestCoverageOrdersMixedTimestamps(t *testing.T) {
	ctx := t.Context()

	store, err := Initialize(ctx, filepath.Join(t.TempDir(), "ownership.db"))
	if err != nil {
		t.Fatal(err)
	}

	t.Cleanup(func() { _ = store.Close() })

	const version = "test"
	if err := store.SaveCoverage(ctx, Coverage{
		Family: ownership.FamilyInsider, FromDate: "2025-01-01", ThroughDate: "2025-12-31",
		Version: version, Status: "pending",
	}); err != nil {
		t.Fatal(err)
	}

	pending, err := store.LatestCoverage(ctx, version)
	if err != nil || len(pending) != 1 || !pending[0].StartedAt.IsZero() || !pending[0].CompletedAt.IsZero() {
		t.Fatalf("pending coverage = %+v, %v, want zero start and completion", pending, err)
	}

	_, err = store.db.ExecContext(ctx, `INSERT INTO coverage_intervals (
		form_family, from_date, through_date, parser_version, expected_count, processed_count,
		failed_count, unsupported_count, coverage_status, started_at, completed_at
	) VALUES (?, '2026-01-01', '2026-12-08', ?, 0, 0, 0, 0, 'complete', NULL, '2026-12-09T12:00:00Z')`,
		ownership.FamilyInsider, version)
	if err != nil {
		t.Fatal(err)
	}

	completed := time.Date(2026, 12, 9, 12, 0, 0, 1, time.UTC)
	if err := store.SaveCoverage(ctx, Coverage{
		Family: ownership.FamilyInsider, FromDate: "2026-02-01", ThroughDate: "2026-12-09",
		Version: version, Status: "complete", CompletedAt: completed,
	}); err != nil {
		t.Fatal(err)
	}

	latest, err := store.LatestCoverage(ctx, version)
	if err != nil || len(latest) != 1 || !latest[0].CompletedAt.Equal(completed) {
		t.Fatalf("latest coverage = %+v, %v, want completion %v", latest, err, completed)
	}
}

func TestStoreBatchesInstitutionalPositions(t *testing.T) {
	t.Parallel()

	store, err := Initialize(t.Context(), filepath.Join(t.TempDir(), "ownership.db"))
	if err != nil {
		t.Fatal(err)
	}

	t.Cleanup(func() { _ = store.Close() })

	positions := make([]ownership.InstitutionalPosition, 0,
		institutionalPositionBatchSize+1)
	for index := range institutionalPositionBatchSize + 1 {
		positions = append(positions,
			position(fmt.Sprintf("%09d", index+1), fmt.Sprintf("Issuer %d", index+1)))
	}

	filing := new13FHR("0000000001-26-000099", "2026-02-01", "",
		positions...)
	if err := store.Save(t.Context(), filing); err != nil {
		t.Fatal(err)
	}

	count, err := store.RowCount(t.Context(), "institutional_positions")
	if err != nil {
		t.Fatal(err)
	}

	if count != int64(len(positions)) {
		t.Fatalf("institutional position count = %d, want %d", count,
			len(positions))
	}
}

func TestStoreSavesFilingIdempotently(t *testing.T) {
	t.Parallel()

	store, err := Initialize(t.Context(), filepath.Join(t.TempDir(), "ownership.db"))
	if err != nil {
		t.Fatal(err)
	}

	t.Cleanup(func() { _ = store.Close() })

	filing := ownership.Filing{
		Accession: "0000000001-26-000001", FormType: "4",
		Family: ownership.FamilyInsider, FilingDate: "2026-02-15",
		ReportDate: "2026-02-10", SourcePath: "cached.txt",
		SourceSHA256: "abc", ParserVersion: ownership.ParserVersion,
		Parties: []ownership.Party{
			{Key: "issuer", CIK: "100", Name: "Issuer", Role: "issuer"},
			{
				Key: "owner:1", CIK: "200", Name: "Owner",
				Role: "reporting_owner",
			},
		},
		Securities: []ownership.Security{{
			Key: "security:1", IssuerKey: "issuer", Title: "Common Stock",
			Class: "Common Stock", Kind: "non_derivative", Ticker: "EXM",
		}},
		InsiderTransactions: []ownership.InsiderTransaction{{
			Row: 1, IssuerKey: "issuer", OwnerKey: "owner:1",
			SecurityKey: "security:1", ReportDate: "2026-02-10",
			TransactionDate: "2026-02-09", TransactionCode: "S",
			Amount: "10", SharesAfter: "90", DirectOrIndirect: "D",
		}},
		Signatures: []ownership.Signature{{
			Name: "/s/ Owner", Date: "2026-02-10",
		}},
	}

	if err := store.Save(t.Context(), filing); err != nil {
		t.Fatal(err)
	}

	filing.InsiderTransactions[0].SharesAfter = "80"
	if err := store.Save(t.Context(), filing); err != nil {
		t.Fatal(err)
	}

	for _, table := range []string{
		"filings", "insider_transactions",
		"latest_insider_holdings", "signatures",
	} {
		count, err := store.RowCount(t.Context(), table)
		if err != nil {
			t.Fatal(err)
		}

		if count != 1 {
			t.Fatalf("%s count = %d", table, count)
		}
	}

	needed, err := store.NeedsImport(t.Context(), filing.Accession,
		ownership.ParserVersion)
	if err != nil || needed {
		t.Fatalf("NeedsImport() = %t, %v", needed, err)
	}
}

func TestReplaceFilingKeepsOtherIdentifierSources(t *testing.T) {
	t.Parallel()

	s := holderStore(t)
	shared := position("111111111", "Shared")
	saveHolderFiling(t, s, holderFiling("a", "300", unitPeriod, shared))
	saveHolderFiling(t, s, holderFiling("b", "301", unitPeriod, shared))
	saveHolderFiling(t, s, holderFiling("a", "300", unitPeriod, position("222222222", "New")))

	var sources string

	err := s.db.QueryRowContext(t.Context(), `
		SELECT group_concat(source_accession || '=' || identifier_value, ',' ORDER BY source_accession)
		FROM security_identifiers`).Scan(&sources)
	if err != nil || sources != "a=222222222,b=111111111" {
		t.Fatalf("identifier sources after replacement: %q, %v", sources, err)
	}
}

func TestEffective13FRestatementAndAddedHoldings(t *testing.T) {
	t.Parallel()

	store, err := Initialize(t.Context(), filepath.Join(t.TempDir(), "ownership.db"))
	if err != nil {
		t.Fatal(err)
	}

	t.Cleanup(func() { _ = store.Close() })

	original := new13FHR("0000000001-26-000001", "2026-02-01", "",
		position("111111111", "Issuer A"),
		position("222222222", "Issuer B"))
	original.InstitutionalSummary = &ownership.InstitutionalSummary{
		EntryCount: "2", TotalValue: "200",
		ConfidentialOmitted: true,
	}
	restatement := new13FHR("0000000001-26-000002", "2026-02-02",
		"RESTATEMENT", position("111111111", "Issuer A"))

	added := new13FHR("0000000001-26-000003", "2026-02-03",
		"NEW HOLDINGS", position("333333333", "Issuer C"))
	for _, filing := range []ownership.Filing{original, restatement, added} {
		if err := store.Save(t.Context(), filing); err != nil {
			t.Fatal(err)
		}
	}

	count, err := store.RowCount(t.Context(),
		"effective_institutional_positions")
	if err != nil {
		t.Fatal(err)
	}

	if count != 2 {
		t.Fatalf("effective position count = %d, want 2", count)
	}

	var confidentialOmitted int
	if err := store.db.QueryRowContext(t.Context(), `SELECT
		has_confidential_omissions FROM institutional_summaries
		WHERE accession = ?`, original.Accession).Scan(
		&confidentialOmitted); err != nil {
		t.Fatal(err)
	}

	if confidentialOmitted != 1 {
		t.Fatalf("confidential omitted = %d, want 1", confidentialOmitted)
	}
}

func TestStoreRecordsUnsupportedAndRetriesFailures(t *testing.T) {
	t.Parallel()

	store, err := Initialize(t.Context(), filepath.Join(t.TempDir(), "ownership.db"))
	if err != nil {
		t.Fatal(err)
	}

	t.Cleanup(func() { _ = store.Close() })

	unsupported := Outcome{
		Accession: "0000000001-23-000001", FormType: "SC 13G",
		Family: ownership.FamilyBeneficial, FilingDate: "2023-01-01",
		SourcePath: "cached.txt", ParserVersion: ownership.ParserVersion,
		Status: "unsupported", Diagnostic: "legacy format",
	}
	if err := store.RecordOutcome(t.Context(), unsupported); err != nil {
		t.Fatal(err)
	}

	needed, err := store.NeedsImport(t.Context(), unsupported.Accession,
		ownership.ParserVersion)
	if err != nil || needed {
		t.Fatalf("unsupported NeedsImport() = %t, %v", needed, err)
	}

	failed := unsupported
	failed.Accession = "0000000001-23-000002"

	failed.Status = "failed"
	if err := store.RecordOutcome(t.Context(), failed); err != nil {
		t.Fatal(err)
	}

	needed, err = store.NeedsImport(t.Context(), failed.Accession,
		ownership.ParserVersion)
	if err != nil || !needed {
		t.Fatalf("failed NeedsImport() = %t, %v", needed, err)
	}
}

func TestOwnershipSchemaVersion(t *testing.T) {
	t.Parallel()

	path := filepath.Join(t.TempDir(), "ownership.db")

	store, err := Initialize(t.Context(), path)
	if err != nil {
		t.Fatal(err)
	}

	if err := store.Close(); err != nil {
		t.Fatal(err)
	}

	db, err := sql.Open("sqlite3", path)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = db.Close() }()

	var version int
	if err := db.QueryRowContext(t.Context(), "PRAGMA user_version").Scan(
		&version); err != nil {
		t.Fatal(err)
	}

	if version != 1 {
		t.Fatalf("schema version = %d, want 1", version)
	}
}

func position(cusip, issuer string) ownership.InstitutionalPosition {
	return ownership.InstitutionalPosition{
		Row: 1, ManagerKey: "manager", ReportPeriod: "2025-12-31",
		IssuerName: issuer, Class: "COM", CUSIP: cusip,
		Value: "100", Amount: "10", AmountType: "SH",
	}
}

func new13FHR(accession, filingDate,
	amendmentType string, positions ...ownership.InstitutionalPosition,
) ownership.Filing {
	for index := range positions {
		positions[index].Row = index + 1
	}

	securities := make([]ownership.Security, 0, len(positions))
	for _, item := range positions {
		securities = append(securities, ownership.Security{
			Key: "cusip:" + item.CUSIP, Title: item.IssuerName,
			Class: item.Class, Kind: "reported", CUSIP: item.CUSIP,
		})
	}

	return ownership.Filing{
		Accession: accession, FormType: "13F-HR",
		Family: ownership.FamilyInstitutional, FilingDate: filingDate,
		ReportDate: "2025-12-31", SourcePath: "cached.txt",
		SourceSHA256: accession, ParserVersion: ownership.ParserVersion,
		Amendment: amendmentType != "", AmendmentType: amendmentType,
		Parties: []ownership.Party{{
			Key: "manager", CIK: "300", Name: "Manager", Role: "manager",
		}},
		Securities: securities, InstitutionalPositions: positions,
	}
}
