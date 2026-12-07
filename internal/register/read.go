package register

import (
	"context"
	"database/sql"
	"fmt"
	"slices"
	"strings"
	"unicode"

	"golang.org/x/text/unicode/norm"

	"wingman.com/chopstick/internal/platform/sqlite"
	"wingman.com/chopstick/internal/register/dbgen"
)

const (
	Confirmed  = "confirmed"
	Candidate  = "candidate"
	Conflict   = "conflicting candidates"
	Unresolved = "unresolved"
)

type Match struct {
	Association

	EntityName   string
	EntitySource string
	LEI          string
}

type Reference struct {
	Security

	UnderlyingISIN string
	Associations   []Match
	Listings       []Listing
}

func (r Reference) Status() string {
	candidates := make(map[string]string)
	conflict := false

	for _, association := range r.Associations {
		if association.CIK == "" {
			continue
		}

		if association.Status == Confirmed {
			return Confirmed
		}

		key := association.EntityID + ":" + association.CIK
		previous := candidates[association.Role]
		conflict = conflict || previous != "" && previous != key
		candidates[association.Role] = key
	}

	switch {
	case conflict:
		return Conflict
	case len(candidates) > 0:
		return Candidate
	default:
		return Unresolved
	}
}

type Snapshot struct {
	Date       string
	references []Reference
}

type Coverage struct {
	Total, Confirmed, Candidates, Conflicts, Unresolved int
}

func (s Snapshot) Coverage() Coverage {
	coverage := Coverage{Total: len(s.references)}
	for _, reference := range s.references {
		switch reference.Status() {
		case Confirmed:
			coverage.Confirmed++
		case Candidate:
			coverage.Candidates++
		case Conflict:
			coverage.Conflicts++
		case Unresolved:
			coverage.Unresolved++
		}
	}

	return coverage
}

func (s Snapshot) Lookup(isin, cik string) ([]Reference, error) {
	isin = strings.TrimSpace(strings.ToUpper(isin))

	cik = strings.TrimSpace(cik)
	if (isin == "") == (cik == "") {
		return nil, fmt.Errorf("%w: supply one ISIN or CIK", ErrInput)
	}

	if isin != "" && !validISIN(isin) {
		return nil, fmt.Errorf("%w: invalid ISIN", ErrInput)
	}

	normalized, err := normalizeCIK(cik)
	if err != nil {
		return nil, err
	}

	var result []Reference

	for _, reference := range s.references {
		if isin != "" && reference.ISIN == isin {
			result = append(result, reference)
		}

		for _, association := range reference.Associations {
			if normalized != "" && association.CIK == normalized {
				result = append(result, reference)

				break
			}
		}
	}

	return result, nil
}

// Search matches each term against the identifiers and names in the dated snapshot.
func (s Snapshot) Search(query string) []Reference {
	terms := strings.Fields(normalizeSearchText(query))
	if len(terms) == 0 {
		return s.references
	}

	var matches []Reference

	for _, reference := range s.references {
		fields := []string{reference.ISIN, reference.CUSIP, reference.FIGI, reference.ShareClass}
		for _, association := range reference.Associations {
			fields = append(fields, association.EntityName, association.CIK, association.LEI)
		}

		for _, listing := range reference.Listings {
			fields = append(fields, listing.Ticker, listing.MIC, listing.FIGI)
		}

		text := normalizeSearchText(strings.Join(fields, " "))

		if !slices.ContainsFunc(terms, func(term string) bool { return !strings.Contains(text, term) }) {
			matches = append(matches, reference)
		}
	}

	return matches
}

func normalizeSearchText(value string) string {
	return strings.Map(func(char rune) rune {
		if unicode.Is(unicode.Mn, char) {
			return -1
		}

		return unicode.ToLower(char)
	}, norm.NFD.String(value))
}

func (r Register) Snapshot(ctx context.Context, date string) (Snapshot, error) {
	asOf, err := AsOf(date)

	result := Snapshot{Date: asOf}
	if err != nil {
		return result, err
	}

	db, err := sqlite.OpenReadOnly(ctx, r.Database, schemaVersion)
	if err != nil {
		return result, setupError(err)
	}

	defer func() { _ = db.Close() }()

	tx, err := db.BeginTx(ctx, &sql.TxOptions{ReadOnly: true})
	if err != nil {
		return result, err
	}

	defer func() { _ = tx.Rollback() }()

	queries := dbgen.New(tx)

	references, err := loadSecurities(ctx, queries, asOf)
	if err != nil {
		return result, err
	}

	index := make(map[string]*Reference, len(references))
	for i := range references {
		index[references[i].ID] = &references[i]
	}

	if err := loadListings(ctx, queries, asOf, index); err != nil {
		return result, err
	}

	if err := loadAssociations(ctx, queries, asOf, index); err != nil {
		return result, err
	}

	result.references = references

	return result, tx.Commit()
}

