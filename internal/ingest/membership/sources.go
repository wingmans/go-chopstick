package membership

import (
	"errors"
	"slices"
	"wingmans/chopstick/internal/constituents"
)

type SyncOptions struct {
	Indexes              []string
	Output, WikipediaURL *string
	TickerURL            string
}

func (o SyncOptions) Russell() bool {
	return len(o.Indexes) > 0 && !slices.Contains(o.Indexes, "sp500")
}

// Resolve selects the default index and checks the requested combination.
func (o *SyncOptions) Resolve() error {
	if len(o.Indexes) == 0 {
		o.Indexes = []string{"sp500"}
	}

	if slices.Contains(o.Indexes, "nasdaq100") {
		return errors.New("use chop constituents import <snapshot> for nasdaq100")
	}

	if o.Russell() {
		if o.Output != nil || o.WikipediaURL != nil {
			return errors.New("--output and --wikipedia-url apply only to S&P 500 sync")
		}

		_, err := russellSelection(o.Indexes)

		return err
	}

	if len(o.Indexes) > 1 {
		return errors.New("select sp500 once, separately from Russell indexes")
	}

	return nil
}

type Source struct{ Index, Name, Operations, Destination string }

func Sources() []Source {
	funds := RussellFunds()
	result := make([]Source, 0, 2+len(funds))
	result = append(result,
		Source{"sp500", "Wikipedia + SEC", "sync, import, reprocess", "Register + sets"},
		Source{"nasdaq100", "Reviewed JSON", "import, reprocess", "Register + sets"},
	)

	for _, fund := range funds {
		result = append(result, Source{fund.Index, "iShares " + fund.Symbol + " + SEC", "sync", "raw/constituents/"})
	}

	return result
}

// FillIndexIdentifiers adds missing identifiers only for unambiguous listings.
func FillIndexIdentifiers(set *constituents.Set, confirmed []constituents.Member) {
	type identity struct{ cik, ticker string }

	byIdentity := make(map[identity][]constituents.Member)

	for _, row := range confirmed {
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
}
