// Package store persists normalized SEC ownership filings.
package store

import (
	"context"
	"crypto/sha256"
	"database/sql"
	"encoding/hex"
	"errors"
	"fmt"
	"os"
	"strings"
	"time"
	"wingmans/chopstick/internal/edgar/ownership"
	"wingmans/chopstick/internal/edgar/ownership/store/dbgen"
	"wingmans/chopstick/internal/platform/sqlite"
)

const institutionalPositionBatchSize = 50

// Store is the SQLite ownership database.
type Store struct {
	db      *sql.DB
	queries *dbgen.Queries
}

// Outcome records a filing that did not produce normalized rows.
type Outcome struct {
	Accession     string
	FormType      string
	Family        string
	FilingDate    string
	ReportDate    string
	SourcePath    string
	SourceSHA256  string
	ParserVersion string
	Status        string
	Diagnostic    string
}

// FilingStatus is the durable processing state for one accession.
type FilingStatus struct {
	Accession     string
	FormType      string
	Family        string
	FilingDate    string
	ParserVersion string
	Status        string
	Diagnostic    string
}

// Coverage records the reconciliation result for a family and interval.
type Coverage struct {
	Family      string
	FromDate    string
	ThroughDate string
	Version     string
	Expected    int64
	Processed   int64
	Failed      int64
	Unsupported int64
	Status      string
	StartedAt   time.Time
	CompletedAt time.Time
}

// Count summarizes durable filing outcomes.
type Count struct {
	FirstFiled, LastFiled string
	Family                string
	Status                string
	Count                 int64
}

// Initialize prepares the ownership database for use by setup.
func Initialize(ctx context.Context, path string) (*Store, error) {
	db, _, err := sqlite.Initialize(ctx, path, "ownership", schemaSQL)
	if err != nil {
		return nil, err
	}

	return prepare(ctx, db)
}

// OpenExisting opens a provisioned ownership database.
func OpenExisting(ctx context.Context, path string) (*Store, error) {
	db, err := sqlite.OpenExisting(ctx, path)
	if err != nil {
		return nil, err
	}

	return prepare(ctx, db)
}

// OpenReadOnly opens a provisioned ownership database for inspection.
func OpenReadOnly(ctx context.Context, path string) (*Store, error) {
	db, err := sqlite.OpenReadOnly(ctx, path)
	if err != nil {
		return nil, err
	}

	return prepare(ctx, db)
}

func prepare(ctx context.Context, db *sql.DB) (*Store, error) {
	// Bulk imports reserve one connection for their temporary table.
	db.SetMaxOpenConns(2)

	queries, err := dbgen.Prepare(ctx, db)
	if err != nil {
		_ = db.Close()

		return nil, fmt.Errorf("prepare ownership queries: %w", err)
	}

	return &Store{db: db, queries: queries}, nil
}

// Close releases the database connection.
func (store *Store) Close() error {
	return errors.Join(store.queries.Close(), store.db.Close())
}

// NeedsImport reports whether an accession lacks a terminal outcome at the
// requested parser version.
func (store *Store) NeedsImport(ctx context.Context, accession,
	parserVersion string,
) (bool, error) {
	state, err := store.queries.GetFilingStateByAccession(ctx, accession)
	if errors.Is(err, sql.ErrNoRows) {
		return true, nil
	}

	if err != nil {
		return false, fmt.Errorf("read ownership filing state for %s: %w", accession, err)
	}

	return state.ParserVersion != parserVersion || state.Status == "failed" ||
		(state.Status == "processed" && (state.SourcePath == "" || state.SourceSHA256 == "")), nil
}

// FilingSourcePath returns the retained source submission for one accession.
func (store *Store) FilingSourcePath(ctx context.Context,
	accession string,
) (string, error) {
	sourcePath, err := store.queries.GetFilingSourcePathByAccession(ctx, accession)
	if errors.Is(err, sql.ErrNoRows) || (err == nil && strings.TrimSpace(sourcePath) == "") {
		err = os.ErrNotExist
	}

	if err != nil {
		return "", fmt.Errorf("read ownership filing source for %s: %w", accession, err)
	}

	return sourcePath, nil
}

