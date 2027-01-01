// Package ingest composes EDGAR acquisition and its operator endpoint.
package ingest

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"sync"
	"time"
	"wingmans/chopstick/internal/edgar/events"
	"wingmans/chopstick/internal/edgar/ownership"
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

// Run opens the existing stores and starts acquisition and the local command server.
func Run(ctx context.Context, cfg Config, gateway outbound.Config, logger *slog.Logger) (err error) {
	lock, err := appdata.AcquireLock(cfg.DataDir.Path("chop-ingest.lock"))
	if err != nil {
		return fmt.Errorf("start chop ingest run: %w", err)
	}
	defer func() { err = errors.Join(err, lock.Close()) }()

	store, err := pollingstore.OpenExisting(ctx, cfg.PollingDB)
	if err != nil {
		return sqlite.SetupError(err, "Polling", cfg.PollingDB, "./bin/chop setup --polling --polling-db "+xerr.ShellArg(cfg.PollingDB))
	}
	defer func() { err = errors.Join(err, store.Close()) }()

	ownershipDB, err := ownershipstore.OpenReadOnly(ctx, cfg.OwnershipDB)
	if err != nil {
		return sqlite.SetupError(err, "Ownership", cfg.OwnershipDB, "./bin/chop setup --ownership --ownership-db "+xerr.ShellArg(cfg.OwnershipDB))
	}
	defer func() { err = errors.Join(err, ownershipDB.Close()) }()

	if err := events.CheckJetStream(ctx, cfg.NATSURL, "ingest", events.SelectionDurable,
		events.SubmissionDurable, events.RequestedDurable, events.OwnershipHistoryDurable, events.OwnershipProcessDurable); err != nil {
		return err
	}

	client := outbound.NewClient(gateway, 30*time.Second)
	defer client.CloseIdleConnections()

	ctx, cancel := context.WithCancel(ctx)
	defer cancel()

	ctx = ctxlog.WithLogger(ctx, logger)
	gate := sec.NewRequestGate()
	admin := &adminHandler{config: cfg, startedAt: time.Now().UTC(), logger: logger}
	acquisition := edgar.SubmissionConfig{
		Directory: cfg.FilingsDirectory, UserAgent: cfg.UserAgent,
		BaseURL: cfg.BaseURL, MaxAttempts: cfg.MaxAttempts,
		Store: store, Ownership: ownershipDB, RequestGate: gate,
	}

	var running sync.WaitGroup

	// A slow gateway must not delay the local command server.
	running.Go(func() {
		if err := outbound.CheckGateway(ctx, gateway); err != nil && ctx.Err() == nil {
			logger.Warn("outbound gateway unavailable; downloads may fail", "error", err)
		}
	})

	running.Go(func() {
		reconcileAtStartup(ctx, cfg.DiscoveryConfig, client, logger.With("role", "reconcile"), gate)
		edgar.RunIndexSchedule(ctx, client, cfg.DiscoveryConfig, store, gate, logger.With("role", "indexes"))
	})

	for _, role := range []string{"atom", "selection", "submission"} {
		running.Go(func() {
			workers.Supervise(ctx, role, logger, func() error {
				return runRole(ctx, role, cfg, client, acquisition, logger)
			})
		})
	}

	logger.Info("starting ingest", "command_address", cfg.CommandAddress,
		"set", cfg.SetName, "financial_forms", cfg.FormTypes,
		"ownership_forms", ownership.SupportedFormTypes(),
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

func runRole(ctx context.Context, role string, cfg Config,
	client *http.Client, acquisition edgar.SubmissionConfig, logger *slog.Logger,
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
		return edgar.RunAtom(ctx, client, edgar.AtomConfig{
			Interval: cfg.Interval, Store: acquisition.Store, UserAgent: cfg.UserAgent,
			Publisher: bus, RequestGate: acquisition.RequestGate,
		})
	case "selection":
		return edgar.RunSelection(ctx, bus, edgar.SelectionConfig{
			SetName: cfg.SetName, CIKs: cfg.CIKs, FormTypes: cfg.FormTypes,
		}, logger)
	case "submission":
		return edgar.RunSubmission(ctx, bus, client, acquisition, logger)
	default:
		return fmt.Errorf("unknown ingest role %q", role)
	}
}

func reconcileAtStartup(ctx context.Context, cfg edgar.DiscoveryConfig, client *http.Client,
	logger *slog.Logger, gate *sec.RequestGate,
) {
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
