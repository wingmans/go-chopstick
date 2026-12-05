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
	terms := strings.Fields(searchText(query))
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

		text := searchText(strings.Join(fields, " "))

		if !slices.ContainsFunc(terms, func(term string) bool { return !strings.Contains(text, term) }) {
			matches = append(matches, reference)
		}
	}

	return matches
}

func searchText(value string) string {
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

	references, err := loadSecurities(ctx, tx, asOf)
	if err != nil {
		return result, err
	}

	index := make(map[string]*Reference, len(references))
	for i := range references {
		index[references[i].ID] = &references[i]
	}

	if err := loadListings(ctx, tx, asOf, index); err != nil {
		return result, err
	}

	if err := loadAssociations(ctx, tx, asOf, index); err != nil {
		return result, err
	}

	result.references = references

	return result, tx.Commit()
}

func loadSecurities(ctx context.Context, tx *sql.Tx, date string) ([]Reference, error) {
	rows, err := tx.QueryContext(ctx, `
		SELECT s.id, s.isin, s.cusip, s.figi, s.kind, s.share_class, s.first_seen, s.source,
		       COALESCE(s.underlying_id, ''), s.underlying_units, s.depositary_units,
		       s.underlying_source, COALESCE(u.isin, '')
		FROM register_securities s LEFT JOIN register_securities u ON u.id = s.underlying_id
		WHERE s.first_seen <= ? ORDER BY s.isin`, date)
	if err != nil {
		return nil, err
	}
	defer func() { _ = rows.Close() }()

	var references []Reference

	for rows.Next() {
		var (
			entry      Reference
			underlying Underlying
		)

		err := rows.Scan(&entry.ID, &entry.ISIN, &entry.CUSIP, &entry.FIGI, &entry.Kind, &entry.ShareClass,
			&entry.FirstSeen, &entry.Source, &underlying.SecurityID, &underlying.UnderlyingUnits, &underlying.DepositaryUnits,
			&underlying.Source, &entry.UnderlyingISIN)
		if err != nil {
			return nil, err
		}

		if underlying.SecurityID != "" {
			entry.Underlying = &underlying
		}

		references = append(references, entry)
	}

	return references, rows.Err()
}

func loadListings(ctx context.Context, tx *sql.Tx, date string, index map[string]*Reference) error {
	rows, err := tx.QueryContext(ctx, `
		SELECT id, security_id, ticker, mic, figi, valid_from, valid_to, source, end_source
		FROM register_listings
		WHERE valid_from <= ? AND (valid_to = '' OR valid_to > ?)
		ORDER BY ticker, mic, id`, date, date)
	if err != nil {
		return err
	}
	defer func() { _ = rows.Close() }()

	for rows.Next() {
		var entry Listing

		err := rows.Scan(&entry.ID, &entry.SecurityID, &entry.Ticker, &entry.MIC, &entry.FIGI,
			&entry.From, &entry.To, &entry.Source, &entry.EndSource)
		if err != nil {
			return err
		}

		if reference := index[entry.SecurityID]; reference != nil {
			reference.Listings = append(reference.Listings, entry)
		}
	}

	return rows.Err()
}

func loadAssociations(ctx context.Context, tx *sql.Tx, date string, index map[string]*Reference) error {
	rows, err := tx.QueryContext(ctx, `
		SELECT a.id, a.security_id, a.entity_id, a.cik, a.role, a.status, a.verified_on,
		       a.valid_from, a.valid_to, a.source, a.end_source, e.name, e.lei, e.source
		FROM register_associations a JOIN register_entities e ON e.id = a.entity_id
		WHERE a.valid_from <= ? AND (a.valid_to = '' OR a.valid_to > ?)
		ORDER BY a.role, a.cik, a.id`, date, date)
	if err != nil {
		return err
	}
	defer func() { _ = rows.Close() }()

	for rows.Next() {
		var entry Match

		err := rows.Scan(&entry.ID, &entry.SecurityID, &entry.EntityID, &entry.CIK, &entry.Role,
			&entry.Status, &entry.VerifiedOn, &entry.From, &entry.To, &entry.Source,
			&entry.EndSource, &entry.EntityName, &entry.LEI, &entry.EntitySource)
		if err != nil {
			return err
		}

		if reference := index[entry.SecurityID]; reference != nil {
			reference.Associations = append(reference.Associations, entry)
		}
	}

	return rows.Err()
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

	rows, err := db.QueryContext(ctx, `
		SELECT f.batch_id, a.started_at, a.finished_at, a.attempts,
		       a.processed, a.total, a.last_error, r.batch_id IS NOT NULL
		FROM (SELECT batch_id FROM register_attempts UNION SELECT batch_id FROM register_receipts) f
		LEFT JOIN register_attempts a ON a.batch_id = f.batch_id
		LEFT JOIN register_receipts r ON r.batch_id = f.batch_id`)
	if err != nil {
		return nil, err
	}

	defer func() { _ = rows.Close() }()

	known := make(map[string]BatchStatus, len(files))

	for rows.Next() {
		var (
			status                        BatchStatus
			started, finished, diagnostic sql.NullString
			attempts, processed, total    sql.NullInt64
			applied                       bool
		)

		err := rows.Scan(&status.ID, &started, &finished, &attempts, &processed, &total, &diagnostic, &applied)
		if err != nil {
			return nil, err
		}

		status.StartedAt, status.FinishedAt, status.LastError = started.String, finished.String, diagnostic.String

		status.Attempts, status.Processed, status.Total = int(attempts.Int64), int(processed.Int64), int(total.Int64)
		if applied {
			status.State = "applied"
		}

		known[status.ID] = status
	}

	if err := rows.Err(); err != nil {
		return nil, err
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