// Status returns the durable outcome for one accession.
func (store *Store) Status(ctx context.Context,
	accession string,
) (FilingStatus, error) {
	row, err := store.queries.GetFilingStatusByAccession(ctx, accession)
	if errors.Is(err, sql.ErrNoRows) {
		err = os.ErrNotExist
	}

	if err != nil {
		return FilingStatus{}, fmt.Errorf("read ownership filing status for %s: %w", accession, err)
	}

	return FilingStatus{
		Accession: row.Accession, FormType: row.FormType, Family: row.FormFamily,
		FilingDate: row.FilingDate, ParserVersion: row.ParserVersion,
		Status: row.Status, Diagnostic: row.Diagnostic,
	}, nil
}

// Save atomically replaces normalized rows for one accession.
func (store *Store) Save(ctx context.Context, filing ownership.Filing) error {
	if filing.Accession == "" || filing.FormType == "" || filing.Family == "" {
		return errors.New("ownership filing identity is incomplete")
	}

	if filing.ParserVersion == "" {
		return errors.New("ownership parser version is empty")
	}

	tx, err := store.db.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("begin ownership filing transaction: %w", err)
	}
	defer func() { _ = tx.Rollback() }()

	queries := store.queries.WithTx(tx)

	old, err := clearPreviousFiling(ctx, queries, filing.Accession)
	if err != nil {
		return err
	}

	now := time.Now().UTC().Format(sqlite.TimestampLayout)
	if err := upsertFiling(ctx, queries, filing, "processed", now); err != nil {
		return err
	}

	partyIDs, partyOrdinals, err := saveParties(ctx, queries, filing, now)
	if err != nil {
		return err
	}

	securityIDs, err := saveSecurities(ctx, queries, filing, partyIDs, now)
	if err != nil {
		return err
	}

	if err := saveInstitutional(ctx, tx, queries, filing, partyIDs,
		securityIDs); err != nil {
		return err
	}

	if err := saveBeneficial(ctx, queries, filing, partyIDs,
		securityIDs); err != nil {
		return err
	}

	if err := saveInsider(ctx, queries, filing, partyIDs, partyOrdinals,
		securityIDs); err != nil {
		return err
	}

	if err := saveSignatures(ctx, queries, filing); err != nil {
		return err
	}

	if err := saveFootnotes(ctx, queries, filing); err != nil {
		return err
	}

	if err := refreshPortfolios(ctx, queries, old, filing); err != nil {
		return fmt.Errorf("refresh portfolios for %s: %w", filing.Accession, err)
	}

	if err := tx.Commit(); err != nil {
		return fmt.Errorf("commit ownership filing: %w", err)
	}

	return nil
}

func saveParties(ctx context.Context, queries *dbgen.Queries, filing ownership.Filing,
	now string,
) (map[string]string, map[string]int, error) {
	partyIDs := make(map[string]string, len(filing.Parties))
	partyOrdinals := make(map[string]int, len(filing.Parties))

	for index, party := range filing.Parties {
		id, cik, identityErr := partyIdentity(filing.Accession, party)
		if identityErr != nil {
			return nil, nil, identityErr
		}

		partyIDs[party.Key] = id
		partyOrdinals[party.Key] = index + 1

		if err := queries.UpsertParty(ctx, dbgen.UpsertPartyParams{
			ID:        id,
			CIK:       cik,
			Name:      party.Name,
			PartyType: party.Type,
			UpdatedAt: now,
		}); err != nil {
			return nil, nil, fmt.Errorf("save ownership party %s: %w",
				party.Key, err)
		}

		if err := queries.CreateFilingParty(ctx, dbgen.CreateFilingPartyParams{
			Accession:         filing.Accession,
			PartyID:           id,
			Role:              party.Role,
			Ordinal:           int64(index + 1),
			IsDirector:        boolInt(party.IsDirector),
			IsOfficer:         boolInt(party.IsOfficer),
			IsTenPercentOwner: boolInt(party.IsTenPercent),
			IsOther:           boolInt(party.IsOther),
			OfficerTitle:      party.OfficerTitle,
			MemberOfGroup:     party.MemberOfGroup,
		}); err != nil {
			return nil, nil, fmt.Errorf("save filing party %s: %w", party.Key, err)
		}
	}

	return partyIDs, partyOrdinals, nil
}

