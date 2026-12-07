package cli

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"time"

	"wingman.com/chopstick/internal/ingest/prices"
	"wingman.com/chopstick/internal/platform/appdata"
	"wingman.com/chopstick/internal/platform/xerr"
)

type pricesCLI struct {
	Fetch     pricesFetchCLI     `cmd:"" help:"Fetch a bounded batch of pending prices."`
	Sync      pricesSyncCLI      `cmd:"" help:"Synchronize eligible prices through a date, then exit."`
	Reprocess pricesReprocessCLI `cmd:"" help:"Import retained Yahoo CSV batches offline."`
	Status    pricesStatusCLI    `cmd:"" help:"Show pending Yahoo price work."`
	Repair    pricesRepairCLI    `cmd:"" help:"Queue a price range for repair."`
}

type pricesOptions struct {
	priceStorageOptions `embed:""`

	From string `aliases:"from" default:"1900-01-01" help:"Start date for bootstrap or reconciliation." name:"bootstrap-from" placeholder:"YYYY-MM-DD"`

	To string `help:"Last calendar date (YYYY-MM-DD); default is latest complete market date." placeholder:"date"`

	Tickers []string `help:"Limit work to this ticker; repeatable." name:"ticker" placeholder:"symbol" short:"t"`
}

type priceStorageOptions struct {
	Set      *string `help:"Use a named constituent set."       placeholder:"name" xor:"price-source"`
	Manifest *string `help:"Use a custom constituent manifest." placeholder:"path" xor:"price-source"`

	Database string `default:"${market_db}" help:"Market SQLite database." placeholder:"path"`

	BatchDir string `default:"${market_batch_dir}" help:"Retained Yahoo CSV batch directory." name:"batch-dir" placeholder:"path"`
}

type priceBatchOptions struct {
	MaxSymbols int `default:"25" help:"Maximum symbols to attempt; zero disables the limit." name:"max-symbols" placeholder:"count"`

	MaxDuration time.Duration `help:"Stop starting work after this duration; zero disables the limit." name:"max-duration" placeholder:"duration"`
}

type pricesFetchCLI struct {
	pricesOptions     `embed:""`
	priceBatchOptions `embed:""`
}

type pricesSyncCLI struct {
	pricesOptions     `embed:""`
	priceBatchOptions `embed:""`

	SyncTimeout time.Duration `default:"2h" help:"Maximum duration of the synchronization." name:"sync-timeout" placeholder:"duration"`
}

type pricesStatusCLI struct {
	pricesOptions `embed:""`
}

type pricesReprocessCLI struct {
	priceStorageOptions `embed:""`

	From    string   `default:"0001-01-01"                          help:"First retained date to import." placeholder:"YYYY-MM-DD"`
	To      string   `default:"9999-12-31"                          help:"Last retained date to import."  placeholder:"YYYY-MM-DD"`
	Tickers []string `help:"Limit work to this ticker; repeatable." name:"ticker"                         placeholder:"symbol"     short:"t"`
}

type pricesRepairCLI struct {
	priceStorageOptions `embed:""`

	From string `help:"First calendar date (YYYY-MM-DD)." placeholder:"date" required:""`

	To string `help:"Last calendar date (YYYY-MM-DD)." placeholder:"date" required:""`

	Tickers []string `help:"Repair this ticker; repeatable." name:"ticker" placeholder:"symbol" required:"" short:"t"`
}

func priceConfig(command string, options pricesOptions) (prices.Config, error) {
	manifest, err := options.manifestPath()
	if err != nil {
		return prices.Config{}, err
	}

	from, err := parseCalendarDate("from", options.From)
	if err != nil {
		return prices.Config{}, err
	}

	through := prices.DefaultTargetDate(time.Now())
	if strings.TrimSpace(options.To) != "" {
		through, err = parseCalendarDate("to", options.To)
		if err != nil {
			return prices.Config{}, err
		}
	}

	return prices.Config{
		Command: command, ManifestPath: manifest,
		DatabasePath: options.Database, BatchDir: options.BatchDir,
		From: from, Through: through, Tickers: normalizePriceTickers(options.Tickers),
	}, nil
}

func (options priceStorageOptions) manifestPath() (string, error) {
	if options.Manifest != nil {
		return *options.Manifest, nil
	}

	if options.Set == nil {
		return prices.DefaultManifest, nil
	}

	name := strings.TrimSpace(*options.Set)
	if !filepath.IsLocal(name) || filepath.Base(name) != name || filepath.Ext(name) != "" {
		return "", xerr.New(xerr.InvalidInput, "INVALID_PRICE_SET", "--set requires a constituent set name such as sp500")
	}

	path := appdata.Path("sets", name+".json")
	if _, err := os.Stat(path); err != nil {
		return "", &xerr.PreflightError{Title: "Price set is unavailable", Problems: []string{err.Error()}}
	}

	return path, nil
}

func normalizePriceTickers(values []string) []string {
	tickers := make([]string, 0, len(values))
	for _, value := range values {
		tickers = append(tickers, strings.ToUpper(strings.TrimSpace(value)))
	}

	return tickers
}

func runPrices(ctx context.Context, runtime *commandRuntime, cfg prices.Config) error {
	return prices.Run(ctx, cfg, os.Stdout, runtime.Logger, time.Now)
}

func (c *pricesFetchCLI) Run(ctx context.Context, runtime *commandRuntime) error {
	cfg, err := priceConfig("fetch", c.pricesOptions)
	if err != nil {
		return err
	}

	cfg.MaxSymbols = c.MaxSymbols
	cfg.MaxDuration = c.MaxDuration

	return runPrices(ctx, runtime, cfg)
}

func (c *pricesSyncCLI) Run(ctx context.Context, runtime *commandRuntime) error {
	cfg, err := priceConfig("sync", c.pricesOptions)
	if err != nil {
		return err
	}

	cfg.MaxSymbols = c.MaxSymbols
	cfg.MaxDuration = c.MaxDuration
	cfg.SyncTimeout = c.SyncTimeout

	return runPrices(ctx, runtime, cfg)
}

func (c *pricesStatusCLI) Run(ctx context.Context, runtime *commandRuntime) error {
	cfg, err := priceConfig("status", c.pricesOptions)
	if err != nil {
		return err
	}

	return runPrices(ctx, runtime, cfg)
}

func (c *pricesReprocessCLI) Run(ctx context.Context, runtime *commandRuntime) error {
	cfg, err := priceConfig("reprocess", pricesOptions{
		priceStorageOptions: c.priceStorageOptions, From: c.From, To: c.To, Tickers: c.Tickers,
	})
	if err != nil {
		return err
	}

	cfg.Verbose = runtime.Verbose

	return runPrices(ctx, runtime, cfg)
}

func (c *pricesRepairCLI) Run(ctx context.Context, runtime *commandRuntime) error {
	manifest, err := c.manifestPath()
	if err != nil {
		return err
	}

	from, err := parseCalendarDate("from", c.From)
	if err != nil {
		return err
	}

	through, err := parseCalendarDate("to", c.To)
	if err != nil {
		return err
	}

	return runPrices(ctx, runtime, prices.Config{
		Command: "repair", ManifestPath: manifest,
		DatabasePath: c.Database, BatchDir: c.BatchDir,
		From: from, Through: through, Tickers: normalizePriceTickers(c.Tickers),
	})
}
