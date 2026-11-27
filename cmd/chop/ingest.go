package main

import (
	"cmp"
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"time"

	"wingman.com/chopstick/internal/chopstick"
	"wingman.com/chopstick/internal/market"
)

type ingestCLI struct {
	Status ingestStatusCLI `cmd:"" help:"Show Yahoo price freshness and local EDGAR filing coverage."`
}

type ingestStatusCLI struct {
	Manifest string `default:"${market_manifest}" help:"Yahoo constituent manifest path." placeholder:"path"`
	MarketDB string `default:"${market_db}"       help:"Market SQLite database."          placeholder:"path"`
}

func (c *ingestStatusCLI) Run(ctx context.Context) error {
	return c.printStatus(ctx, os.Stdout, time.Now())
}

func (c *ingestStatusCLI) printStatus(ctx context.Context, out io.Writer, now time.Time) error {
	fmt.Fprintf(out, "Ingest status as of %s\n\n", now.Format(time.DateOnly))

	prices, priceErr := market.InspectFreshness(ctx, c.Manifest, c.MarketDB, now)
	if priceErr != nil {
		fmt.Fprintf(out, "Yahoo prices unavailable: %v\n", priceErr)
	} else {
		fmt.Fprintf(out, "Yahoo prices (%s)\n", prices.Manifest)
		fmt.Fprintf(out, "  Target %s, latest stored %s\n", prices.Target, cmp.Or(prices.Latest, "none"))
		fmt.Fprintf(out, "  Symbols: %d current, %d behind, %d without observations\n",
			prices.Current, prices.Behind, prices.NoObservations)
		fmt.Fprintf(out, "  Possible gaps: %d symbol-days (%s through %s, weekday estimate)\n",
			prices.PossibleGaps, prices.GapStart, prices.Target)
	}

	fmt.Fprintln(out)

	edgarErr := printEDGARCoverage(ctx, out, now)
	if edgarErr != nil {
		fmt.Fprintf(out, "EDGAR local index coverage unavailable: %v\n", edgarErr)
	}

	return errors.Join(priceErr, edgarErr)
}

func printEDGARCoverage(ctx context.Context, out io.Writer, now time.Time) error {
	config, err := chopstick.ConfigFromEnvironment()
	if err != nil {
		return err
	}

	coverage, err := chopstick.InspectIndexCoverage(ctx, config, now)
	if err != nil {
		return err
	}

	latest := "none"
	if !coverage.LatestFiling.IsZero() {
		latest = coverage.LatestFiling.Format(time.DateOnly)
	}

	quarterCache := "missing"
	if coverage.QuarterCached {
		quarterCache = "present"
	}

	fmt.Fprintf(out, "EDGAR local index coverage (%s, %s, automatic forms)\n", config.SetName, coverage.Quarter)
	fmt.Fprintf(out, "  Master index %s relative to local cache, quarter file %s, latest filing %s\n",
		coverage.MasterState, quarterCache, latest)
	fmt.Fprintf(out, "  Filings: %d indexed, %d downloaded, %d missing locally\n",
		coverage.Indexed, coverage.Downloaded, coverage.Indexed-coverage.Downloaded)

	return nil
}