func saveSecurities(ctx context.Context, queries *dbgen.Queries, filing ownership.Filing,
	partyIDs map[string]string, now string,
) (map[string]string, error) {
	securityIDs := make(map[string]string, len(filing.Securities))

	for _, security := range filing.Securities {
		issuerID := partyIDs[security.IssuerKey]
		id := securityIdentity(issuerID, security)
		securityIDs[security.Key] = id

		if err := queries.UpsertSecurity(ctx, dbgen.UpsertSecurityParams{
			ID:            id,
			IssuerPartyID: sql.NullString{String: issuerID, Valid: issuerID != ""},
			Title:         security.Title,
			SecurityClass: security.Class,
			SecurityKind:  security.Kind,
			UpdatedAt:     now,
		}); err != nil {
			return nil, fmt.Errorf("save ownership security %s: %w",
				security.Key, err)
		}

		identifiers := make([][2]string, 0, 2+len(security.AlternateCUSIPs))
		if security.CUSIP != "" {
			identifiers = append(identifiers,
				[2]string{"cusip", normalizeIdentifier(security.CUSIP)})
		}

		for _, cusip := range security.AlternateCUSIPs {
			identifiers = append(identifiers,
				[2]string{"cusip", normalizeIdentifier(cusip)})
		}

		if security.Ticker != "" {
			identifiers = append(identifiers,
				[2]string{"ticker", normalizeIdentifier(security.Ticker)})
		}

		for _, identifier := range identifiers {
			if err := queries.ReplaceSecurityIdentifier(ctx, dbgen.ReplaceSecurityIdentifierParams{
				SecurityID:      id,
				IdentifierType:  identifier[0],
				IdentifierValue: identifier[1],
				SourceAccession: filing.Accession,
				Confidence:      "reported",
			}); err != nil {
				return nil, fmt.Errorf("save security identifier: %w", err)
			}
		}
	}

	return securityIDs, nil
}

func saveSignatures(ctx context.Context, queries *dbgen.Queries,
	filing ownership.Filing,
) error {
	for index, signature := range filing.Signatures {
		if err := queries.CreateSignature(ctx, dbgen.CreateSignatureParams{
			Accession:     filing.Accession,
			Ordinal:       int64(index + 1),
			SignerName:    signature.Name,
			SignatureDate: signature.Date,
		}); err != nil {
			return fmt.Errorf("save ownership signature %d: %w", index+1, err)
		}
	}

	return nil
}

func saveFootnotes(ctx context.Context, queries *dbgen.Queries,
	filing ownership.Filing,
) error {
	for _, footnote := range filing.Footnotes {
		if footnote.ID == "" {
			continue
		}

		if err := queries.CreateFootnote(ctx, dbgen.CreateFootnoteParams{
			Accession:    filing.Accession,
			FootnoteID:   footnote.ID,
			FootnoteText: footnote.Text,
		}); err != nil {
			return fmt.Errorf("save ownership footnote %s: %w", footnote.ID, err)
		}
	}

	return nil
}

// RecordOutcome stores a failed or unsupported terminal outcome.
func (store *Store) RecordOutcome(ctx context.Context, outcome Outcome) error {
	if outcome.Status != "failed" && outcome.Status != "unsupported" {
		return fmt.Errorf("invalid ownership outcome status %q", outcome.Status)
	}

	filing := ownership.Filing{
		Accession: outcome.Accession, FormType: outcome.FormType,
		Family: outcome.Family, FilingDate: outcome.FilingDate,
		ReportDate: outcome.ReportDate, SourcePath: outcome.SourcePath,
		SourceSHA256:  outcome.SourceSHA256,
		ParserVersion: outcome.ParserVersion,
		Amendment:     ownership.IsAmendment(outcome.FormType),
		Diagnostic:    outcome.Diagnostic,
	}
	if filing.ParserVersion == "" {
		filing.ParserVersion = ownership.ParserVersion
	}

	tx, err := store.db.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("begin ownership outcome transaction: %w", err)
	}
	defer func() { _ = tx.Rollback() }()

	queries := store.queries.WithTx(tx)

	old, err := detachPortfolio(ctx, queries, filing.Accession)
	if err != nil {
		return err
	}

	if err := upsertFiling(ctx, queries, filing, outcome.Status,
		time.Now().UTC().Format(sqlite.TimestampLayout)); err != nil {
		return err
	}

	if old.id != "" {
		if err := rebuildPortfolio(ctx, queries, old); err != nil {
			return err
		}
	}

	if err := tx.Commit(); err != nil {
		return fmt.Errorf("commit ownership outcome: %w", err)
	}

	return nil
}

