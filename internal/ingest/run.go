// Package ingest composes EDGAR acquisition and its operator endpoint.
package ingest

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"sync"
	"time"
	"wingmans/chopstick/internal/config"
	"wingmans/chopstick/internal/edgar/events"
	"wingmans/chopstick/internal/edgar/sec"
	"wingmans/chopstick/internal/ingest/edgar"
	"wingmans/chopstick/internal/platform/appdata"
	"wingmans/chopstick/internal/platform/ctxlog"
	"wingmans/chopstick/internal/platform/outbound"
	"wingmans/chopstick/internal/platform/sqlite"
	"wingmans/chopstick/internal/platform/transport"
	"wingmans/chopstick/internal/platform/workers"
	"wingmans/chopstick/internal/platform/xerr"

	ownershipstore "wingmans/chopstick/internal/edgar/ownership/store"
	pollingstore "wingmans/chopstick/internal/ingest/edgar/polling/store"
)

// Run starts discovery, acquisition, and the local command server.
func Run(ctx context.Context, cfg config.Config, logger *slog.Logger) error {
	if err := cfg.ValidateIngest(); err != nil {
		return err
	}

	lock, err := appdata.AcquireLock(appdata.Path("chop-ingest.lock"))
	if err != nil {
		return fmt.Errorf("start chop ingest run: %w", err)
	}
	defer func() { _ = lock.Close() }()

	store, err := pollingstore.OpenExisting(ctx, cfg.PollingDB)
	if err != nil {
		return sqlite.SetupError(err, "Polling", cfg.PollingDB, "./bin/chop setup --polling --polling-db "+xerr.ShellArg(cfg.PollingDB))
	}
	defer func() { _ = store.Close() }()

	ownership, err := ownershipstore.OpenReadOnly(ctx, cfg.OwnershipDB)
	if err != nil {
		return sqlite.SetupError(err, "Ownership", cfg.OwnershipDB, "./bin/chop setup --ownership --ownership-db "+xerr.ShellArg(cfg.OwnershipDB))
	}
	defer func() { _ = ownership.Close() }()

	if err := checkJetStream(ctx, cfg.NATSURL); err != nil {
		return err
	}

	ctx, cancel := context.WithCancel(ctx)
	defer cancel()

	admin := &adminHandler{config: cfg, startedAt: time.Now().UTC(), logger: logger}
	gate := sec.NewRequestGate()
	acquisition := edgar.SubmissionConfig{
		Directory: cfg.FilingsDirectory, UserAgent: cfg.UserAgent,
		BaseURL: cfg.BaseURL, MaxAttempts: cfg.MaxAttempts,
		Store: store, Ownership: ownership, RequestGate: gate,
	}

	var running sync.WaitGroup

	running.Go(func() {
		if err := outbound.CheckGateway(ctx); err != nil && ctx.Err() == nil {
			logger.Warn("outbound gateway unavailable; downloads may fail", "error", err)
		}
	})
	running.Go(func() {
		reconcileAtStartup(ctx, cfg, logger.With("role", "reconcile"), gate)
	})

	for _, role := range []string{"atom", "selection", "submission"} {
		running.Go(func() {
			workers.Supervise(ctx, role, logger, func() error {
				return runRole(ctx, role, cfg, acquisition, logger)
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

func checkJetStream(ctx context.Context, natsURL string) error {
	bus, err := events.Connect(ctx, natsURL)
	if err != nil {
		return err
	}
	defer bus.CloseImmediately()

	if err := bus.CheckResources(ctx, events.SelectionDurable,
		events.SubmissionDurable, events.OwnershipProcessDurable); err != nil {
		return fmt.Errorf("ingest JetStream resources: %w; inspect with ./bin/chop doctor", err)
	}

	return nil
}

func runRole(ctx context.Context, role string, cfg config.Config,
	acquisition edgar.SubmissionConfig, logger *slog.Logger,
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
			Interval: cfg.Interval, Store: acquisition.Store, UserAgent: cfg.UserAgent,
			Publisher: bus, RequestGate: acquisition.RequestGate,
		})
	case "selection":
		return edgar.RunSelection(ctx, bus, edgar.SelectionConfig{
			SetName: cfg.SetName, CIKs: cfg.CIKs, FormTypes: cfg.FormTypes,
		}, logger)
	case "submission":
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
