// Package store persists normalized financial filing views and company
// dividend views in SQLite.
package store

import (
	"context"
	"crypto/sha256"
	"database/sql"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"strings"
	"time"
	"wingmans/chopstick/internal/edgar/filing/store/dbgen"
	"wingmans/chopstick/internal/platform/sqlite"

	filingview "wingmans/chopstick/internal/edgar/filing"
	dividendview "wingmans/chopstick/internal/edgar/filing/dividend"
)

// Store is the SQLite-backed read model for normalized filing data.
type Store struct {
	db      *sql.DB
	queries *dbgen.Queries
}

// Initialize prepares the analysis database for use by setup.
func Initialize(ctx context.Context, path string) (*Store, error) {
	db, _, err := sqlite.Initialize(ctx, path, "analysis", analysisSchema)
	if err != nil {
		return nil, err
	}

	return prepare(ctx, db)
}

// OpenExisting opens a provisioned analysis database.
func OpenExisting(ctx context.Context, path string) (*Store, error) {
	db, err := sqlite.OpenExisting(ctx, path)
	if err != nil {
		return nil, err
	}

	return prepare(ctx, db)
}

// OpenReadOnly opens a provisioned analysis database for inspection.
func OpenReadOnly(ctx context.Context, path string) (*Store, error) {
	db, err := sqlite.OpenReadOnly(ctx, path)
	if err != nil {
		return nil, err
	}

	return prepare(ctx, db)
}

func prepare(ctx context.Context, db *sql.DB) (*Store, error) {
	queries, err := dbgen.Prepare(ctx, db)
	if err != nil {
		_ = db.Close()

		return nil, fmt.Errorf("prepare analysis queries: %w", err)
	}

	return &Store{db: db, queries: queries}, nil
}

// Close releases the database connection.
func (s *Store) Close() error {
	return errors.Join(s.queries.Close(), s.db.Close())
}

// SaveFilingView atomically replaces one filing view.
func (s *Store) SaveFilingView(ctx context.Context, view filingview.View) error {
	return saveFilingView(ctx, s.queries, view)
}

func saveFilingView(ctx context.Context, queries *dbgen.Queries, view filingview.View) error {
	view.Metadata.CIK = padNumericCIK(view.Metadata.CIK)

	payload, err := json.Marshal(view)
	if err != nil {
		return fmt.Errorf("encode filing view: %w", err)
	}

	metadata := view.Metadata

	if err := queries.UpsertFilingView(ctx, dbgen.UpsertFilingViewParams{
		CIK:           metadata.CIK,
		Accession:     metadata.Accession,
		FormType:      metadata.FormType,
		FilingDate:    metadata.FilingDate,
		ReportDate:    metadata.ReportDate,
		Company:       metadata.Company,
		Status:        view.Counts.Status,
		FactCount:     int64(view.Counts.Facts),
		ReviewKey:     reviewKey(view),
		SchemaVersion: int64(view.SchemaVersion),
		Payload:       payload,
		UpdatedAt:     time.Now().UTC().Format(sqlite.TimestampLayout),
	}); err != nil {
		return fmt.Errorf("save filing view: %w", err)
	}

	return nil
}

// Bind the operator's dismissal to the retained source and its defects.
// Rebuilding the same projection must not reopen the item.
func reviewKey(view filingview.View) string {
	var defects strings.Builder

	for _, diagnostic := range view.Diagnostics {
		if diagnostic.IsExtractionError() {
			fmt.Fprintf(&defects, "%q %q %q\n", diagnostic.Code, diagnostic.Document, diagnostic.Message)
		}
	}

	if defects.Len() == 0 {
		return ""
	}

	sum := sha256.Sum256([]byte(view.SourceSHA256 + "\n" + defects.String()))

	return hex.EncodeToString(sum[:])
}

// DismissReview opens a writer only for the requested review. A stale form
// cannot dismiss a replacement defect or a filing that has since been fixed.
func DismissReview(ctx context.Context, path, cik, accession, key string) (bool, error) {
	store, err := OpenExisting(ctx, path)
	if err != nil {
		return false, err
	}

	changed, err := store.queries.DismissReview(ctx, dbgen.DismissReviewParams{
		CIK: padNumericCIK(cik), Accession: accession, ReviewKey: key,
	})

	return changed == 1, errors.Join(err, store.Close())
}

