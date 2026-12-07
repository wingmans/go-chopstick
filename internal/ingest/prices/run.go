// Package prices downloads Yahoo Finance prices and corporate actions into the
// local market-data store.
package prices

import (
	"context"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"os"
	"strings"
	"time"

	pricestore "wingman.com/chopstick/internal/ingest/prices/internal/store"
	sourceyahoo "wingman.com/chopstick/internal/ingest/prices/internal/yahoo"
	"wingman.com/chopstick/internal/platform/ctxlog"
	"wingman.com/chopstick/internal/platform/outbound"
	"wingman.com/chopstick/internal/platform/sqlite"
)

const (
	DefaultManifest    = "golden/us-gaap.json"
	DateLayout         = "2006-01-02"
	Provider           = "yahoo"
	DefaultMaxSymbols  = 25
	DefaultSyncTimeout = 2 * time.Hour

	dateLayout       = DateLayout
	marketTimezone   = "America/New_York"
	marketCutoffHour = 21
	providerYahoo    = Provider
)

// ErrSyncIncomplete indicates that a bounded synchronization left work pending.
var ErrSyncIncomplete = errors.New("yahoo synchronization is incomplete")

// Config describes one finite Yahoo market-data operation.
type Config struct {
	Command      string
	ManifestPath string
	DatabasePath string
	BatchDir     string
	From         time.Time
	Through      time.Time
	Tickers      []string
	MaxSymbols   int
	MaxDuration  time.Duration
	SyncTimeout  time.Duration
	Verbose      bool
}

type config struct {
	command      string
	manifestPath string
	databasePath string
	batchDir     string
	from         time.Time
	to           time.Time
	tickers      []string
	maxSymbols   int
	maxDuration  time.Duration
	syncTimeout  time.Duration
	verbose      bool
	checkGateway func(context.Context) error
}

// Run executes one Yahoo market-data operation.
func Run(ctx context.Context, cfg Config, output io.Writer, logger *slog.Logger, now func() time.Time) error {
	if err := validateConfig(cfg); err != nil {
		return err
	}

	internal := config{
		command: cfg.Command, manifestPath: cfg.ManifestPath,
		databasePath: cfg.DatabasePath, batchDir: cfg.BatchDir,
		from: cfg.From, to: cfg.Through,
		tickers:    append([]string(nil), cfg.Tickers...),
		maxSymbols: cfg.MaxSymbols, maxDuration: cfg.MaxDuration,
		syncTimeout: cfg.SyncTimeout, verbose: cfg.Verbose,
	}

	open := pricestore.OpenExisting
	if internal.command == "status" {
		open = pricestore.OpenReadOnly
	}

	store, err := open(ctx, internal.databasePath)
	if err != nil {
		return sqlite.SetupError(err, "Market", internal.databasePath, setupCommand(internal.databasePath, internal.batchDir))
	}
	defer func() { _ = store.Close() }()

	batches, err := newCSVBatchStore(internal.batchDir)
	if err != nil {
		return err
	}

	if internal.command == "fetch" || internal.command == "sync" || internal.command == "reprocess" {
		info, err := os.Stat(batches.root)
		if err != nil {
			return storageError(internal, fmt.Sprintf("batch directory %s: %v", batches.root, err))
		}

		if !info.IsDir() {
			return storageError(internal, batches.root+" is not a directory")
		}
	}

	securities, err := loadSecurities(internal)
	if err != nil {
		return err
	}

	fmt.Fprintf(output, "Yahoo prices %s selected %d symbols from %s\n",
		internal.command, len(securities), internal.manifestPath)

	currentTime := now().UTC()
	if internal.command == "status" {
		return reportStatus(ctx, output, store, securities, internal, currentTime)
	}

	if err := store.RegisterSecurities(
		ctx, providerYahoo, securities, currentTime,
	); err != nil {
		return err
	}

	if internal.command == "reprocess" {
		return reprocessPrices(ctx, output, store, batches, securities, internal, now)
	}

	client := sourceyahoo.NewClient(
		outbound.NewClient(30*time.Second), sourceyahoo.DefaultChartURL, logger,
	)

	gatewayChecked := false
	internal.checkGateway = func(ctx context.Context) error {
		if gatewayChecked {
			return nil
		}

		if err := outbound.CheckGateway(ctx); err != nil {
			return gatewayError(err)
		}

		gatewayChecked = true

		return nil
	}

	switch internal.command {
	case "repair":
		return queueRepairs(ctx, output, store, securities, internal, currentTime)
	case "fetch":
		return executeFetch(
			ctx, output, logger, store, batches, client, securities, internal,
		)
	case "sync":
		return executeSync(
			ctx, output, logger, store, batches, client, securities, internal,
		)
	default:
		return fmt.Errorf("unsupported Yahoo command %q", internal.command)
	}
}

