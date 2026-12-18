package register

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"slices"
	"strings"
	"unicode"
	"wingmans/chopstick/internal/constituents"
	"wingmans/chopstick/internal/platform/sqlite"
	"wingmans/chopstick/internal/register/dbgen"

	"golang.org/x/text/unicode/norm"
)

func (s Securities) Lookup(isin, cik string) ([]Reference, error) {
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

func normalizeSearchText(value string) string {
	return strings.Map(func(char rune) rune {
		if unicode.Is(unicode.Mn, char) {
			return -1
		}

		return unicode.ToLower(char)
	}, norm.NFD.String(value))
}

func normalizeSearchName(name string) string {
	return strings.Join(strings.Fields(normalizeSearchText(name)), " ")
}

type SearchFilter struct {
	Query  string
	Ticker string
	CIK    string
	SIC    string
	AsOf   string
}

type SearchResult struct {
	Filer    *Filer
	Security *Reference
	SICCodes []string
}

type Filer struct {
	ID            string
	CIK           string
	Name          string
	ObservedOn    string
	Source        string
	LEI           string
	EntityType    FilerValue
	Phone         FilerValue
	Website       FilerValue
	IRWebsite     FilerValue
	FiscalYearEnd FilerValue
	SIC           Industry
	Business      FilerAddress
	Mailing       FilerAddress
	Names         []FilerName
	Securities    []Reference
}

type FilerValue struct {
	Value      string
	ObservedOn string
}

// ListingTickers excludes expired listings from the profile's listing history.
func (f *Filer) ListingTickers(asOf string) []string {
	var tickers []string

	for _, security := range f.Securities {
		for _, listing := range security.Listings {
			if listing.From <= asOf && (listing.To == "" || listing.To > asOf) {
				tickers = append(tickers, listing.Ticker)
			}
		}
	}

	slices.Sort(tickers)

	return slices.Compact(tickers)
}

type Industry struct {
	Code             string
	Title            string
	FiledTitle       string
	ObservedOn       string
	DictionarySource string
}

type FilerAddress struct {
	Street1    string
	Street2    string
	City       string
	RegionCode string
	Region     string
	PostalCode string
	Country    string
	ObservedOn string
}

type FilerName struct {
	Name       string
	ObservedOn string
	From       string
	To         string
}

// SearchPage loads company summaries for the Register grid.
// The ticker prefix uses known listings and the latest eligible index snapshots.
func (r Register) SearchPage(ctx context.Context, filter SearchFilter, offset, limit int) ([]SearchResult, error) {
	offset, limit = max(0, offset), max(0, limit)

	asOf, err := AsOf(filter.AsOf)
	if err != nil {
		return nil, err
	}

	firstCode, lastCode, err := sicRange(filter.SIC)
	if err != nil {
		return nil, err
	}

	db, err := sqlite.OpenReadOnly(ctx, r.Database)
	if err != nil {
		return nil, setupError(err)
	}
	defer func() { _ = db.Close() }()

	tx, err := db.BeginTx(ctx, &sql.TxOptions{ReadOnly: true})
	if err != nil {
		return nil, err
	}
	defer func() { _ = tx.Rollback() }()

	queries := dbgen.New(tx)
	query := strings.TrimSpace(filter.Query)

	var prefix string

	ticker := constituents.NormalizeTicker(filter.Ticker)
	if ticker != "" {
		prefix = globPrefix(ticker)

		ciks, err := queries.ListTickerCIKsAsOf(ctx, dbgen.ListTickerCIKsAsOfParams{Prefix: prefix, AsOf: asOf})
		if err != nil {
			return nil, err
		}

		if len(ciks) > 0 || query != "" {
			results, err := tickerFilers(ctx, queries, asOf, ciks, query, firstCode, lastCode)
			if err != nil {
				return nil, err
			}

			start := min(offset, len(results))
			end := start + min(limit, len(results)-start)

			return results[start:end], tx.Commit()
		}

		query = ticker
	}

	if query != "" {
		matchesTicker := func(candidate string) bool {
			if ticker != "" {
				return strings.HasPrefix(constituents.NormalizeTicker(candidate), ticker)
			}

			return strings.EqualFold(query, candidate)
		}
		// SQLite's NOCASE handles ASCII. Apply the same Unicode folding as
		// the listing search to the returned candidates.
		candidates, err := queries.ListTickerCandidatesAsOf(ctx, dbgen.ListTickerCandidatesAsOfParams{
			Ticker: strings.ToUpper(strings.ToLower(query)), Prefix: prefix, AsOf: asOf,
		})
		if err != nil {
			return nil, err
		}

		if slices.ContainsFunc(candidates, matchesTicker) {
			securities, err := loadReferences(ctx, queries, asOf)
			if err != nil {
				return nil, err
			}

			var results []SearchResult

			matches := securities.searchListings(matchesTicker)
			if err := visitTickerMatches(ctx, queries, securities, matches, firstCode, lastCode, func(result SearchResult) error {
				results = append(results, result)

				return nil
			}); err != nil {
				return nil, err
			}

			start := min(offset, len(results))
			end := start + min(limit, len(results)-start)

			return results[start:end], tx.Commit()
		}
	}

	if ticker != "" {
		return nil, tx.Commit()
	}

	rows, err := listFilerSummaries(ctx, queries, query, asOf, firstCode, lastCode, offset, limit)
	if err != nil {
		return nil, err
	}

	if len(rows) == 0 {
		return nil, tx.Commit()
	}

	ciks := make([]string, 0, len(rows))
	for _, row := range rows {
		ciks = append(ciks, row.CIK)
	}

	profiles, err := listFilerProfileFields(ctx, queries, asOf, ciks)
	if err != nil {
		return nil, err
	}

	byCIK := make(map[string]dbgen.ListFilerProfileFieldsAsOfRow, len(profiles))
	for _, row := range profiles {
		byCIK[row.CIK] = row
	}

	results := make([]SearchResult, 0, len(rows))
	for _, row := range rows {
		profile := byCIK[row.CIK]
		results = append(results, SearchResult{Filer: &Filer{
			CIK: row.CIK, Name: row.Name, SIC: Industry{Code: row.SICCode},
			Website: FilerValue{Value: profile.Website}, IRWebsite: FilerValue{Value: profile.IRWebsite},
			FiscalYearEnd: FilerValue{Value: profile.FiscalYearEnd},
		}})
	}

	return results, tx.Commit()
}

func tickerFilers(ctx context.Context, queries *dbgen.Queries, asOf string, ciks []string,
	query, firstCode, lastCode string,
) ([]SearchResult, error) {
	name := normalizeSearchName(query)
	if query != "" && name == "" {
		return nil, nil
	}

	var results []SearchResult

	for _, cik := range ciks {
		filer, err := loadFiler(ctx, queries, asOf, cik)
		if err != nil {
			return nil, err
		}

		if filer.CIK == "" || !strings.HasPrefix(normalizeSearchName(filer.Name), name) ||
			(firstCode != "" && (filer.SIC.Code < firstCode || filer.SIC.Code > lastCode)) {
			continue
		}

		results = append(results, SearchResult{Filer: &filer})
	}

	slices.SortStableFunc(results, func(a, b SearchResult) int {
		return strings.Compare(normalizeSearchName(a.Filer.Name), normalizeSearchName(b.Filer.Name))
	})

	return results, nil
}

func listFilerProfileFields(ctx context.Context, queries *dbgen.Queries, asOf string, ciks []string) ([]dbgen.ListFilerProfileFieldsAsOfRow, error) {
	cikJSON, err := json.Marshal(ciks)
	if err != nil {
		return nil, err
	}

	return queries.ListFilerProfileFieldsAsOf(ctx, dbgen.ListFilerProfileFieldsAsOfParams{AsOf: asOf, CIKJSON: string(cikJSON)})
}

func listFilerSummaries(ctx context.Context, queries *dbgen.Queries, query, asOf, firstCode, lastCode string,
	offset, limit int,
) ([]dbgen.ListFilerSummariesRow, error) {
	if query == "" && firstCode != "" {
		rows, err := queries.ListFilerSummariesBySIC(ctx, dbgen.ListFilerSummariesBySICParams{
			FirstCode: sql.NullString{String: firstCode, Valid: true},
			LastCode:  sql.NullString{String: lastCode, Valid: true},
			AsOf:      asOf, PageOffset: int64(offset), PageSize: int64(limit),
		})
		if err != nil {
			return nil, err
		}

		summaries := make([]dbgen.ListFilerSummariesRow, 0, len(rows))
		for _, row := range rows {
			summaries = append(summaries, dbgen.ListFilerSummariesRow(row))
		}

		return summaries, nil
	}

	name := normalizeSearchName(query)
	if query != "" && name == "" {
		return nil, nil
	}

	return queries.ListFilerSummaries(ctx, dbgen.ListFilerSummariesParams{
		Prefix: globPrefix(name), AsOf: asOf, FirstCode: firstCode, LastCode: lastCode,
		PageOffset: int64(offset), PageSize: int64(limit),
	})
}

func globPrefix(value string) string {
	return strings.NewReplacer("[", "[[]", "*", "[*]", "?", "[?]").Replace(value) + "*"
}

// Search finds companies by name prefix or SIC and securities by ticker.
// A direct CIK lookup includes listing history for linked securities.
func (r Register) Search(ctx context.Context, filter SearchFilter, visit func(SearchResult) error) error {
	cik, err := normalizeCIK(filter.CIK)
	if err != nil {
		return err
	}

	query := strings.TrimSpace(filter.Query)

	firstCode, lastCode, err := sicRange(filter.SIC)
	if err != nil {
		return err
	}

	if cik == "" && query == "" && firstCode == "" {
		return nil
	}

	asOf, err := AsOf(filter.AsOf)
	if err != nil {
		return err
	}

	db, err := sqlite.OpenReadOnly(ctx, r.Database)
	if err != nil {
		return setupError(err)
	}
	defer func() { _ = db.Close() }()

	tx, err := db.BeginTx(ctx, &sql.TxOptions{ReadOnly: true})
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback() }()

	queries := dbgen.New(tx)

	securities, err := loadReferences(ctx, queries, asOf)
	if err != nil {
		return err
	}

	if cik == "" && query != "" {
		if matches := securities.searchTicker(query); len(matches) != 0 {
			if err := visitTickerMatches(ctx, queries, securities, matches, firstCode, lastCode, visit); err != nil {
				return err
			}

			return tx.Commit()
		}
	}

	candidates := []string{cik}
	if cik == "" {
		rows, err := listFilerSummaries(ctx, queries, query, asOf, firstCode, lastCode, 0, -1)
		if err != nil {
			return err
		}

		candidates = make([]string, 0, len(rows))
		for _, row := range rows {
			candidates = append(candidates, row.CIK)
		}
	}

	links := securities.confirmedFilers()

	for _, candidate := range candidates {
		filer, err := loadFiler(ctx, queries, securities.AsOf, candidate)
		if err != nil {
			return err
		}

		if filer.CIK == "" {
			continue
		}

		if cik != "" && firstCode != "" && (filer.SIC.Code < firstCode || filer.SIC.Code > lastCode) {
			continue
		}

		if link, ok := links[filer.CIK]; ok {
			filer.ID, filer.LEI, filer.Securities = link.id, link.lei, link.securities
		}

		if cik != "" {
			if err := loadFilerDetails(ctx, queries, securities.AsOf, &filer); err != nil {
				return err
			}

			filer.Securities, err = loadListingHistory(ctx, queries, securities.AsOf, filer.Securities)
			if err != nil {
				return err
			}
		}

		if err := visit(SearchResult{Filer: &filer}); err != nil {
			return err
		}
	}

	return tx.Commit()
}