func loadSecurities(ctx context.Context, queries *dbgen.Queries, date string) ([]Reference, error) {
	rows, err := queries.SecuritiesAsOf(ctx, date)
	if err != nil {
		return nil, err
	}

	var references []Reference

	for _, row := range rows {
		entry := Reference{
			ID: row.ID, ISIN: row.ISIN, CUSIP: row.CUSIP, FIGI: row.FIGI,
			Kind: row.Kind, ShareClass: row.ShareClass, FirstSeen: row.FirstSeen, Source: row.Source,
			UnderlyingISIN: row.UnderlyingISIN,
		}
		if row.UnderlyingID.String != "" {
			entry.Underlying = &Underlying{
				SecurityID: row.UnderlyingID.String, UnderlyingUnits: int(row.UnderlyingUnits),
				DepositaryUnits: int(row.DepositaryUnits), Source: row.UnderlyingSource,
			}
		}

		references = append(references, entry)
	}

	return references, nil
}

func loadListings(ctx context.Context, queries *dbgen.Queries, date string, index map[string]*Reference) error {
	rows, err := queries.ListingsAsOf(ctx, date)
	if err != nil {
		return err
	}

	for _, row := range rows {
		if reference := index[row.SecurityID]; reference != nil {
			reference.Listings = append(reference.Listings, Listing{
				ID: row.ID, SecurityID: row.SecurityID, Ticker: row.Ticker, MIC: row.MIC, FIGI: row.FIGI,
				From: row.ValidFrom, To: row.ValidTo, Source: row.Source, EndSource: row.EndSource,
			})
		}
	}

	return nil
}

func loadAssociations(ctx context.Context, queries *dbgen.Queries, date string, index map[string]*Reference) error {
	rows, err := queries.AssociationsAsOf(ctx, date)
	if err != nil {
		return err
	}

	for _, row := range rows {
		if reference := index[row.SecurityID]; reference != nil {
			reference.Associations = append(reference.Associations, Match{
				ID: row.ID, SecurityID: row.SecurityID, EntityID: row.EntityID, CIK: row.CIK,
				Role: row.Role, Status: row.Status, VerifiedOn: row.VerifiedOn,
				From: row.ValidFrom, To: row.ValidTo, Source: row.Source, EndSource: row.EndSource,
				EntityName: row.EntityName, LEI: row.LEI, EntitySource: row.EntitySource,
			})
		}
	}

	return nil
}

type BatchStatus struct {
	ID, State, StartedAt, FinishedAt, LastError string
	Attempts, Processed, Total                  int
}

// BatchStatus reports retained files even if their projection has been lost.
func (r Register) BatchStatus(ctx context.Context) ([]BatchStatus, error) {
	db, err := sqlite.OpenReadOnly(ctx, r.Database, schemaVersion)
	if err != nil {
		return nil, setupError(err)
	}
	defer func() { _ = db.Close() }()

	files, err := r.files()
	if err != nil {
		return nil, err
	}

	rows, err := dbgen.New(db).BatchStatuses(ctx)
	if err != nil {
		return nil, err
	}

	known := make(map[string]BatchStatus, len(files))

	for _, row := range rows {
		status := BatchStatus{
			ID: row.BatchID, StartedAt: row.StartedAt.String, FinishedAt: row.FinishedAt.String,
			LastError: row.LastError.String, Attempts: int(row.Attempts.Int64),
			Processed: int(row.Processed.Int64), Total: int(row.Total.Int64),
		}
		if row.Applied {
			status.State = "applied"
		}

		known[status.ID] = status
	}

	result := make([]BatchStatus, 0, len(files))
	for _, file := range slices.Backward(files) {
		status := known[file.id()]

		status.ID = file.id()
		if status.State == "" {
			status.State = file.state
		}

		result = append(result, status)
	}

	return result, nil
}
