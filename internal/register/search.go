package register

import (
	"context"
	"database/sql"
	"errors"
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
	Query string
	CIK   string
	SIC   string
	AsOf  string
}

type SearchResult struct {
	Filer    *Filer
	Security *Reference
	SICCodes []string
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
	db, err := sqlite.OpenReadOnly(ctx, r.Database, schemaVersion)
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
	links := securities.confirmedFilers()
	if cik == "" && query != "" {
		if matches := securities.searchTicker(query); len(matches) != 0 {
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

			return tx.Commit()
		}
	}

	var sicCIKs []string
	if firstCode != "" {
		sicCIKs, err = queries.ListFilerCIKsBySIC(ctx, dbgen.ListFilerCIKsBySICParams{
			FirstCode: sql.NullString{String: firstCode, Valid: true},
			LastCode:  sql.NullString{String: lastCode, Valid: true},
			AsOf:      securities.AsOf,
		})
		if err != nil {
			return err
		}
	}
	candidates := sicCIKs
	switch {
	case cik != "":
		candidates = []string{cik}
	case query != "":
		name := normalizeSearchName(query)
		if name == "" {
			return nil
		}
		prefix := strings.NewReplacer("[", "[[]", "*", "[*]", "?", "[?]").Replace(name) + "*"

		candidates, err = queries.ListFilerCIKsByName(ctx, dbgen.ListFilerCIKsByNameParams{Prefix: prefix, AsOf: securities.AsOf})
		if err != nil {
			return err
		}
	}

	for _, candidate := range candidates {
		if firstCode != "" {
			if _, ok := slices.BinarySearch(sicCIKs, candidate); !ok {
				continue
			}
		}
		filer, err := loadFiler(ctx, queries, securities.AsOf, candidate)
		if err != nil {
			return err
		}
		if filer.CIK == "" {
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