func visitTickerMatches(ctx context.Context, queries *dbgen.Queries, securities Securities, matches []Reference,
	firstCode, lastCode string, visit func(SearchResult) error,
) error {
	links := securities.confirmedFilers()
	byCIK := make(map[string]string)

	for _, ref := range matches {
		codes, err := securitySICCodes(ctx, queries, securities.AsOf, ref, links, byCIK)
		if err != nil {
			return err
		}

		if firstCode != "" && !slices.ContainsFunc(codes, func(code string) bool {
			return code >= firstCode && code <= lastCode
		}) {
			continue
		}

		if err := visit(SearchResult{Security: &ref, SICCodes: codes}); err != nil {
			return err
		}
	}

	return nil
}

func securitySICCodes(ctx context.Context, queries *dbgen.Queries, asOf string, ref Reference,
	links map[string]filerLink, byCIK map[string]string,
) ([]string, error) {
	var codes []string

	for _, match := range ref.Associations {
		if link, ok := links[match.CIK]; !ok || match.Status != Confirmed || link.id != match.EntityID {
			continue
		}

		code, ok := byCIK[match.CIK]
		if !ok {
			value, err := queries.GetFilerSICAsOf(ctx, dbgen.GetFilerSICAsOfParams{CIK: match.CIK, AsOf: asOf})
			if err != nil && !errors.Is(err, sql.ErrNoRows) {
				return nil, err
			}

			code = value.String
			byCIK[match.CIK] = code
		}

		if code != "" {
			codes = append(codes, code)
		}
	}

	slices.Sort(codes)

	return slices.Compact(codes), nil
}