func upsertFiling(ctx context.Context, queries *dbgen.Queries, filing ownership.Filing,
	status, now string,
) error {
	err := queries.UpsertFiling(ctx, dbgen.UpsertFilingParams{
		Accession:              filing.Accession,
		FormType:               filing.FormType,
		FormFamily:             filing.Family,
		FilingDate:             filing.FilingDate,
		ReportDate:             filing.ReportDate,
		SourcePath:             filing.SourcePath,
		SourceSHA256:           filing.SourceSHA256,
		ParserVersion:          filing.ParserVersion,
		IsAmendment:            boolInt(filing.Amendment),
		AmendmentType:          filing.AmendmentType,
		AmendmentNumber:        filing.AmendmentNumber,
		OriginalSubmissionDate: filing.OriginalSubmissionDate,
		PreviousAccession:      filing.PreviousAccession,
		ReportKind:             filing.ReportKind,
		Status:                 status,
		Diagnostic:             truncateDiagnostic(filing.Diagnostic),
		AcceptedAt:             filing.AcceptedAt,
		UpdatedAt:              now,
	})
	if err != nil {
		return fmt.Errorf("save ownership filing %s: %w", filing.Accession, err)
	}

	return nil
}

// Check inside the write transaction. Only replacements need the old
// portfolio's peer inputs and cleanup of previously normalized rows.
func clearPreviousFiling(ctx context.Context, queries *dbgen.Queries,
	accession string,
) (portfolioKey, error) {
	_, err := queries.GetFilingStateByAccession(ctx, accession)
	if errors.Is(err, sql.ErrNoRows) {
		return portfolioKey{}, nil
	}

	if err != nil {
		return portfolioKey{}, fmt.Errorf("check previous ownership filing %s: %w", accession, err)
	}

	old, err := detachPortfolio(ctx, queries, accession)
	if err != nil {
		return portfolioKey{}, err
	}

	deleteRows := []func(context.Context, string) error{
		queries.DeleteOwnershipSecurityIdentifiers,
		queries.DeleteInstitutionalPositions,
		queries.DeleteInstitutionalSummaries,
		queries.DeleteInstitutionalNotices,
		queries.DeleteBeneficialOwnershipReports,
		queries.DeleteBeneficialOwnershipNarratives,
		queries.DeleteInsiderHoldings,
		queries.DeleteInsiderTransactions,
		queries.DeleteOwnershipFootnotes,
		queries.DeleteOwnershipSignatures,
		queries.DeleteOwnershipFilingParties,
	}
	for _, deleteRowsForAccession := range deleteRows {
		if err := deleteRowsForAccession(ctx, accession); err != nil {
			return portfolioKey{}, fmt.Errorf("replace ownership rows for %s: %w", accession, err)
		}
	}

	return old, nil
}

func saveInstitutional(ctx context.Context, tx *sql.Tx, queries *dbgen.Queries,
	filing ownership.Filing, partyIDs, securityIDs map[string]string,
) error {
	if strings.HasPrefix(filing.FormType, "13F-HR") {
		if err := reconcileFiling(ctx, queries, filing); err != nil {
			return fmt.Errorf("reconcile 13F %s: %w", filing.Accession, err)
		}
	}

	if err := saveInstitutionalPositions(ctx, tx, filing, partyIDs,
		securityIDs); err != nil {
		return err
	}

	for _, notice := range filing.InstitutionalNotices {
		err := queries.CreateInstitutionalNotice(ctx, dbgen.CreateInstitutionalNoticeParams{
			Accession:            filing.Accession,
			RowNumber:            int64(notice.Row),
			ManagerPartyID:       partyIDs[notice.ManagerKey],
			ReportPeriod:         notice.ReportPeriod,
			NoticeKind:           notice.Kind,
			ReportingManagerName: notice.ReportingManagerName,
			ReportingManagerFile: notice.ReportingManagerFile,
		})
		if err != nil {
			return fmt.Errorf("save institutional notice %d: %w",
				notice.Row, err)
		}
	}

	return nil
}

