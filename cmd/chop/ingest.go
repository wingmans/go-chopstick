package main

import (
	"context"
	"os"
	"time"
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
	manifest, err := c.manifestPath(runtime.DataDir)
	if err != nil {
		return err
	}

	settings, err := runtime.configForSet(c.Set)
	cfg := settings.Ingest()

	if err == nil {
		err = cfg.Validate()
	}

	return operator.IngestStatus(ctx, os.Stdout, cfg, err, manifest, c.MarketDB, time.Now(), runtime.Verbose, c.Filings)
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
