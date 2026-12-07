// Package membership builds source-backed index membership snapshots.
package membership

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"time"

	"wingman.com/chopstick/internal/constituents"
	"wingman.com/chopstick/internal/edgar/sec"
	"wingman.com/chopstick/internal/ingest/membership/internal/wikipedia"
	"wingman.com/chopstick/internal/platform/outbound"
)

// DefaultWikipediaURL is the current S&P 500 constituent source.
const DefaultWikipediaURL = wikipedia.DefaultURL

// WriteSP500 writes a validated current S&P 500 snapshot and returns its size.
func WriteSP500(ctx context.Context, output, wikipediaURL, tickerURL, userAgent string) (int, error) {
	client := outbound.NewClient(30 * time.Second)

	companies, err := sec.FetchCompaniesByCIK(
		ctx, client, tickerURL, userAgent,
	)
	if err != nil {
		return 0, err
	}

	members, err := wikipedia.FetchMembership(
		ctx, client, wikipediaURL, userAgent,
	)
	if err != nil {
		return 0, err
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
			return 0, fmt.Errorf(
				"wikipedia identity %s %s was not found in SEC company data",
				member.Ticker, member.CIK,
			)
		}

		set.Members = append(set.Members, constituents.Member{
			CIK: member.CIK, Ticker: member.Ticker,
			Name: company.Title,
		})
	}

	if err := os.MkdirAll(filepath.Dir(output), 0o750); err != nil {
		return 0, fmt.Errorf("create output directory: %w", err)
	}

	file, err := os.Create(output)
	if err != nil {
		return 0, fmt.Errorf("create output: %w", err)
	}

	defer func() { _ = file.Close() }()

	if err := set.WriteJSON(file); err != nil {
		return 0, err
	}

	return len(set.Members), nil
}
