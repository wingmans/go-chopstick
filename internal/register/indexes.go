package register

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"net/url"
	"slices"
	"strings"
	"wingmans/chopstick/internal/constituents"
	"wingmans/chopstick/internal/platform/sqlite"
	"wingmans/chopstick/internal/register/dbgen"
)

type Index struct {
	ID, Name, Provider, YahooTicker string
}

var ErrIndexNotFound = errors.New("index or snapshot not found")

// Indexes returns the indexes supported by the constituent workflow.
func Indexes() []Index {
	return []Index{
		{"sp500", "S&P 500", "S&P Dow Jones Indices", "^GSPC"},
		{"nasdaq100", "Nasdaq-100", "Nasdaq", "^NDX"},
	}
}

func indexDefinition(id string) (Index, error) {
	for _, index := range Indexes() {
		if index.ID == id {
			return index, nil
		}
	}

	return Index{}, fmt.Errorf("%w: unknown index %q", ErrIndexNotFound, id)
}

type IndexHistory struct {
	Index        Index
	Snapshot     constituents.Set
	Dates        []string
	PreviousDate string
	Changes      IndexChanges
}

// FillIndexIdentifiers adds identifiers from unambiguous confirmed Register listings.
func (r Register) FillIndexIdentifiers(ctx context.Context, set *constituents.Set) error {
	db, err := sqlite.OpenReadOnly(ctx, r.Database)
	if err != nil {
		return setupError(err)
	}
	defer func() { _ = db.Close() }()

	rows, err := dbgen.New(db).ListConfirmedIndexIdentifiers(ctx, set.AsOf)
	if err != nil {
		return err
	}

	type identity struct{ cik, ticker string }

	byIdentity := make(map[identity][]dbgen.ListConfirmedIndexIdentifiersRow)

	for _, row := range rows {
		key := identity{row.CIK, constituents.NormalizeTicker(row.Ticker)}
		byIdentity[key] = append(byIdentity[key], row)
	}

	for i := range set.Members {
		member := &set.Members[i]

		matches := byIdentity[identity{member.CIK, constituents.NormalizeTicker(member.Ticker)}]
		if len(matches) == 1 && member.ISIN == "" && member.MIC == "" {
			member.ISIN, member.MIC = matches[0].ISIN, matches[0].MIC
		}
	}

	return nil
}

// IndexHistory loads an exact observation, or the latest one when date is empty.
func (r Register) IndexHistory(ctx context.Context, id, date string) (IndexHistory, error) {
	index, err := indexDefinition(id)
	if err != nil {
		return IndexHistory{}, err
	}

	if date != "" && !validDate(date) {
		return IndexHistory{}, fmt.Errorf("%w: expected a snapshot date in YYYY-MM-DD format", ErrInput)
	}

	db, err := sqlite.OpenReadOnly(ctx, r.Database)
	if err != nil {
		return IndexHistory{}, setupError(err)
	}

	defer func() { _ = db.Close() }()

	return loadIndexHistory(ctx, dbgen.New(db), index, date)
}

func loadIndexHistory(ctx context.Context, q *dbgen.Queries, index Index, date string) (IndexHistory, error) {
	history := IndexHistory{Index: index}

	rows, err := q.ListIndexSnapshots(ctx, index.ID)
	if err != nil {
		return history, err
	}

	for _, row := range rows {
		history.Dates = append(history.Dates, row.ObservedOn)
	}

	if len(rows) == 0 && date == "" {
		return history, nil
	}

	position := 0
	if date != "" {
		position = slices.Index(history.Dates, date)
		if position < 0 {
			return history, fmt.Errorf("%w: no %s snapshot for %s", ErrIndexNotFound, index.Name, date)
		}
	}

	history.Snapshot, err = loadIndexSet(ctx, q, rows[position])
	if err != nil || position+1 == len(rows) {
		return history, err
	}

	previous, err := loadIndexSet(ctx, q, rows[position+1])
	if err != nil {
		return history, err
	}

	history.PreviousDate = previous.AsOf
	history.Changes = compareIndexMembers(previous.Members, history.Snapshot.Members)

	return history, nil
}