func executeFetch(
	ctx context.Context,
	output io.Writer,
	logger *slog.Logger,
	store *pricestore.Store,
	batches batchStore,
	client *sourceyahoo.Client,
	securities []pricestore.Security,
	cfg config,
) error {
	ctx = ctxlog.WithLogger(ctx, logger)
	runner := syncRunner{
		Store:       store,
		Fetcher:     yahooFetcher{client: client},
		Batches:     batches,
		Now:         time.Now,
		BeforeFetch: cfg.checkGateway,
	}

	summary, err := runner.RunBatch(ctx, syncConfigFor(cfg, securities))
	if err != nil {
		return err
	}

	fmt.Fprintf(
		output,
		"attempted %d Yahoo requests: completed %d, recovered %d, failed %d, awaiting close %d, "+
			"stored %d prices and %d corporate actions in %s; CSV batches in %s\n",
		summary.Attempted,
		summary.Completed,
		summary.Recovered,
		summary.Failed,
		summary.AwaitingClose,
		summary.Prices,
		summary.Actions,
		cfg.databasePath,
		cfg.batchDir,
	)

	if summary.Failed > 0 {
		return fmt.Errorf(
			"%d Yahoo work items failed and remain pending", summary.Failed,
		)
	}

	return nil
}

func executeSync(
	ctx context.Context,
	output io.Writer,
	logger *slog.Logger,
	store *pricestore.Store,
	batches batchStore,
	client *sourceyahoo.Client,
	securities []pricestore.Security,
	cfg config,
) error {
	ctx = ctxlog.WithLogger(ctx, logger)

	if cfg.syncTimeout > 0 {
		var cancel context.CancelFunc

		ctx, cancel = context.WithTimeout(ctx, cfg.syncTimeout)
		defer cancel()
	}

	runner := syncRunner{
		Store:       store,
		Fetcher:     yahooFetcher{client: client},
		Batches:     batches,
		Now:         time.Now,
		BeforeFetch: cfg.checkGateway,
	}

	summary, err := runner.Sync(ctx, syncConfigFor(cfg, securities))
	writeSyncSummary(output, summary, cfg)

	if errors.Is(err, context.DeadlineExceeded) {
		return fmt.Errorf(
			"%w: %d symbols still require work",
			ErrSyncIncomplete,
			summary.Pending,
		)
	}

	if err == nil && summary.Failed > 0 {
		return fmt.Errorf("%w: %d Yahoo work items failed and remain pending", ErrSyncIncomplete, summary.Failed)
	}

	return err
}

func reportStatus(
	ctx context.Context,
	output io.Writer,
	store *pricestore.Store,
	securities []pricestore.Security,
	cfg config,
	now time.Time,
) error {
	items, err := pendingWork(
		ctx, store, providerYahoo, securities, cfg.from, cfg.to,
	)
	if err != nil {
		return err
	}

	for _, item := range items {
		state := "ready"

		switch {
		case item.LeaseUntil.After(now):
			state = "leased until " + item.LeaseUntil.Format(time.RFC3339)
		case item.EligibleAt.After(now):
			state = "retry after " + item.EligibleAt.Format(time.RFC3339)
		}

		fmt.Fprintf(
			output, "%s %s %s through %s: %s",
			item.Security.Symbol, item.Kind, item.From.Format(dateLayout),
			item.Through.Format(dateLayout), state,
		)

		if item.LastError != "" {
			fmt.Fprintf(output, " (%s)", item.LastError)
		}

		fmt.Fprintln(output)
	}

	fmt.Fprintf(
		output, "%d of %d selected symbols require work\n",
		len(items), len(securities),
	)

	return nil
}

