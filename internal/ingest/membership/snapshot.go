// Package membership builds source-backed index membership snapshots.
package membership

import (
	"context"
	"fmt"
	"time"
	"wingmans/chopstick/internal/constituents"
	"wingmans/chopstick/internal/edgar/sec"
	"wingmans/chopstick/internal/ingest/membership/internal/wikipedia"
	"wingmans/chopstick/internal/platform/outbound"
)

// DefaultWikipediaURL is the current S&P 500 constituent source.
const DefaultWikipediaURL = wikipedia.DefaultURL

// FetchSP500 builds a current S&P 500 snapshot using SEC ticker identities.
func FetchSP500(ctx context.Context, wikipediaURL, tickerURL, userAgent string) (constituents.Set, error) {
	client := outbound.NewClient(30 * time.Second)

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
		Members: make([]constituents.Member, 0, len(members)),
	}
	for _, member := range members {
		var company sec.Company

		for _, candidate := range companies[member.CIK] {
			if constituents.NormalizeTicker(candidate.Ticker) == member.Ticker {
				company = candidate

				break
			}
		}

		if company.CIK == "" {
			return constituents.Set{}, fmt.Errorf(
				"wikipedia identity %s %s was not found in SEC company data",
				member.Ticker, member.CIK,
			)
		}

		set.Members = append(set.Members, constituents.Member{
			CIK: member.CIK, Ticker: member.Ticker,
			Name: company.Title,
		})
	}

	return set, nil
}
