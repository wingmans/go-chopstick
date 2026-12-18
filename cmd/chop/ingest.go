package main

import (
	"cmp"
	"context"
	"fmt"
	"io"
	"os"
	"time"
	"wingmans/chopstick/internal/ingest"
	"wingmans/chopstick/internal/ingest/prices"
	"wingmans/chopstick/internal/platform/appdata"
)

type ingestCLI struct {
	Run    ingestRunCLI    `cmd:"" help:"Run EDGAR acquisition and the local command server."`
	Status ingestStatusCLI `cmd:"" help:"Show Yahoo price freshness and local EDGAR filing coverage."`
}

type ingestStatusCLI struct {
	Set      *string `help:"Use one set for prices and EDGAR." placeholder:"name" xor:"price-source"`
	Manifest *string `help:"Yahoo constituent manifest path."  placeholder:"path" xor:"price-source"`

	MarketDB string `default:"${market_db}" help:"Market SQLite database." placeholder:"path"`

	Filings *string `enum:"missing,downloaded,all" help:"Choose filings to list with --verbose." placeholder:"missing|downloaded|all"`
}

func (c *ingestStatusCLI) Run(ctx context.Context, runtime *commandRuntime) error {
	return c.printStatus(ctx, runtime.commandDefaults, os.Stdout, time.Now(), runtime.Verbose)
}

func (c *ingestStatusCLI) manifestPath(dir appdata.Dir) (string, error) {
	if c.Manifest != nil {
		return *c.Manifest, nil
	}

	if c.Set == nil {
		return prices.DefaultManifest, nil
	}

	return prices.SetManifestPath(dir, *c.Set)
}

func (c *ingestStatusCLI) printStatus(ctx context.Context, defaults commandDefaults, out io.Writer, now time.Time, verbose bool) error {
	manifest, err := c.manifestPath(defaults.DataDir)
	if err != nil {
		return err
	}

	freshness, err := prices.InspectFreshness(ctx, defaults.DataDir, manifest, c.MarketDB, now)
	if err != nil {
		return err
	}

	fmt.Fprintf(out, "Ingest status as of %s\n", now.Format(time.DateOnly))

	if verbose {
		fmt.Fprintln(out)
	}

	if verbose {
		fmt.Fprintf(out, "Yahoo prices (%s)\n", freshness.Manifest)
		fmt.Fprintf(out, "  Target %s, latest stored %s\n", freshness.Target, cmp.Or(freshness.Latest, "none"))
		fmt.Fprintf(out, "  Symbols: %d current, %d behind, %d without observations\n",
			freshness.Current, freshness.Behind, freshness.NoObservations)
		fmt.Fprintf(out, "  Possible gaps: %d symbol-days (%s through %s, weekday estimate)\n",
			freshness.PossibleGaps, freshness.GapStart, freshness.Target)
	} else {
		fmt.Fprintf(out, "Yahoo prices (%s):\n  Latest %s\n  Weekday target %s\n"+
			"  Current %d\n  Behind %d\n  Without observations %d\n",
			freshness.Manifest, cmp.Or(freshness.Latest, "none"), freshness.Target, freshness.Current, freshness.Behind, freshness.NoObservations)
	}

	fmt.Fprintln(out)

	edgarErr := c.printEDGARCoverage(ctx, defaults, out, now, verbose)
	if edgarErr != nil {
		fmt.Fprintf(out, "EDGAR local index coverage unavailable: %v\n", edgarErr)
	}

	return edgarErr
}

func (c *ingestStatusCLI) printEDGARCoverage(ctx context.Context, defaults commandDefaults, out io.Writer, now time.Time, verbose bool) error {
	settings, err := defaults.configForSet(c.Set)
	if err != nil {
		return err
	}

	config := settings.Ingest()
	if err := config.Validate(); err != nil {
		return err
	}

	coverage, err := ingest.InspectIndexCoverage(ctx, config, now, verbose && c.Filings != nil)
	if err != nil {
		return err
	}

	latest := "none"
	if !coverage.LatestFiling.IsZero() {
		latest = coverage.LatestFiling.Format(time.DateOnly)
	}

	missing := coverage.Indexed - coverage.Downloaded
	if !verbose {
		fmt.Fprintf(out, "EDGAR (%s, %s):\n  Missing locally %d\n  Downloaded %d of %d\n  Latest indexed %s\n",
			config.SetName, coverage.Quarter, missing, coverage.Downloaded, coverage.Indexed, latest)

		if coverage.MasterState != "current" {
			fmt.Fprintf(out, "  Master index %s\n", coverage.MasterState)
		}

		if !coverage.QuarterCached {
			fmt.Fprintln(out, "  Quarter file missing")
		}

		return nil
	}

	quarterCache := "missing"
	if coverage.QuarterCached {
		quarterCache = "present"
	}

	fmt.Fprintf(out, "EDGAR local index coverage (%s, %s, automatic forms)\n", config.SetName, coverage.Quarter)
	fmt.Fprintf(out, "  Master index %s relative to local cache, quarter file %s, latest filing %s\n",
		coverage.MasterState, quarterCache, latest)
	fmt.Fprintf(out, "  Filings: %d indexed, %d downloaded, %d missing locally\n",
		coverage.Indexed, coverage.Downloaded, missing)

	if c.Filings != nil {
		printIndexFilings(out, coverage.Filings, *c.Filings)
	}

	return nil
}

func printIndexFilings(out io.Writer, filings []ingest.IndexedFiling, selection string) {
	fmt.Fprintf(out, "\n  Filing list (%s)\n", selection)

	shown := 0

	for _, filing := range filings {
		status := "missing"
		if filing.Downloaded {
			status = "downloaded"
		}

		if selection != "all" && selection != status {
			continue
		}

		fmt.Fprintf(out, "  %-10s %s  %-15s %s  %s\n", status, filing.DateFiled.Format(time.DateOnly),
			filing.FormType, filing.CompanyName, filing.FilingPath)

		shown++
	}

	if shown == 0 {
		fmt.Fprintln(out, "  No matching filings.")
	}
}
