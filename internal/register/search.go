package register

import (
	"context"
	"database/sql"
	"fmt"
	"slices"
	"strings"
	"unicode"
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

// Search matches each term against the loaded securities' identifiers and names.
func (s Securities) Search(query string) []Reference {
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

type SearchFilter struct {
	Query string
	CIK   string
	SIC   string
	AsOf  string
}

type SearchResult struct {
	Filer    *Filer
	Security *Reference
}

type Filer struct {
	ID         string
	CIK        string
	Name       string
	ObservedOn string
	Source     string
	LEI        string
	EntityType FilerValue
	Phone      FilerValue
	Website    FilerValue
	IRWebsite  FilerValue
	SIC        Industry
	Business   FilerAddress
	Mailing    FilerAddress
	Names      []FilerName
	Securities []Reference
}

type FilerValue struct {
	Value      string
	ObservedOn string
}

type Industry struct {
	Code         string
	Title        string
	FiledTitle   string
	ObservedOn   string
	DictionaryOn string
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

// Search visits dated register matches one at a time.
func (r Register) Search(ctx context.Context, filter SearchFilter, visit func(SearchResult) error) error {
	cik, err := normalizeCIK(filter.CIK)
	if err != nil {
		return err
	}

	securities, err := r.LoadSecurities(ctx, filter.AsOf)
	if err != nil {
		return err
	}

	query := strings.TrimSpace(filter.Query)
	filter.SIC = strings.TrimSpace(filter.SIC)
	links := securities.confirmedFilers()

	var matches []Reference
	if cik == "" && query != "" {
		matches = securities.searchIdentifiers(query)
		if len(matches) == 0 {
			cik, _ = normalizeCIK(query)
		}
	}

	if len(matches) > 0 && filter.SIC == "" {
		for _, ref := range matches {
			if err := visit(SearchResult{Security: &ref}); err != nil {
				return err
			}
		}

		return nil
	}

	db, err := sqlite.OpenReadOnly(ctx, r.Database, schemaVersion)
	if err != nil {
		return setupError(err)
	}
	defer func() { _ = db.Close() }()

	queries := dbgen.New(db)

	codes, err := queries.SICAsOf(ctx, securities.AsOf)
	if err != nil {
		return err
	}

	dictionary := make(map[string]dbgen.Code, len(codes))
	for _, code := range codes {
		dictionary[code.Code] = code
	}

	if len(matches) > 0 {
		return searchSecurities(ctx, db, securities.AsOf, filter.SIC, dictionary, matches, links, visit)
	}

	firstCIK, lastCIK := "0000000000", "9999999999"
	if cik != "" {
		firstCIK, lastCIK = cik, cik
	}

	rows, err := queries.FormerNamesAsOf(ctx, dbgen.FormerNamesAsOfParams{
		AsOf: securities.AsOf, FirstCik: firstCIK, LastCik: lastCIK,
	})
	if err != nil {
		return err
	}

	formerNames := make(map[string][]FilerName)

	for _, row := range rows {
		name := FilerName{Name: row.Name, ObservedOn: row.ObservedOn, From: row.ValidFrom, To: row.ValidTo}
		formerNames[row.CIK] = appendFilerName(formerNames[row.CIK], name)
	}

	terms := strings.Fields(normalizeSearchText(query))

	return loadFilers(ctx, db, securities.AsOf, firstCIK, lastCIK, func(filer Filer) error {
		filer.SIC.resolve(dictionary)

		if !filer.SIC.matches(filter.SIC) {
			return nil
		}

		for _, name := range formerNames[filer.CIK] {
			filer.Names = appendFilerName(filer.Names, name)
		}

		if link, ok := links[filer.CIK]; ok {
			filer.ID, filer.LEI, filer.Securities = link.id, link.lei, link.securities
		}

		if cik != "" || filer.matches(terms) {
			return visit(SearchResult{Filer: &filer})
		}

		return nil
	})
}

func searchSecurities(ctx context.Context, db *sql.DB, asOf, sic string, dictionary map[string]dbgen.Code,
	securities []Reference, links map[string]filerLink, visit func(SearchResult) error,
) error {
	for _, ref := range securities {
		var match *Filer

		for _, association := range ref.Associations {
			link, ok := links[association.CIK]
			if !ok || association.Status != Confirmed || link.id != association.EntityID {
				continue
			}

			if err := loadFilers(ctx, db, asOf, association.CIK, association.CIK, func(filer Filer) error {
				filer.SIC.resolve(dictionary)

				if filer.SIC.matches(sic) {
					filer.ID, filer.LEI = link.id, link.lei
					match = &filer
				}

				return nil
			}); err != nil {
				return err
			}

			if match != nil {
				if err := visit(SearchResult{Filer: match, Security: &ref}); err != nil {
					return err
				}

				break
			}
		}
	}

	return nil
}

func (f Filer) matches(terms []string) bool {
	if len(terms) == 0 {
		return true
	}

	fields := []string{f.Name, f.CIK, f.LEI}
	for _, name := range f.Names {
		fields = append(fields, name.Name)
	}

	text := normalizeSearchText(strings.Join(fields, " "))

	return !slices.ContainsFunc(terms, func(term string) bool { return !strings.Contains(text, term) })
}

func (industry *Industry) resolve(dictionary map[string]dbgen.Code) {
	industry.Title = industry.FiledTitle
	if code, ok := dictionary[industry.Code]; ok {
		industry.Title, industry.DictionaryOn = code.Label, code.SchemeVersion
	}

	if industry.Title == "" {
		industry.Title = industry.Code
	}
}

func (industry Industry) matches(filter string) bool {
	if filter == "" {
		return true
	}

	if code := normalizeSIC(filter); code != "" {
		return code == industry.Code
	}

	term := normalizeSearchText(filter)

	return strings.Contains(normalizeSearchText(industry.Title), term) ||
		strings.Contains(normalizeSearchText(industry.FiledTitle), term)
}

func appendFilerName(names []FilerName, name FilerName) []FilerName {
	if slices.ContainsFunc(names, func(existing FilerName) bool {
		return existing.Name == name.Name && existing.From == name.From && existing.To == name.To
	}) {
		return names
	}

	return append(names, name)
}
