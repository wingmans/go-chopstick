package main

import (
	"context"
	"fmt"
	"io"
	"os"
	"time"
	"wingmans/chopstick/internal/ingest"
	"wingmans/chopstick/internal/ingest/prices"
	"wingmans/chopstick/internal/operator"
	"wingmans/chopstick/internal/platform/appdata"
)

type ingestCLI struct {
	Run    ingestRunCLI    `cmd:"" help:"Run EDGAR acquisition and the local command server"`
	Status ingestStatusCLI `cmd:"" help:"Show Yahoo price freshness and local EDGAR filing coverage"`
}

type ingestStatusCLI struct {
	Set      *string `help:"Use one set for prices and EDGAR" placeholder:"name" xor:"price-source"`
	Manifest *string `help:"Yahoo constituent manifest path"  placeholder:"path" xor:"price-source"`

	MarketDB string `default:"${market_db}" help:"Market SQLite database" placeholder:"path"`

	Filings *string `enum:"missing,downloaded,all" help:"Choose filings to list with --verbose" placeholder:"missing|downloaded|all"`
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

	if err := operator.PriceFreshness(out, freshness, now, verbose); err != nil {
		return err
	}

	if err := c.printEDGARCoverage(ctx, defaults, out, now, verbose); err != nil {
		return fmt.Errorf("EDGAR local index coverage unavailable: %w", err)
	}

	return nil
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

	return operator.IndexCoverage(out, config.SetName, coverage, verbose, c.Filings)
}
