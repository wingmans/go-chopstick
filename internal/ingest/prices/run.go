// Package prices downloads Yahoo Finance prices and corporate actions into the
// local market-data store.
package prices

import (
	"context"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"os"
	"slices"
	"strings"
	"time"
	"wingmans/chopstick/internal/platform/appdata"
	"wingmans/chopstick/internal/platform/ctxlog"
	"wingmans/chopstick/internal/platform/sqlite"

	pricestore "wingmans/chopstick/internal/ingest/prices/internal/store"
	sourceyahoo "wingmans/chopstick/internal/ingest/prices/internal/yahoo"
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
	DataDir      appdata.Dir
	Command      string
	ManifestPath string
	Sets         []string
	DatabasePath string
	BatchDir     string
	From         time.Time
	Through      time.Time
	Tickers      []string
	MaxSymbols   int
	MaxDuration  time.Duration
	SyncTimeout  time.Duration
	Verbose      bool
	Noop         bool
}

type config struct {
	command      string
	databasePath string
	batchDir     string
	from         time.Time
	to           time.Time
	maxSymbols   int
	maxDuration  time.Duration
	syncTimeout  time.Duration
	verbose      bool
	noop         bool
	skipped      []string
	checkGateway func(context.Context) error
}

// Run executes one Yahoo market-data operation.
func Run(ctx context.Context, cfg Config, openClient func(context.Context) (*http.Client, error),
	output, diagnostics io.Writer, logger *slog.Logger, now func() time.Time,
) error {
	if err := validateConfig(cfg); err != nil {
		return err
	}

	internal := config{
		command:      cfg.Command,
		databasePath: cfg.DatabasePath, batchDir: cfg.BatchDir,
		from: cfg.From, to: cfg.Through,
		maxSymbols: cfg.MaxSymbols, maxDuration: cfg.MaxDuration,
		syncTimeout: cfg.SyncTimeout, verbose: cfg.Verbose, noop: cfg.Noop,
	}

	open := pricestore.OpenExisting
	if internal.command == "status" || cfg.Noop {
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

	securities, skippedSets, err := loadSecurities(cfg, output, diagnostics)
	if err != nil {
		return err
	}

	currentTime := now().UTC()
	if internal.command == "status" {
		return reportStatus(ctx, output, store, securities, internal, currentTime)
	}

	internal.skipped = skippedSets

	if internal.command == "sync" || cfg.Noop {
		var skipped []string
		if cfg.Noop {
			skipped, err = store.RegistrationConflicts(ctx, providerYahoo, securities)
		} else {
			skipped, err = store.RegisterForSync(ctx, providerYahoo, securities, currentTime)
		}

		if err != nil {
			return err
		}

		if len(skipped) > 0 {
			if internal.command != "sync" {
				return fmt.Errorf("conflicting stored CIK for %s", skipped[0])
			}

			internal.skipped = append(internal.skipped, skipped...)

			fmt.Fprintf(diagnostics, "Warning: skipped %d due to stored CIK conflicts: %s\n", len(skipped), strings.Join(skipped, ", "))

			securities = slices.DeleteFunc(securities, func(s pricestore.Security) bool { return slices.Contains(skipped, s.Symbol) })
		}
	} else if err := store.RegisterSecurities(ctx, providerYahoo, securities, currentTime); err != nil {
		return err
	}

	if internal.command == "reprocess" {
		return reprocessPrices(ctx, output, diagnostics, store, batches, securities, internal, now)
	}

	if internal.command == "repair" {
		return queueRepairs(ctx, output, store, securities, internal, currentTime)
	}

	if cfg.Noop {
		return reportStatus(ctx, output, store, securities, internal, currentTime)
	}

	fetcher := &yahooFetcher{}

	var httpClient *http.Client
	defer func() {
		if httpClient != nil {
			httpClient.CloseIdleConnections()
		}
	}()

	internal.checkGateway = func(ctx context.Context) error {
		if fetcher.client != nil {
			return nil
		}

		if openClient == nil {
			return errors.New("a Yahoo HTTP client is required")
		}

		client, err := openClient(ctx)
		if err != nil {
			return err
		}

		httpClient = client
		fetcher.client = sourceyahoo.NewClient(client, sourceyahoo.DefaultChartURL, logger)

		return nil
	}

	switch internal.command {
	case "fetch":
		return executeFetch(
			ctx, output, logger, store, batches, fetcher, securities, internal,
		)
	case "sync":
		return executeSync(
			ctx, output, logger, store, batches, fetcher, securities, internal,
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
	fetcher *yahooFetcher,
	securities []pricestore.Security,
	cfg config,
) error {
	ctx = ctxlog.WithLogger(ctx, logger)
	runner := syncRunner{
		Store:       store,
		Fetcher:     fetcher,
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
	fetcher *yahooFetcher,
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
		Fetcher:     fetcher,
		Batches:     batches,
		Now:         time.Now,
		BeforeFetch: cfg.checkGateway,
	}

	summary, err := runner.Sync(ctx, syncConfigFor(cfg, securities))
	writeErr := writeSyncSummary(output, summary, cfg)

	if errors.Is(err, context.DeadlineExceeded) {
		err = fmt.Errorf("%w: %d symbols still require work: %w", ErrSyncIncomplete, summary.Pending, err)
	} else if err == nil && summary.Failed > 0 {
		err = fmt.Errorf("%w: %d Yahoo work items failed and remain pending", ErrSyncIncomplete, summary.Failed)
	}

	return errors.Join(err, writeErr)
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

	prefix := ""
	if cfg.noop {
		prefix = "Preview: "
	}

	_, err = fmt.Fprintf(output, "%s%d of %d selected symbols require work%s\n",
		prefix, len(items), len(securities), skippedSummary(cfg.skipped))

	return err
}

func queueRepairs(
	ctx context.Context,
	output io.Writer,
	store *pricestore.Store,
	securities []pricestore.Security,
	cfg config,
	now time.Time,
) error {
	if cfg.noop {
		_, err := fmt.Fprintf(output, "Would queue %d symbol repairs from %s through %s\n",
			len(securities), cfg.from.Format(dateLayout), cfg.to.Format(dateLayout))

		return err
	}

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

	_, err := fmt.Fprintf(output, "Queued %d symbol repairs\n", len(securities))

	return err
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

func writeSyncSummary(
	output io.Writer,
	summary syncSummary,
	cfg config,
) error {
	_, err := fmt.Fprintf(
		output,
		"synchronization attempted %d Yahoo requests: completed %d, "+
			"recovered %d, failed %d, awaiting close %d, stored %d prices and %d corporate "+
			"actions; %d symbols remain through %s%s\n",
		summary.Attempted,
		summary.Completed,
		summary.Recovered,
		summary.Failed,
		summary.AwaitingClose,
		summary.Prices,
		summary.Actions,
		summary.Pending,
		cfg.to.Format(dateLayout),
		skippedSummary(cfg.skipped),
	)

	return err
}

func skippedSummary(symbols []string) string {
	if len(symbols) == 0 {
		return ""
	}

	return fmt.Sprintf(", skipped %d: %s", len(symbols), strings.Join(symbols, ", "))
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

	if len(cfg.Sets) > 0 && cfg.ManifestPath != "" {
		return errors.New("choose named price sets or a custom manifest")
	}

	if len(cfg.Sets) == 0 && strings.TrimSpace(cfg.ManifestPath) == "" {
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
