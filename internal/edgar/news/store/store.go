// Package store persists the disposable SQLite news projection built from
// EDGAR filing selection events.
package store

import (
	"context"
	"database/sql"
	"errors"
	"fmt"

	"wingman.com/chopstick/internal/edgar/news/store/dbgen"
	"wingman.com/chopstick/internal/platform/sqlite"
)

const maxSQLiteInteger = uint64(1<<63 - 1)

// Item is one filing in discovery order. Archived rows use negative
// sequences so they can coexist with events from a recreated stream.
type Item struct {
	Sequence        int64
	AccessionNumber string
	CIK             string
	CompanyName     string
	FormType        string
	FilingDate      string
	FilingURL       string
	FilingPath      string
	SourceFeed      string
	Selected        bool
	SelectionReason string
	SelectionMode   string
	SelectionSet    string
}

// Filter limits the disposable news read model.
type Filter struct {
	Query     string
	CIK       string
	FormType  string
	Selection string
	From      string
	To        string
	Limit     int
}

// Store owns the news SQLite read model.
type Store struct {
	db      *sql.DB
	queries *dbgen.Queries
}

// Initialize opens the news projection and reports whether it created its schema.
func Initialize(ctx context.Context, path string) (*Store, bool, error) {
	db, created, err := sqlite.Initialize(ctx, path, "news", newsSchemaVersion, newsSchema)
	if err != nil {
		return nil, false, err
	}

	store, err := prepare(ctx, db)

	return store, created, err
}

// OpenExisting opens a provisioned news database.
func OpenExisting(ctx context.Context, path string) (*Store, error) {
	db, err := sqlite.OpenExisting(ctx, path, newsSchemaVersion)
	if err != nil {
		return nil, err
	}

	return prepare(ctx, db)
}

// OpenReadOnly opens a provisioned projection for HTTP and operator lookups.
func OpenReadOnly(ctx context.Context, path string) (*Store, error) {
	db, err := sqlite.OpenReadOnly(ctx, path, newsSchemaVersion)
	if err != nil {
		return nil, err
	}

	return prepare(ctx, db)
}

// InspectSchema checks the schema of an existing news database.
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

		return nil, fmt.Errorf("prepare news queries: %w", err)
	}

	return &Store{db: db, queries: queries}, nil
}

// Apply stores an event after it has been durably received from JetStream.
func (s *Store) Apply(ctx context.Context, sequence uint64, eventID string,
	item Item,
) error {
	if sequence > maxSQLiteInteger {
		return fmt.Errorf("store news item: sequence %d exceeds SQLite integer",
			sequence)
	}

	err := s.queries.ApplyNewsItem(ctx, dbgen.ApplyNewsItemParams{
		StreamSequence:  int64(sequence),
		EventID:         eventID,
		AccessionNumber: item.AccessionNumber,
		CIK:             item.CIK,
		CompanyName:     item.CompanyName,
		FormType:        item.FormType,
		FilingDate:      item.FilingDate,
		FilingUrl:       item.FilingURL,
		FilingPath:      item.FilingPath,
		SourceFeed:      item.SourceFeed,
		Selected:        boolInt(item.Selected),
		SelectionReason: item.SelectionReason,
		SelectionMode:   item.SelectionMode,
		SelectionSet:    item.SelectionSet,
	})
	if err != nil {
		return fmt.Errorf("store news item: %w", err)
	}

	return nil
}

// List returns newest discoveries first. Dates are filing dates, not observed
// or processing timestamps.
func (s *Store) List(ctx context.Context, filter Filter) ([]Item, error) {
	if filter.Limit <= 0 || filter.Limit > 500 {
		filter.Limit = 100
	}

	queryPattern := ""
	if filter.Query != "" {
		queryPattern = "%" + filter.Query + "%"
	}

	rows, err := s.queries.ListNewsItems(ctx, dbgen.ListNewsItemsParams{
		QueryPattern: queryPattern,
		CIK:          filter.CIK,
		FormType:     filter.FormType,
		Selected:     selectionValue(filter.Selection),
		FromDate:     filter.From,
		ToDate:       filter.To,
		RowLimit:     int64(filter.Limit),
	})
	if err != nil {
		return nil, fmt.Errorf("query news items: %w", err)
	}

	items := make([]Item, 0, len(rows))
	for _, row := range rows {
		items = append(items, itemFromListRow(row))
	}

	return items, nil
}

// Get returns one observed filing for an explicit on-demand request.
func (s *Store) Get(ctx context.Context, accession string) (Item, error) {
	row, err := s.queries.NewsItem(ctx, accession)
	if err != nil {
		return Item{}, fmt.Errorf("read news item: %w", err)
	}

	return itemFromRow(row), nil
}

func itemFromListRow(row dbgen.ListNewsItemsRow) Item {
	return Item{
		Sequence:        row.StreamSequence,
		AccessionNumber: row.AccessionNumber,
		CIK:             row.CIK,
		CompanyName:     row.CompanyName,
		FormType:        row.FormType,
		FilingDate:      row.FilingDate,
		FilingURL:       row.FilingUrl,
		FilingPath:      row.FilingPath,
		SourceFeed:      row.SourceFeed,
		Selected:        row.Selected != 0,
		SelectionReason: row.SelectionReason,
		SelectionMode:   row.SelectionMode,
		SelectionSet:    row.SelectionSet,
	}
}

func itemFromRow(row dbgen.NewsItemRow) Item {
	return Item{
		Sequence:        row.StreamSequence,
		AccessionNumber: row.AccessionNumber,
		CIK:             row.CIK,
		CompanyName:     row.CompanyName,
		FormType:        row.FormType,
		FilingDate:      row.FilingDate,
		FilingURL:       row.FilingUrl,
		FilingPath:      row.FilingPath,
		SourceFeed:      row.SourceFeed,
		Selected:        row.Selected != 0,
		SelectionReason: row.SelectionReason,
		SelectionMode:   row.SelectionMode,
		SelectionSet:    row.SelectionSet,
	}
}

func selectionValue(selection string) int64 {
	switch selection {
	case "selected":
		return 1
	case "skipped":
		return 0
	default:
		return -1
	}
}

func boolInt(value bool) int64 {
	if value {
		return 1
	}

	return 0
}

// Close closes the disposable read model.
func (s *Store) Close() error {
	return errors.Join(s.queries.Close(), s.db.Close())
}