// Batch positions on the filing transaction to avoid executing one statement
// per position in large 13F filings.
func saveInstitutionalPositions(ctx context.Context, tx *sql.Tx,
	filing ownership.Filing, partyIDs, securityIDs map[string]string,
) error {
	for start := 0; start < len(filing.InstitutionalPositions); start += institutionalPositionBatchSize {
		end := min(start+institutionalPositionBatchSize,
			len(filing.InstitutionalPositions))
		positions := filing.InstitutionalPositions[start:end]

		var query strings.Builder
		query.WriteString(`INSERT INTO institutional_positions (
			accession, row_number, manager_party_id, security_id,
			report_period, issuer_name, security_class, cusip, figi,
			reported_value, amount, amount_type, put_call,
			investment_discretion, other_managers, voting_sole,
			voting_shared, voting_none, excluded
		) VALUES `)

		arguments := make([]any, 0, len(positions)*19)
		for index, position := range positions {
			securityID := securityIDs["cusip:"+position.CUSIP]
			if securityID == "" {
				return fmt.Errorf("position row %d has no security", position.Row)
			}

			if index > 0 {
				query.WriteByte(',')
			}

			query.WriteString("(?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)")

			arguments = append(arguments,
				filing.Accession, position.Row, partyIDs[position.ManagerKey],
				securityID, position.ReportPeriod, position.IssuerName,
				position.Class, position.CUSIP, position.FIGI, position.Value,
				position.Amount, position.AmountType, position.PutCall,
				position.InvestmentDiscretion, position.OtherManagers,
				position.VotingSole, position.VotingShared, position.VotingNone,
				boolInt(emptyLine(filing.InstitutionalSummary, position)),
			)
		}

		if _, err := tx.ExecContext(ctx, query.String(), arguments...); err != nil {
			return fmt.Errorf("save institutional position rows %d-%d: %w",
				positions[0].Row, positions[len(positions)-1].Row, err)
		}
	}

	return nil
}

func saveBeneficial(ctx context.Context, queries *dbgen.Queries,
	filing ownership.Filing, partyIDs, securityIDs map[string]string,
) error {
	for _, report := range filing.BeneficialReports {
		err := queries.CreateBeneficialReport(ctx, dbgen.CreateBeneficialReportParams{
			Accession:              filing.Accession,
			RowNumber:              int64(report.Row),
			IssuerPartyID:          partyIDs[report.IssuerKey],
			OwnerPartyID:           partyIDs[report.OwnerKey],
			SecurityID:             securityIDs[report.SecurityKey],
			CUSIP:                  report.CUSIP,
			ScheduleClass:          scheduleClass(filing, report),
			EventDate:              report.EventDate,
			Shares:                 report.Shares,
			Percentage:             report.Percent,
			SoleVotingPower:        report.SoleVotingPower,
			SharedVotingPower:      report.SharedVotingPower,
			SoleDispositivePower:   report.SoleDispositivePower,
			SharedDispositivePower: report.SharedDispositivePower,
			ReportingPersonType:    report.ReportingPersonType,
			FilerCategory:          report.FilerCategory,
		})
		if err != nil {
			return fmt.Errorf("save beneficial ownership row %d: %w",
				report.Row, err)
		}
	}

	for _, narrative := range filing.BeneficialNarratives {
		err := queries.CreateBeneficialNarrative(ctx, dbgen.CreateBeneficialNarrativeParams{
			Accession: filing.Accession,
			RowNumber: int64(narrative.Row),
			ItemName:  narrative.Item,
			FieldName: narrative.Field,
			FieldText: narrative.Text,
		})
		if err != nil {
			return fmt.Errorf("save beneficial narrative %d: %w",
				narrative.Row, err)
		}
	}

	return nil
}

