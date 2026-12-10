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

const timestampLayout = "2006-01-02 15:04:05.999999999-07:00"

// Store is the SQLite-backed read model for normalized filing data.
type Store struct {
	db      *sql.DB
	queries *dbgen.Queries
}

// Initialize prepares the analysis database for use by setup.
func Initialize(ctx context.Context, path string) (*Store, error) {
	db, _, err := sqlite.Initialize(ctx, path, "analysis", analysisSchemaVersion, analysisSchema)
	if err != nil {
		return nil, err
	}

	return prepare(ctx, db)
}

// OpenExisting opens a provisioned analysis database.
func OpenExisting(ctx context.Context, path string) (*Store, error) {
	db, err := sqlite.OpenExisting(ctx, path, analysisSchemaVersion)
	if err != nil {
		return nil, err
	}

	return prepare(ctx, db)
}

// OpenReadOnly opens a provisioned analysis database for inspection.
func OpenReadOnly(ctx context.Context, path string) (*Store, error) {
	db, err := sqlite.OpenReadOnly(ctx, path, analysisSchemaVersion)
	if err != nil {
		return nil, err
	}

	return prepare(ctx, db)
}

// InspectSchema checks the schema of an existing analysis database.
func InspectSchema(ctx context.Context, path string) error {
	store, err := OpenReadOnly(ctx, path)
	if err != nil {
		return err
	}

	return store.Close()
}

func prepare(ctx context.Context, db *sql.DB) (*Store, error) {
	db.SetMaxOpenConns(1)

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
	view.Metadata.CIK = padNumericCIK(view.Metadata.CIK)

	payload, err := json.Marshal(view)
	if err != nil {
		return fmt.Errorf("encode filing view: %w", err)
	}

	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("begin filing view transaction: %w", err)
	}
	defer func() { _ = tx.Rollback() }()

	metadata := view.Metadata
	queries := s.queries.WithTx(tx)

	if err := queries.UpsertFilingView(ctx, dbgen.UpsertFilingViewParams{
		CIK:           metadata.CIK,
		Accession:     metadata.Accession,
		FormType:      metadata.FormType,
		FilingDate:    metadata.FilingDate,
		ReportDate:    metadata.ReportDate,
		Company:       metadata.Company,
		Status:        view.Counts.Status,
		FactCount:     int64(view.Counts.Facts),
		SchemaVersion: int64(view.SchemaVersion),
		Payload:       payload,
		UpdatedAt:     time.Now().UTC().Format(timestampLayout),
	}); err != nil {
		return fmt.Errorf("save filing view: %w", err)
	}

	if err := tx.Commit(); err != nil {
		return fmt.Errorf("commit filing view: %w", err)
	}

	return nil
}

// HasFilingView reports whether one filing has been fully materialized.
func (s *Store) HasFilingView(ctx context.Context, cik, accession string) (bool, error) {
	cik = padNumericCIK(cik)

	exists, err := s.queries.HasFilingView(ctx, dbgen.HasFilingViewParams{
		CIK:       cik,
		Accession: accession,
	})
	if err != nil {
		return false, fmt.Errorf("check filing view: %w", err)
	}

	return exists, nil
}

// HasReusableFilingView reports whether the stored view has a status eligible
// for reuse. Callers check source identity separately.
func (s *Store) HasReusableFilingView(ctx context.Context, cik, accession string) (bool, error) {
	cik = padNumericCIK(cik)

	status, err := s.queries.FilingViewStatus(
		ctx,
		dbgen.FilingViewStatusParams{CIK: cik, Accession: accession},
	)
	if errors.Is(err, sql.ErrNoRows) {
		return false, nil
	}

	if err != nil {
		return false, fmt.Errorf("check filing view status: %w", err)
	}

	return status == "complete" || status == "no_xbrl" || status == "unsupported", nil
}

// SaveDividendView atomically replaces a company's aggregate dividend view
// and its queryable event and observation projections.
func (s *Store) SaveDividendView(ctx context.Context, view dividendview.View) error {
	view.CIK = padNumericCIK(view.CIK)

	payload, err := json.Marshal(view)
	if err != nil {
		return fmt.Errorf("encode dividend view: %w", err)
	}

	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("begin dividend view transaction: %w", err)
	}
	defer func() { _ = tx.Rollback() }()

	now := time.Now().UTC().Format(timestampLayout)
	queries := s.queries.WithTx(tx)

	if err := queries.UpsertDividendView(
		ctx,
		dbgen.UpsertDividendViewParams{
			CIK:           view.CIK,
			Company:       view.Company,
			SchemaVersion: int64(view.SchemaVersion),
			Payload:       payload,
			UpdatedAt:     now,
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

		if err := queries.InsertDividendEvent(
			ctx,
			dbgen.InsertDividendEventParams{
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

		if err := queries.InsertDividendObservation(
			ctx,
			dbgen.InsertDividendObservationParams{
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

	if err := tx.Commit(); err != nil {
		return fmt.Errorf("commit dividend view: %w", err)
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
	cik = padNumericCIK(cik)

	payload, err := s.queries.FilingViewPayload(
		ctx,
		dbgen.FilingViewPayloadParams{CIK: cik, Accession: accession},
	)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return filingview.View{}, os.ErrNotExist
		}

		return filingview.View{}, fmt.Errorf("load filing view: %w", err)
	}

	var view filingview.View
	if err := json.Unmarshal(payload, &view); err != nil {
		return filingview.View{}, fmt.Errorf("decode filing view: %w", err)
	}

	return view, nil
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

	payload, err := s.queries.DividendViewPayload(ctx, cik)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return dividendview.View{}, os.ErrNotExist
		}

		return dividendview.View{}, fmt.Errorf("load dividend view: %w", err)
	}

	var view dividendview.View
	if err := json.Unmarshal(payload, &view); err != nil {
		return dividendview.View{}, fmt.Errorf("decode dividend view: %w", err)
	}

	return view, nil
}
