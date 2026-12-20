package store

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"strings"
	"sync"
	"time"
	"wingmans/chopstick/internal/constituents"
	"wingmans/chopstick/internal/ingest/edgar/polling/store/dbgen"
	"wingmans/chopstick/internal/platform/sqlite"
)

// Store owns the polling SQLite database and its prepared queries.
type Store struct {
	db      *sql.DB
	queries *dbgen.Queries
	mu      sync.Mutex
}

// Stats summarizes durable ingestion and failure state without exposing the
// polling database schema to callers.
type Stats struct {
	Accessions      int64 `json:"accessions"`
	OutboxPending   int64 `json:"outbox_pending"`
	OutboxPublished int64 `json:"outbox_published"`
	Failures        int64 `json:"failures"`
}

// Initialize creates the polling schema during setup.
func Initialize(ctx context.Context, path string) (*Store, error) {
	db, _, err := sqlite.Initialize(ctx, path, "polling", pollingSchema)
	if err != nil {
		return nil, err
	}

	return prepare(ctx, db)
}

// OpenExisting opens the provisioned polling database.
func OpenExisting(ctx context.Context, path string) (*Store, error) {
	db, err := sqlite.OpenExisting(ctx, path)
	if err != nil {
		return nil, err
	}

	return prepare(ctx, db)
}

// OpenReadOnly opens the filing catalog for readers.
func OpenReadOnly(ctx context.Context, path string) (*Store, error) {
	db, err := sqlite.OpenReadOnly(ctx, path)
	if err != nil {
		return nil, err
	}

	return prepare(ctx, db)
}

// Filing is one catalog entry keyed by SEC accession.
type Filing struct {
	AccessionNumber string
	CIK             string
	CompanyName     string
	FormType        string
	FilingDate      string
	FilingPath      string
	FilingURL       string
	SourceFeed      string
	ProcessedAt     time.Time
}

// FilingFilter controls the filing catalog listing.
type FilingFilter struct {
	Query      string
	CIK        string
	FormType   string
	TopicForms []string
	From       string
	To         string
}

// GetFiling returns the retained reference for an accession.
func (s *Store) GetFiling(ctx context.Context, accession string) (Filing, error) {
	row, err := s.queries.GetFiling(ctx, accession)
	if errors.Is(err, sql.ErrNoRows) {
		err = os.ErrNotExist
	}

	if err != nil {
		return Filing{}, fmt.Errorf("read polling filing %s: %w", accession, err)
	}

	return filingFromRow(row)
}

// ListFilings returns the most recent filings matching the News filters.
func (s *Store) ListFilings(ctx context.Context, filter FilingFilter) ([]Filing, error) {
	cik := filter.CIK
	if normalized, err := normalizeCIK(cik); err == nil {
		cik = normalized
	}

	pattern := ""
	if filter.Query != "" {
		pattern = "%" + filter.Query + "%"
	}

	topicForms, err := json.Marshal(append([]string{}, filter.TopicForms...))
	if err != nil {
		return nil, err
	}

	rows, err := s.queries.ListFilings(ctx, dbgen.ListFilingsParams{
		QueryPattern: pattern,
		FilterCIK:    cik,
		FilterForm:   strings.ToUpper(filter.FormType),
		TopicForms:   string(topicForms),
		FromDate:     filter.From,
		ToDate:       filter.To,
		RowLimit:     100,
	})
	if err != nil {
		return nil, err
	}

	filings := make([]Filing, 0, len(rows))
	for _, row := range rows {
		filing, err := filingFromRow(row)
		if err != nil {
			return nil, err
		}

		filings = append(filings, filing)
	}

	return filings, nil
}

func normalizeCIK(cik string) (string, error) {
	cik = strings.TrimSpace(cik)
	if cik == "" {
		return "", nil
	}

	return constituents.NormalizeCIK(cik)
}

func filingFromRow(row dbgen.ProcessedAccession) (Filing, error) {
	processedAt, err := time.Parse(time.DateTime, row.ProcessedAt)
	if err != nil {
		return Filing{}, fmt.Errorf("read processing time for %s: %w", row.AccessionNumber, err)
	}

	return Filing{
		AccessionNumber: row.AccessionNumber,
		CIK:             row.CIK,
		CompanyName:     row.CompanyName,
		FormType:        row.FormType,
		FilingDate:      row.FilingDate,
		FilingPath:      row.FilingPath,
		FilingURL:       row.FilingURL,
		SourceFeed:      row.SourceFeed,
		ProcessedAt:     processedAt,
	}, nil
}

// ResetWork clears the outbox and failures before repopulating a rebuilt stream.
func (s *Store) ResetWork(ctx context.Context) error {
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback() }()

	queries := s.queries.WithTx(tx)
	if err := queries.ClearOutbox(ctx); err != nil {
		return err
	}

	if err := queries.ClearWorkFailures(ctx); err != nil {
		return err
	}

	return tx.Commit()
}

func prepare(ctx context.Context, db *sql.DB) (*Store, error) {
	queries, err := dbgen.Prepare(ctx, db)
	if err != nil {
		_ = db.Close()

		return nil, fmt.Errorf("prepare polling queries: %w", err)
	}

	return &Store{db: db, queries: queries}, nil
}

// Stats returns the current durable pipeline counts.
func (s *Store) Stats(ctx context.Context) (Stats, error) {
	row, err := s.queries.GetPollingStats(ctx)
	if err != nil {
		return Stats{}, fmt.Errorf("read polling statistics: %w", err)
	}

	return Stats(row), nil
}

// Close terminates the database connection associated with the work store.
func (s *Store) Close() error {
	return errors.Join(s.queries.Close(), s.db.Close())
}

// IndexFiling holds the catalog fields compared with a refreshed SEC index.
type IndexFiling struct {
	FilingDate string
	FormType   string
}

// IndexFilings returns the monitored interval without the News page limit.
func (s *Store) IndexFilings(ctx context.Context, from, through string) (map[string]IndexFiling, error) {
	rows, err := s.queries.ListIndexFilings(ctx, dbgen.ListIndexFilingsParams{
		FromDate: from, ThroughDate: through,
	})
	if err != nil {
		return nil, err
	}

	filings := make(map[string]IndexFiling, len(rows))
	for _, row := range rows {
		filings[row.AccessionNumber] = IndexFiling{FilingDate: row.FilingDate, FormType: row.FormType}
	}

	return filings, nil
}

// MatchDailyFiling keeps the first discovery source but replaces Atom's
// update date with the SEC filing date for the News date filter.
func (s *Store) MatchDailyFiling(ctx context.Context, accession, date string) (string, error) {
	filing, err := s.GetFiling(ctx, accession)
	if err != nil {
		return "", err
	}

	if filing.SourceFeed == "ATOM" && filing.FilingDate != date {
		err = s.queries.SetAtomFilingDate(ctx, dbgen.SetAtomFilingDateParams{
			AccessionNumber: accession, FilingDate: date,
		})
	}

	return filing.SourceFeed, err
}