func saveInsider(ctx context.Context, queries *dbgen.Queries,
	filing ownership.Filing, partyIDs map[string]string,
	partyOrdinals map[string]int, securityIDs map[string]string,
) error {
	for _, holding := range filing.InsiderHoldings {
		err := queries.CreateInsiderHolding(ctx, dbgen.CreateInsiderHoldingParams{
			Accession:           filing.Accession,
			RowNumber:           int64(holding.Row),
			OwnerOrdinal:        int64(partyOrdinals[holding.OwnerKey]),
			IssuerPartyID:       partyIDs[holding.IssuerKey],
			OwnerPartyID:        partyIDs[holding.OwnerKey],
			SecurityID:          securityIDs[holding.SecurityKey],
			ReportDate:          holding.ReportDate,
			IsDerivative:        boolInt(holding.Derivative),
			Amount:              holding.Amount,
			DirectOrIndirect:    holding.DirectOrIndirect,
			NatureOfOwnership:   holding.NatureOfOwnership,
			TransactionFormType: holding.TransactionFormType,
			ExercisePrice:       holding.ExercisePrice,
			ExerciseDate:        holding.ExerciseDate,
			ExpirationDate:      holding.ExpirationDate,
			UnderlyingTitle:     holding.UnderlyingTitle,
			UnderlyingShares:    holding.UnderlyingShares,
			FootnoteRefs:        holding.FootnoteRefs,
		})
		if err != nil {
			return fmt.Errorf("save insider holding %d: %w", holding.Row, err)
		}
	}

	for _, transaction := range filing.InsiderTransactions {
		err := queries.CreateInsiderTransaction(ctx, dbgen.CreateInsiderTransactionParams{
			Accession:           filing.Accession,
			RowNumber:           int64(transaction.Row),
			OwnerOrdinal:        int64(partyOrdinals[transaction.OwnerKey]),
			IssuerPartyID:       partyIDs[transaction.IssuerKey],
			OwnerPartyID:        partyIDs[transaction.OwnerKey],
			SecurityID:          securityIDs[transaction.SecurityKey],
			ReportDate:          transaction.ReportDate,
			IsDerivative:        boolInt(transaction.Derivative),
			TransactionDate:     transaction.TransactionDate,
			ExecutionDate:       transaction.ExecutionDate,
			TransactionFormType: transaction.TransactionFormType,
			TransactionCode:     transaction.TransactionCode,
			EquitySwapInvolved:  transaction.EquitySwapInvolved,
			AcquiredDisposed:    transaction.AcquiredDisposed,
			Amount:              transaction.Amount,
			Price:               transaction.Price,
			SharesAfter:         transaction.SharesAfter,
			DirectOrIndirect:    transaction.DirectOrIndirect,
			NatureOfOwnership:   transaction.NatureOfOwnership,
			ExercisePrice:       transaction.ExercisePrice,
			ExerciseDate:        transaction.ExerciseDate,
			ExpirationDate:      transaction.ExpirationDate,
			UnderlyingTitle:     transaction.UnderlyingTitle,
			UnderlyingShares:    transaction.UnderlyingShares,
			FootnoteRefs:        transaction.FootnoteRefs,
		})
		if err != nil {
			return fmt.Errorf("save insider transaction %d: %w",
				transaction.Row, err)
		}
	}

	return nil
}

// SaveCoverage replaces the coverage summary for one family and interval.
func (store *Store) SaveCoverage(ctx context.Context,
	coverage Coverage,
) error {
	err := store.queries.UpsertCoverage(ctx, dbgen.UpsertCoverageParams{
		FormFamily:       coverage.Family,
		FromDate:         coverage.FromDate,
		ThroughDate:      coverage.ThroughDate,
		ParserVersion:    coverage.Version,
		ExpectedCount:    coverage.Expected,
		ProcessedCount:   coverage.Processed,
		FailedCount:      coverage.Failed,
		UnsupportedCount: coverage.Unsupported,
		CoverageStatus:   coverage.Status,
		StartedAt:        formatOptionalTime(coverage.StartedAt),
		CompletedAt:      formatOptionalTime(coverage.CompletedAt),
	})
	if err != nil {
		return fmt.Errorf("save ownership coverage: %w", err)
	}

	return nil
}