// HasFilingView reports whether one filing has been fully materialized.
func (s *Store) HasFilingView(ctx context.Context, cik, accession string) (bool, error) {
	cik = padNumericCIK(cik)

	exists, err := s.queries.HasFilingView(ctx, dbgen.HasFilingViewParams{
		CIK:       cik,
		Accession: accession,
	})
	if err != nil {
		return false, fmt.Errorf("check filing view for %s/%s: %w", cik, accession, err)
	}

	return exists, nil
}

// HasReusableFilingView checks the status and source of the current projection.
func (s *Store) HasReusableFilingView(ctx context.Context, cik, accession, sourcePath string) (bool, error) {
	cik = padNumericCIK(cik)

	status, err := s.queries.GetFilingViewStatus(
		ctx,
		dbgen.GetFilingViewStatusParams{CIK: cik, Accession: accession, SourcePath: sourcePath},
	)
	if errors.Is(err, sql.ErrNoRows) {
		return false, nil
	}

	if err != nil {
		return false, fmt.Errorf("check filing view status for %s/%s: %w", cik, accession, err)
	}

	return status == "complete" || status == "no_xbrl" || status == "unsupported", nil
}

// SaveDividendView atomically replaces a company's aggregate dividend view
// and its queryable event and observation projections.
func (s *Store) SaveDividendView(ctx context.Context, view dividendview.View) error {
	return s.saveViews(ctx, nil, view)
}

// SaveViews publishes a filing view and its dividend update together.
// A nil dividend view publishes only the filing view.
func (s *Store) SaveViews(ctx context.Context, filing filingview.View, dividends *dividendview.View) error {
	if dividends == nil {
		return s.SaveFilingView(ctx, filing)
	}

	return s.saveViews(ctx, &filing, *dividends)
}

func saveDividendView(ctx context.Context, queries *dbgen.Queries, view dividendview.View) error {
	view.CIK = padNumericCIK(view.CIK)

	payload, err := json.Marshal(view)
	if err != nil {
		return fmt.Errorf("encode dividend view: %w", err)
	}

	if err := queries.UpsertDividendView(
		ctx,
		dbgen.UpsertDividendViewParams{
			CIK:           view.CIK,
			Company:       view.Company,
			SchemaVersion: int64(view.SchemaVersion),
			Payload:       payload,
			UpdatedAt:     time.Now().UTC().Format(sqlite.TimestampLayout),
		},
	); err != nil {
		return fmt.Errorf("save dividend view: %w", err)
	}

	if err := queries.DeleteDividendEvents(ctx, view.CIK); err != nil {
		return fmt.Errorf("replace dividend events: %w", err)
	}

	for _, event := range view.Events {
		eventPayload, err := json.Marshal(event)
		if err != nil {
			return fmt.Errorf("encode dividend event: %w", err)
		}

		if err := queries.CreateDividendEvent(
			ctx,
			dbgen.CreateDividendEventParams{
				CIK:             view.CIK,
				ID:              event.ID,
				DeclarationDate: nullString(event.DeclarationDate),
				ExDividendDate:  nullString(event.ExDate),
				RecordDate:      nullString(event.RecordDate),
				PayableDate:     nullString(event.PayableDate),
				AmountPerShare:  nullString(event.AmountPerShare),
				Currency:        nullString(event.Currency),
				Type:            event.Type,
				Status:          event.Status,
				Confidence:      event.Confidence,
				Payload:         eventPayload,
			},
		); err != nil {
			return fmt.Errorf("save dividend event: %w", err)
		}
	}

	if err := queries.DeleteDividendObservations(ctx, view.CIK); err != nil {
		return fmt.Errorf("replace dividend observations: %w", err)
	}

	for _, observation := range view.Observations {
		observationPayload, err := json.Marshal(observation)
		if err != nil {
			return fmt.Errorf("encode dividend observation: %w", err)
		}

		if err := queries.CreateDividendObservation(
			ctx,
			dbgen.CreateDividendObservationParams{
				ID:           observationID(observation),
				CIK:          view.CIK,
				Kind:         observation.Kind,
				Period:       observation.Period,
				ContextID:    nullString(observation.ContextID),
				ContextStart: nullString(observation.ContextStart),
				ContextEnd:   nullString(observation.ContextEnd),
				Accession:    observation.Accession,
				Value:        observation.Value,
				Unit:         nullString(observation.Unit),
				FormType:     observation.FormType,
				FilingDate:   observation.FilingDate,
				Payload:      observationPayload,
			},
		); err != nil {
			return fmt.Errorf("save dividend observation: %w", err)
		}
	}

	return nil
}