func queueRepairs(
	ctx context.Context,
	output io.Writer,
	store *pricestore.Store,
	securities []pricestore.Security,
	cfg config,
	now time.Time,
) error {
	for _, security := range securities {
		if err := store.QueueRepair(
			ctx, providerYahoo, security, cfg.from, cfg.to, now,
		); err != nil {
			return err
		}

		fmt.Fprintf(
			output, "queued %s repair from %s through %s\n",
			security.Symbol, cfg.from.Format(dateLayout), cfg.to.Format(dateLayout),
		)
	}

	return nil
}

func syncConfigFor(
	cfg config,
	securities []pricestore.Security,
) syncConfig {
	return syncConfig{
		Provider:      providerYahoo,
		Securities:    securities,
		BootstrapFrom: cfg.from,
		Through:       cfg.to,
		MaxItems:      cfg.maxSymbols,
		MaxDuration:   cfg.maxDuration,
	}
}

func loadSecurities(cfg config) ([]pricestore.Security, error) {
	manifest, err := readManifest(cfg.manifestPath)
	if err != nil {
		return nil, err
	}

	members, err := selectMembers(manifest.Members, cfg.tickers)
	if err != nil {
		return nil, err
	}

	return marketSecurities(members), nil
}

func writeSyncSummary(
	output io.Writer,
	summary syncSummary,
	cfg config,
) {
	fmt.Fprintf(
		output,
		"synchronization attempted %d Yahoo requests: completed %d, "+
			"recovered %d, failed %d, awaiting close %d, stored %d prices and %d corporate "+
			"actions; %d symbols remain through %s\n",
		summary.Attempted,
		summary.Completed,
		summary.Recovered,
		summary.Failed,
		summary.AwaitingClose,
		summary.Prices,
		summary.Actions,
		summary.Pending,
		cfg.to.Format(dateLayout),
	)
}

// DefaultTargetDate returns the latest complete market date for the default
// New York cutoff.
func DefaultTargetDate(now time.Time) time.Time {
	location, err := time.LoadLocation(marketTimezone)
	if err != nil {
		return now.UTC().AddDate(0, 0, -1)
	}

	localNow := now.In(location)
	if localNow.Hour() < marketCutoffHour {
		localNow = localNow.AddDate(0, 0, -1)
	}

	return time.Date(
		localNow.Year(), localNow.Month(), localNow.Day(), 0, 0, 0, 0,
		time.UTC,
	)
}

func validateConfig(cfg Config) error {
	switch cfg.Command {
	case "fetch", "sync", "status", "repair", "reprocess":
	default:
		return fmt.Errorf("unsupported Yahoo command %q", cfg.Command)
	}

	if strings.TrimSpace(cfg.ManifestPath) == "" {
		return errors.New("yahoo constituent manifest path is required")
	}

	if strings.TrimSpace(cfg.DatabasePath) == "" {
		return errors.New("market database path is required")
	}

	if strings.TrimSpace(cfg.BatchDir) == "" {
		return errors.New("yahoo CSV batch directory is required")
	}

	if (cfg.Command != "reprocess" && cfg.From.IsZero()) || cfg.Through.IsZero() {
		return errors.New("yahoo date range is required")
	}

	if cfg.Through.Before(cfg.From) {
		return errors.New("to date must not be before from date")
	}

	if cfg.MaxSymbols < 0 {
		return errors.New("max-symbols must not be negative")
	}

	if cfg.MaxDuration < 0 {
		return errors.New("max-duration must not be negative")
	}

	if cfg.SyncTimeout < 0 {
		return errors.New("sync-timeout must not be negative")
	}

	return nil
}

func marketSecurities(members []member) []pricestore.Security {
	securities := make([]pricestore.Security, 0, len(members))
	for _, item := range members {
		securities = append(securities, pricestore.Security{
			CIK: item.CIK, Symbol: item.Ticker, Name: item.Name,
		})
	}

	return securities
}