// Counts returns filing outcomes in the requested inclusive date interval.
func (store *Store) Counts(ctx context.Context, fromDate,
	throughDate string,
) ([]Count, error) {
	rows, err := store.queries.CountOutcomesByFamilyAndStatus(ctx, dbgen.CountOutcomesByFamilyAndStatusParams{
		FromDate: fromDate, ThroughDate: throughDate,
	})
	if err != nil {
		return nil, fmt.Errorf("count ownership outcomes: %w", err)
	}

	var counts []Count
	for _, row := range rows {
		counts = append(counts, Count{
			Family: row.FormFamily, Status: row.Status, Count: row.FilingCount,
			FirstFiled: row.FirstFiled, LastFiled: row.LastFiled,
		})
	}

	return counts, nil
}

// LatestCoverage returns one interval per form family at parserVersion.
// Intervals with a completion time sort newest first. Ties use FromDate.
func (store *Store) LatestCoverage(ctx context.Context,
	parserVersion string,
) ([]Coverage, error) {
	rows, err := store.queries.ListLatestCoverageByFamily(ctx, parserVersion)
	if err != nil {
		return nil, fmt.Errorf("read ownership coverage: %w", err)
	}

	var result []Coverage

	for _, row := range rows {
		startedAt, err := parseOptionalTime(row.StartedAt)
		if err != nil {
			return nil, err
		}

		completedAt, err := parseOptionalTime(row.CompletedAt)
		if err != nil {
			return nil, err
		}

		result = append(result, Coverage{
			Family: row.FormFamily, FromDate: row.FromDate, ThroughDate: row.ThroughDate,
			Version: row.ParserVersion, Expected: row.ExpectedCount, Processed: row.ProcessedCount,
			Failed: row.FailedCount, Unsupported: row.UnsupportedCount, Status: row.CoverageStatus,
			StartedAt: startedAt, CompletedAt: completedAt,
		})
	}

	return result, nil
}

// RowCount returns the number of rows in a known ownership table or view.
func (store *Store) RowCount(ctx context.Context, name string) (int64, error) {
	count, err := store.queries.CountRowsByTable(ctx, name)
	if err != nil {
		return 0, fmt.Errorf("count %s: %w", name, err)
	}

	if count < 0 {
		return 0, fmt.Errorf("unknown ownership table %q", name)
	}

	return count, nil
}

func partyIdentity(accession string,
	party ownership.Party,
) (string, string, error) {
	if strings.TrimSpace(party.CIK) != "" {
		cik, err := normalizeOptionalCIK(party.CIK)
		if err != nil {
			return "", "", fmt.Errorf("party %s: %w", party.Key, err)
		}

		return "cik:" + cik, cik, nil
	}

	return "filing:" + accession + ":party:" + party.Key, "", nil
}

func normalizeOptionalCIK(value string) (string, error) {
	value = strings.TrimSpace(value)
	if value == "" {
		return "", nil
	}

	if strings.Trim(value, "0123456789") != "" || len(value) > 10 {
		return "", fmt.Errorf("invalid CIK %q", value)
	}

	return strings.Repeat("0", 10-len(value)) + value, nil
}

func securityIdentity(issuerID string, security ownership.Security) string {
	if cusip := normalizeIdentifier(security.CUSIP); cusip != "" {
		return "cusip:" + cusip
	}

	value := strings.Join([]string{
		issuerID, security.Kind, security.Title, security.Class,
	}, "\x00")
	sum := sha256.Sum256([]byte(value))

	return "security:" + hex.EncodeToString(sum[:])
}

func normalizeIdentifier(value string) string {
	return strings.ToUpper(strings.TrimSpace(value))
}

func truncateDiagnostic(value string) string {
	const maximum = 4000
	if len(value) <= maximum {
		return value
	}

	return value[:maximum]
}

func boolInt(value bool) int64 {
	if value {
		return 1
	}

	return 0
}

func formatOptionalTime(value time.Time) sql.NullString {
	if value.IsZero() {
		return sql.NullString{}
	}

	return sql.NullString{String: value.UTC().Format(sqlite.TimestampLayout), Valid: true}
}

func parseOptionalTime(value sql.NullString) (time.Time, error) {
	if !value.Valid {
		return time.Time{}, nil
	}

	parsed, err := sqlite.ParseTimestamp(value.String)
	if err != nil {
		return time.Time{}, fmt.Errorf("parse ownership coverage time: %w", err)
	}

	return parsed, nil
}
