package register

import (
	"fmt"
	"slices"
	"strings"
	"unicode"

	"golang.org/x/text/unicode/norm"
)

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