func sicRange(input string) (first, last string, err error) {
	input = strings.ToLower(strings.TrimSpace(input))
	if input == "" {
		return "", "", nil
	}

	if code := normalizeSIC(input); code != "" {
		return code, code, nil
	}

	prefix := strings.TrimRight(input, "x")
	if len(input) == 4 && (len(prefix) == 2 || len(prefix) == 3) && strings.Trim(prefix, "0123456789") == "" {
		return prefix + strings.Repeat("0", 4-len(prefix)), prefix + strings.Repeat("9", 4-len(prefix)), nil
	}

	return "", "", fmt.Errorf("%w: enter a SIC code or a group such as 58xx or 581x", ErrInput)
}

func loadFilerDetails(ctx context.Context, queries *dbgen.Queries, asOf string, filer *Filer) error {
	rows, err := queries.ListFormerNamesAsOf(ctx, dbgen.ListFormerNamesAsOfParams{AsOf: asOf, CIK: filer.CIK})
	if err != nil {
		return err
	}

	for _, row := range rows {
		name := FilerName{Name: row.Name, ObservedOn: row.ObservedOn, From: row.ValidFrom, To: row.ValidTo}
		filer.Names = appendFilerName(filer.Names, name)
	}

	industry := &filer.SIC

	industry.Title = industry.FiledTitle
	if industry.Title == "" {
		industry.Title = industry.Code
	}

	if industry.Code == "" {
		return nil
	}

	label, err := queries.GetSICLabel(ctx, industry.Code)
	if errors.Is(err, sql.ErrNoRows) {
		return nil
	}

	if err != nil {
		return err
	}

	industry.Title, industry.DictionarySource = label, sicURL

	return nil
}

func appendFilerName(names []FilerName, name FilerName) []FilerName {
	if slices.ContainsFunc(names, func(existing FilerName) bool {
		return existing.Name == name.Name && existing.From == name.From && existing.To == name.To
	}) {
		return names
	}

	return append(names, name)
}
