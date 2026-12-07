// Package ingest composes EDGAR acquisition and its operator endpoint.
package ingest

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"sync"
	"time"

	"wingman.com/chopstick/internal/config"
	"wingman.com/chopstick/internal/edgar/events"
	newsstore "wingman.com/chopstick/internal/edgar/news/store"
	ownershipstore "wingman.com/chopstick/internal/edgar/ownership/store"
	"wingman.com/chopstick/internal/edgar/sec"
	"wingman.com/chopstick/internal/ingest/internal/edgar"
	pollingstore "wingman.com/chopstick/internal/ingest/internal/edgar/polling/store"
	"wingman.com/chopstick/internal/platform/appdata"
	"wingman.com/chopstick/internal/platform/ctxlog"
	"wingman.com/chopstick/internal/platform/outbound"
	"wingman.com/chopstick/internal/platform/sqlite"
	"wingman.com/chopstick/internal/platform/transport"
	"wingman.com/chopstick/internal/platform/workers"
	"wingman.com/chopstick/internal/platform/xerr"
)

// Run starts discovery, acquisition, and the local command server.
func Run(ctx context.Context, cfg config.Config, logger *slog.Logger) error {
	if err := cfg.Validate(); err != nil {
		return err
	}

	unlock, err := appdata.AcquireServiceLocks("chop-ingest")
	if err != nil {
		return err
	}
	defer func() { _ = unlock() }()

	if err := checkDependencies(ctx, cfg); err != nil {
		return err
	}

	ctx, cancel := context.WithCancel(ctx)
	defer cancel()

	admin := &adminHandler{config: cfg, startedAt: time.Now().UTC(), logger: logger}
	gate := sec.NewRequestGate()

	var running sync.WaitGroup

	running.Go(func() {
		if err := outbound.CheckGateway(ctx); err != nil && ctx.Err() == nil {
			logger.Warn("outbound gateway unavailable; downloads may fail", "error", err)
		}
	})
	running.Go(func() {
		reconcileAtStartup(ctx, cfg, logger.With("role", "reconcile"), gate)
	})

	for _, role := range []string{"atom", "selection", "submission", "ownership"} {
		running.Go(func() {
			workers.Supervise(ctx, role, logger, func() error {
				return runRole(ctx, role, cfg, logger, gate)
			})
		})
	}

	logger.Info("starting ingest", "command_address", cfg.CommandAddress,
		"set", cfg.SetName, "financial_forms", cfg.FormTypes,
		"ownership_forms", edgar.AutomaticOwnershipFormTypes(),
		"on_demand_forms", []string{"S-1", "S-1/A"})
	server := transport.NewServer(cfg.CommandAddress)
	err = server.Start(ctx, func(payload []byte) []byte { return admin.Handle(ctx, payload) })

	cancel()
	running.Wait()
	admin.imports.Wait()

	if errors.Is(err, context.Canceled) {
		return nil
	}

	return err
}

func checkDependencies(ctx context.Context, cfg config.Config) error {
	for _, db := range []struct {
		label, path, flag string
		inspect           func(context.Context, string) error
	}{
		{"Polling", cfg.PollingDB, "--polling-db", pollingstore.InspectSchema},
		{"Ownership", cfg.OwnershipDB, "--ownership-db", ownershipstore.InspectSchema},
		{"News", cfg.NewsDB, "--news-db", newsstore.InspectSchema},
	} {
		if err := db.inspect(ctx, db.path); err != nil {
			return sqlite.SetupError(err, db.label, db.path, "./bin/chop setup "+db.flag+" "+xerr.ShellArg(db.path))
		}
	}

	bus, err := events.Connect(ctx, cfg.NATSURL)
	if err != nil {
		return err
	}
	defer bus.CloseImmediately()

	if err := bus.CheckResources(ctx, events.SelectionDurable,
		events.SubmissionDurable, events.OwnershipDurable); err != nil {
		return fmt.Errorf("ingest JetStream resources: %w; inspect with ./bin/chop doctor", err)
	}

	// Check that the handoff is provisioned before advancing the existing
	// ownership discovery cursor.
	if err := bus.CheckResources(ctx, events.OwnershipProcessDurable); err != nil {
		return fmt.Errorf("ownership handoff: %w; run ./bin/chop setup", err)
	}

	return nil
}

func runRole(ctx context.Context, role string, cfg config.Config,
	logger *slog.Logger, gate *sec.RequestGate,
) error {
	logger = logger.With("role", role)
	ctx = ctxlog.WithLogger(ctx, logger)

	bus, err := events.Connect(ctx, cfg.NATSURL)
	if err != nil {
		return err
	}

	defer func() { _ = bus.Close() }()

	switch role {
	case "atom":
		return edgar.RunAtom(ctx, edgar.AtomConfig{
			Interval: cfg.Interval, DBPath: cfg.PollingDB, UserAgent: cfg.UserAgent,
			Publisher: bus, RequestGate: gate,
		})
	case "selection":
		return edgar.RunSelection(ctx, bus, edgar.SelectionConfig{
			SetName: cfg.SetName, CIKs: cfg.CIKs, FormTypes: cfg.FormTypes,
		}, logger)
	case "submission", "ownership":
		failures, err := pollingstore.OpenExisting(ctx, cfg.PollingDB)
		if err != nil {
			return err
		}
		defer func() { _ = failures.Close() }()

		acquisition := edgar.SubmissionConfig{
			Directory: cfg.FilingsDirectory, UserAgent: cfg.UserAgent,
			BaseURL: cfg.BaseURL, MaxAttempts: cfg.MaxAttempts,
			Failures: failures, RequestGate: gate,
		}
		if role == "ownership" {
			return edgar.RunOwnershipAcquisition(ctx, bus, acquisition, cfg.OwnershipDB, logger)
		}

		return edgar.RunSubmission(ctx, bus, acquisition, logger)
	default:
		return fmt.Errorf("unknown ingest role %q", role)
	}
}

func reconcileAtStartup(ctx context.Context, cfg config.Config,
	logger *slog.Logger, gate *sec.RequestGate,
) {
	client := outbound.NewClient(30 * time.Second)
	if err := edgar.EnsureMasterIndex(ctx, client, cfg, logger, gate); err != nil {
		if ctx.Err() == nil {
			logger.Warn("master index bootstrap failed", "error", err)
		}

		return
	}

	if err := edgar.ReconcileMasterIndex(ctx, cfg, logger); err != nil && ctx.Err() == nil {
		logger.Warn("master index reconciliation failed", "error", err)
	}
}
