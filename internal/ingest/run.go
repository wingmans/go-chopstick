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
	if err := cfg.Validate(); err != nil {
		return err
	}

	lock, err := appdata.AcquireLock(appdata.Path("chop-ingest.lock"))
	if err != nil {
		return fmt.Errorf("start chop-ingest: %w", err)
	}
	defer func() { _ = lock.Close() }()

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

	for _, role := range []string{"atom", "selection", "submission"} {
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
		label, path, flags string
		inspect            func(context.Context, string) error
	}{
		{"Polling", cfg.PollingDB, "--polling --polling-db", pollingstore.InspectSchema},
		{"Ownership", cfg.OwnershipDB, "--ownership --ownership-db", ownershipstore.InspectSchema},
	} {
		if err := db.inspect(ctx, db.path); err != nil {
			return sqlite.SetupError(err, db.label, db.path, "./bin/chop setup "+db.flags+" "+xerr.ShellArg(db.path))
		}
	}

	bus, err := events.Connect(ctx, cfg.NATSURL)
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
	case "submission":
		store, err := pollingstore.OpenExisting(ctx, cfg.PollingDB)
		if err != nil {
			return err
		}
		defer func() { _ = store.Close() }()

		acquisition := edgar.SubmissionConfig{
			Directory: cfg.FilingsDirectory, UserAgent: cfg.UserAgent,
			BaseURL: cfg.BaseURL, MaxAttempts: cfg.MaxAttempts,
			Store: store, OwnershipDB: cfg.OwnershipDB, RequestGate: gate,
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
