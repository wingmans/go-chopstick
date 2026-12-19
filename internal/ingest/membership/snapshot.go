// Package membership builds source-backed index membership snapshots.
package membership

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"slices"
	"strings"
	"time"
	"wingmans/chopstick/internal/constituents"
	"wingmans/chopstick/internal/edgar/sec"
	"wingmans/chopstick/internal/ingest/membership/internal/wikipedia"
	"wingmans/chopstick/internal/platform/ctxlog"
)

// DefaultWikipediaURL is the current S&P 500 constituent source.
const DefaultWikipediaURL = wikipedia.DefaultURL

// FetchSP500 builds a current S&P 500 snapshot using SEC ticker identities.
func FetchSP500(ctx context.Context, client *http.Client, wikipediaURL, tickerURL, userAgent string,
	previous constituents.Set,
) (constituents.Set, error) {
	companies, err := sec.FetchCompaniesByCIK(
		ctx, client, tickerURL, userAgent,
	)
	if err != nil {
		return constituents.Set{}, err
	}

	members, err := wikipedia.FetchMembership(
		ctx, client, wikipediaURL, userAgent,
	)
	if err != nil {
		return constituents.Set{}, err
	}

	set := constituents.Set{
		Name:    "sp500",
		AsOf:    time.Now().UTC().Format("2006-01-02"),
		Source:  wikipediaURL,
		Members: members,
	}
	if err := resolveSP500(ctx, &set, previous, companies); err != nil {
		return constituents.Set{}, err
	}

	return set, nil
}

func resolveSP500(ctx context.Context, set *constituents.Set, previous constituents.Set, companies map[string][]sec.Company) error {
	if len(companies) == 0 {
		return errors.New("empty SEC ticker directory")
	}

	prior := make(map[string]constituents.Member)

	if previous.Name == "sp500" && previous.AsOf != "" && previous.AsOf <= set.AsOf {
		for _, member := range previous.Members {
			prior[member.Ticker] = member
		}
	}

	var failures []error

	for i, member := range set.Members {
		listings := companies[member.CIK]

		match := slices.IndexFunc(listings, func(company sec.Company) bool {
			return constituents.NormalizeTicker(company.Ticker) == member.Ticker
		})
		if match >= 0 {
			set.Members[i].Name = listings[match].Title

			continue
		}

		if err := checkMissingIdentity(member, companies); err != nil {
			failures = append(failures, err)

			continue
		}

		last, ok := prior[member.Ticker]
		if !ok || last.CIK != member.CIK {
			failures = append(failures, fmt.Errorf("unverified Wikipedia identity %s %s missing from SEC and latest S&P 500 snapshot",
				member.Ticker, member.CIK))

			continue
		}

		set.Members[i].Name = last.Name

		ctxlog.FromContext(ctx).Warn("S&P 500 identity missing from SEC directory, using previous snapshot",
			"ticker", member.Ticker, "cik", member.CIK, "as_of", previous.AsOf)
	}

	return errors.Join(failures...)
}

// An absent pair can be reused only if neither identifier has conflicting SEC evidence.
func checkMissingIdentity(member constituents.Member, companies map[string][]sec.Company) error {
	var conflicts []string

	for cik, list := range companies {
		for _, company := range list {
			ticker := constituents.NormalizeTicker(company.Ticker)
			if cik == member.CIK || ticker == member.Ticker {
				conflicts = append(conflicts, ticker+" "+cik)
			}
		}
	}

	if len(conflicts) == 0 {
		return nil
	}

	slices.Sort(conflicts)

	return fmt.Errorf("reported Wikipedia identity %s %s conflicts with SEC %s",
		member.Ticker, member.CIK, strings.Join(conflicts, ", "))
}