func loadIndexSet(ctx context.Context, q *dbgen.Queries, snapshot dbgen.IndexSnapshot) (constituents.Set, error) {
	set := constituents.Set{Name: snapshot.IndexID, AsOf: snapshot.ObservedOn, Source: snapshot.SourceURL}

	rows, err := q.ListIndexMembers(ctx, snapshot.ID)
	for _, row := range rows {
		set.Members = append(set.Members, constituents.Member{
			Ticker: row.Ticker, CIK: row.CIK, Name: row.Name, MIC: row.MIC.String, ISIN: row.ISIN.String,
		})
	}

	return set, err
}

func validateIndexSet(set *constituents.Set) error {
	if _, err := indexDefinition(set.Name); err != nil {
		return err
	}

	minMembers, maxMembers := 500, 550
	if set.Name == "nasdaq100" {
		minMembers, maxMembers = 100, 110
	}

	if count := len(set.Members); count < minMembers || count > maxMembers {
		return fmt.Errorf("%s snapshot has %d members, expected %d–%d", set.Name, count, minMembers, maxMembers)
	}

	if !validDate(set.AsOf) {
		return fmt.Errorf("invalid %s snapshot date %q", set.Name, set.AsOf)
	}

	source, err := url.Parse(set.Source)
	if err != nil || source.Hostname() == "" || (source.Scheme != "https" && source.Scheme != "http") || source.User != nil {
		return fmt.Errorf("%s snapshot needs an HTTP or HTTPS source URL", set.Name)
	}

	for i := range set.Members {
		member := &set.Members[i]
		member.Ticker = constituents.NormalizeTicker(member.Ticker)
		member.MIC = strings.ToUpper(strings.TrimSpace(member.MIC))

		member.ISIN = strings.ToUpper(strings.TrimSpace(member.ISIN))
		if strings.Trim(member.Ticker, "ABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789-") != "" || strings.Trim(member.CIK, "0 ") == "" {
			return fmt.Errorf("invalid ticker or CIK for member %q", member.Ticker)
		}

		if member.MIC != "" && !validIdentifier(member.MIC, 4) {
			return fmt.Errorf("invalid MIC %q for %s", member.MIC, member.Ticker)
		}

		if member.ISIN != "" && !validISIN(member.ISIN) {
			return fmt.Errorf("invalid ISIN %q for %s", member.ISIN, member.Ticker)
		}
	}

	return set.Validate()
}

func saveIndexSet(ctx context.Context, db *sql.DB, index Index, set constituents.Set) error {
	tx, err := db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback() }()

	q := dbgen.New(db).WithTx(tx)
	if err := q.CreateIndex(ctx, dbgen.CreateIndexParams{ID: index.ID, Name: index.Name, Provider: index.Provider}); err != nil {
		return err
	}

	snapshotID, err := q.CreateIndexSnapshot(ctx, dbgen.CreateIndexSnapshotParams{
		IndexID: index.ID, ObservedOn: set.AsOf, SourceURL: set.Source,
	})
	if errors.Is(err, sql.ErrNoRows) {
		row, err := q.GetIndexSnapshot(ctx, dbgen.GetIndexSnapshotParams{IndexID: index.ID, ObservedOn: set.AsOf})
		if err != nil {
			return err
		}

		stored, err := loadIndexSet(ctx, q, row)
		if err != nil {
			return err
		}

		return compareIndexSnapshots(stored, set)
	}

	if err != nil {
		return err
	}

	for _, member := range set.Members {
		if err := q.CreateIndexMember(ctx, dbgen.CreateIndexMemberParams{
			SnapshotID: snapshotID, Ticker: member.Ticker, CIK: member.CIK, Name: member.Name,
			MIC: submissionText(member.MIC), ISIN: submissionText(member.ISIN),
		}); err != nil {
			return err
		}
	}

	return tx.Commit()
}

func compareIndexSnapshots(a, b constituents.Set) error {
	if a.Name != b.Name || a.AsOf != b.AsOf || a.Source != b.Source || !slices.Equal(a.Members, b.Members) {
		return fmt.Errorf("conflicting %s snapshot for %s; retain one snapshot per date", b.Name, b.AsOf)
	}

	return nil
}
