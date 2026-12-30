package main

import (
	"context"
	"net/http"
	"os"
	"strings"
	"time"
	"wingmans/chopstick/internal/ingest/prices"
	"wingmans/chopstick/internal/platform/outbound"
	"wingmans/chopstick/internal/platform/xerr"
)

type pricesCLI struct {
	Fetch     pricesFetchCLI     `cmd:"" help:"Fetch a bounded batch of pending prices"`
	Sync      pricesSyncCLI      `cmd:"" help:"Synchronize eligible prices through a date, then exit"`
	Reprocess pricesReprocessCLI `cmd:"" help:"Import retained Yahoo CSV batches offline"`
	Status    pricesStatusCLI    `cmd:"" help:"Show pending Yahoo price work"`
	Repair    pricesRepairCLI    `cmd:"" help:"Queue a price range for repair"`
}

func (pricesCLI) Help() string {
	return "Repeat --set to combine sp500, nasdaq100, russell1000 and russell2500.\n\n" +
		"Example: chop prices sync --set sp500 --set russell1000"
}

type pricesOptions struct {
	priceStorageOptions `embed:""`

	From string `aliases:"from" default:"1900-01-01" help:"Start date for bootstrap or reconciliation" name:"bootstrap-from" placeholder:"YYYY-MM-DD"`

	To string `help:"Last calendar date (YYYY-MM-DD); default is latest complete market date" placeholder:"date"`

	Tickers []string `help:"Limit work to this ticker; repeatable" name:"ticker" placeholder:"symbol" short:"t"`
}

type priceStorageOptions struct {
	Sets     []string `help:"Combine sets by repeating --set (e.g. russell1000)" name:"set"         placeholder:"name" sep:"none" xor:"price-source"`
	Manifest *string  `help:"Use a custom constituent manifest"                  placeholder:"path" xor:"price-source"`

	Database string `default:"${market_db}" help:"Market SQLite database" placeholder:"path"`

	BatchDir string `default:"${market_batch_dir}" help:"Retained Yahoo CSV batch directory" name:"batch-dir" placeholder:"path"`
}

type priceBatchOptions struct {
	Noop       bool `short:"n" help:"Show pending work without fetching or storing prices"`
	MaxSymbols int  `default:"${price_max_symbols}" help:"Maximum symbols per batch (0 for unlimited)" name:"max-symbols" placeholder:"count"`

	MaxDuration time.Duration `help:"Stop starting work after this time per batch (0 for unlimited)" name:"max-duration" placeholder:"duration"`
}

type pricesFetchCLI struct {
	pricesOptions     `embed:""`
	priceBatchOptions `embed:""`
}

type pricesSyncCLI struct {
	pricesOptions     `embed:""`
	priceBatchOptions `embed:""`

	SyncTimeout time.Duration `default:"${price_sync_timeout}" help:"Time limit across all sync batches" name:"sync-timeout" placeholder:"duration"`
}

type pricesStatusCLI struct {
	pricesOptions `embed:""`
}

type pricesReprocessCLI struct {
	Noop                bool `short:"n" help:"Count retained rows without importing them"`
	priceStorageOptions `embed:""`

	From    string   `default:"0001-01-01"                         help:"First retained date to import" placeholder:"YYYY-MM-DD"`
	To      string   `default:"9999-12-31"                         help:"Last retained date to import"  placeholder:"YYYY-MM-DD"`
	Tickers []string `help:"Limit work to this ticker; repeatable" name:"ticker"                        placeholder:"symbol"     short:"t"`
}

type pricesRepairCLI struct {
	Noop                bool `short:"n" help:"Show selected repairs without queuing them"`
	priceStorageOptions `embed:""`

	From string `help:"First calendar date (YYYY-MM-DD)" placeholder:"date" required:""`

	To string `help:"Last calendar date (YYYY-MM-DD)" placeholder:"date" required:""`

	Tickers []string `help:"Repair this ticker; repeatable" name:"ticker" placeholder:"symbol" required:"" short:"t"`
}

func priceConfig(command string, options pricesOptions) (prices.Config, error) {
	var manifest string
	if options.Manifest != nil {
		manifest = *options.Manifest
	} else if len(options.Sets) == 0 {
		manifest = prices.DefaultManifest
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
		Command: command, ManifestPath: manifest, Sets: options.Sets,
		DatabasePath: options.Database, BatchDir: options.BatchDir,
		From: from, Through: through, Tickers: normalizePriceTickers(options.Tickers),
	}, nil
}

func normalizePriceTickers(values []string) []string {
	tickers := make([]string, 0, len(values))
	for _, value := range values {
		tickers = append(tickers, strings.ToUpper(strings.TrimSpace(value)))
	}

	return tickers
}

func runPrices(ctx context.Context, runtime *commandRuntime, cfg prices.Config) error {
	cfg.DataDir = runtime.DataDir

	return prices.Run(ctx, cfg, runtime.yahooClient, os.Stdout, os.Stderr, runtime.Logger, time.Now)
}

// Yahoo sync can finish entirely from retained batches. Resolve the gateway
// only when the runner actually needs a network request.
func (d commandDefaults) yahooClient(ctx context.Context) (*http.Client, error) {
	gateway, err := d.Env.Gateway(d.DataDir)
	if err != nil {
		return nil, err
	}

	if err := outbound.CheckGateway(ctx, gateway); err != nil {
		return nil, gatewayError(gateway.GatewayURL, err)
	}

	return outbound.NewClient(gateway, 30*time.Second), nil
}

func gatewayError(address string, err error) error {
	report := &xerr.PreflightError{
		Title: "Outbound gateway is unavailable", Problems: []string{err.Error()}, Cause: err,
	}

	if address == "" || address == outbound.DefaultGatewayURL {
		report.Hints = []string{"Start the local gateway:", "  make gateway-start"}
	} else {
		report.Hints = []string{"Check " + outbound.GatewayURLEnv + " and its credentials."}
	}

	return report
}

func (c *pricesFetchCLI) Run(ctx context.Context, runtime *commandRuntime) error {
	cfg, err := priceConfig("fetch", c.pricesOptions)
	if err != nil {
		return err
	}

	cfg.Noop = c.Noop
	cfg.MaxSymbols = c.MaxSymbols
	cfg.MaxDuration = c.MaxDuration

	return runPrices(ctx, runtime, cfg)
}

func (c *pricesSyncCLI) Run(ctx context.Context, runtime *commandRuntime) error {
	cfg, err := priceConfig("sync", c.pricesOptions)
	if err != nil {
		return err
	}

	cfg.Noop = c.Noop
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

	cfg.Noop = c.Noop
	cfg.Verbose = runtime.Verbose

	return runPrices(ctx, runtime, cfg)
}

func (c *pricesRepairCLI) Run(ctx context.Context, runtime *commandRuntime) error {
	cfg, err := priceConfig("repair", pricesOptions{
		priceStorageOptions: c.priceStorageOptions, From: c.From, To: c.To, Tickers: c.Tickers,
	})
	if err != nil {
		return err
	}

	cfg.Noop = c.Noop

	return runPrices(ctx, runtime, cfg)
}