func observationID(observation dividendview.Observation) string {
	value := strings.Join([]string{
		observation.Kind, observation.Period, observation.ContextID,
		observation.ContextStart, observation.ContextEnd, observation.Accession,
		observation.Value, observation.Unit,
	}, "\x00")
	sum := sha256.Sum256([]byte(value))

	return hex.EncodeToString(sum[:])
}

func nullString(value string) sql.NullString {
	if value == "" {
		return sql.NullString{}
	}

	return sql.NullString{String: value, Valid: true}
}

func padNumericCIK(value string) string {
	value = strings.TrimSpace(value)
	if value == "" || len(value) > 10 {
		return value
	}

	for _, digit := range value {
		if digit < '0' || digit > '9' {
			return value
		}
	}

	value = strings.TrimLeft(value, "0")
	if value == "" {
		value = "0"
	}

	return strings.Repeat("0", 10-len(value)) + value
}

// LoadFilingView loads one normalized filing view.
func (s *Store) LoadFilingView(ctx context.Context, cik, accession string) (filingview.View, error) {
	view, _, err := s.LoadFilingDetail(ctx, cik, accession)

	return view, err
}

// LoadFilingDetail reads the view and its open review key in one snapshot.
func (s *Store) LoadFilingDetail(ctx context.Context, cik, accession string) (filingview.View, string, error) {
	cik = padNumericCIK(cik)

	row, err := s.queries.GetFilingViewPayload(
		ctx,
		dbgen.GetFilingViewPayloadParams{CIK: cik, Accession: accession},
	)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			err = os.ErrNotExist
		}

		return filingview.View{}, "", fmt.Errorf("load filing view for %s/%s: %w", cik, accession, err)
	}

	var view filingview.View
	if err := json.Unmarshal(row.Payload, &view); err != nil {
		return filingview.View{}, "", fmt.Errorf("decode filing view for %s/%s: %w", cik, accession, err)
	}

	if row.IsReviewDismissed != 0 {
		return view, "", nil
	}

	return view, row.ReviewKey, nil
}

// LoadIndexedFilingView resolves a joint filing under its unique stored filer
// when an index record selects a different company for the same accession.
func (s *Store) LoadIndexedFilingView(ctx context.Context, cik, accession string) (filingview.View, error) {
	view, err := s.LoadFilingView(ctx, cik, accession)
	if !errors.Is(err, os.ErrNotExist) {
		return view, err
	}

	canonical, lookupErr := s.queries.GetFilingCIKByAccession(ctx, accession)
	if errors.Is(lookupErr, sql.ErrNoRows) {
		return view, err
	}

	if lookupErr != nil {
		return view, fmt.Errorf("resolve indexed accession %s: %w", accession, lookupErr)
	}

	return s.LoadFilingView(ctx, canonical, accession)
}

// ListAnnualFilingViews returns one issuer's annual filings, newest first.
func (s *Store) ListAnnualFilingViews(ctx context.Context, cik string) ([]filingview.View, error) {
	payloads, err := s.queries.ListAnnualFilingViewPayloads(ctx, padNumericCIK(cik))
	if err != nil {
		return nil, fmt.Errorf("list annual filing views: %w", err)
	}

	views := make([]filingview.View, 0, len(payloads))

	for _, payload := range payloads {
		var view filingview.View
		if err := json.Unmarshal(payload, &view); err != nil {
			return nil, fmt.Errorf("decode filing view: %w", err)
		}

		views = append(views, view)
	}

	return views, nil
}

// LoadDividendView loads one company's aggregate dividend view.
func (s *Store) LoadDividendView(ctx context.Context, cik string) (dividendview.View, error) {
	cik = padNumericCIK(cik)

	payload, err := s.queries.GetDividendViewPayload(ctx, cik)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			err = os.ErrNotExist
		}

		return dividendview.View{}, fmt.Errorf("load dividend view for %s: %w", cik, err)
	}

	var view dividendview.View
	if err := json.Unmarshal(payload, &view); err != nil {
		return dividendview.View{}, fmt.Errorf("decode dividend view for %s: %w", cik, err)
	}

	return view, nil
}

func (s *Store) saveViews(ctx context.Context, filing *filingview.View, dividends dividendview.View) error {
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("begin analysis views transaction: %w", err)
	}
	defer func() { _ = tx.Rollback() }()

	queries := s.queries.WithTx(tx)
	if err := saveDividendView(ctx, queries, dividends); err != nil {
		return err
	}

	if filing != nil {
		if err := saveFilingView(ctx, queries, *filing); err != nil {
			return err
		}
	}

	if err := tx.Commit(); err != nil {
		return fmt.Errorf("commit analysis views: %w", err)
	}

	return nil
}
