package main

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"time"
	"wingmans/chopstick/internal/edgar/events"
	"wingmans/chopstick/internal/edgar/sec"
	"wingmans/chopstick/internal/ingest"
	"wingmans/chopstick/internal/platform/appdata"
	"wingmans/chopstick/internal/platform/outbound"
	"wingmans/chopstick/internal/platform/sqlite"
	"wingmans/chopstick/internal/platform/transport"
	"wingmans/chopstick/internal/platform/xerr"
	"wingmans/chopstick/internal/process"

	filingstore "wingmans/chopstick/internal/edgar/filing/store"
	ownershipstore "wingmans/chopstick/internal/edgar/ownership/store"
	pollingstore "wingmans/chopstick/internal/ingest/edgar/polling/store"
)

func runIngest(ctx context.Context, cfg ingest.Config, gateway outbound.Config, logger *slog.Logger) (err error) {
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

	ownership, err := ownershipstore.OpenReadOnly(ctx, cfg.OwnershipDB)
	if err != nil {
		return sqlite.SetupError(err, "Ownership", cfg.OwnershipDB, "./bin/chop setup --ownership --ownership-db "+xerr.ShellArg(cfg.OwnershipDB))
	}
	defer func() { err = errors.Join(err, ownership.Close()) }()

	if err := checkJetStream(ctx, cfg.NATSURL, "ingest", events.SelectionDurable,
		events.SubmissionDurable, events.RequestedDurable, events.OwnershipHistoryDurable, events.OwnershipProcessDurable); err != nil {
		return err
	}

	client := outbound.NewClient(gateway, 30*time.Second)
	defer client.CloseIdleConnections()

	// A slow or unavailable gateway must not delay the local command server.
	ctx, cancel := context.WithCancel(ctx)
	defer cancel()

	checked := make(chan struct{})
	go func() {
		defer close(checked)

		if err := outbound.CheckGateway(ctx, gateway); err != nil && ctx.Err() == nil {
			logger.Warn("outbound gateway unavailable; downloads may fail", "error", err)
		}
	}()

	server := transport.NewServer(cfg.CommandAddress)
	err = ingest.Run(ctx, cfg, server, client, sec.NewRequestGate(), store, ownership, logger)

	cancel()
	<-checked

	return err
}

func runProcess(ctx context.Context, cfg process.Config, logger *slog.Logger) (err error) {
	if err := cfg.Validate(); err != nil {
		return err
	}

	lock, err := appdata.AcquireLock(cfg.DataDir.Path("chop-process.lock"))
	if err != nil {
		return fmt.Errorf("start chop process run: %w", err)
	}
	defer func() { err = errors.Join(err, lock.Close()) }()

	failures, err := ingest.OpenFailureStore(ctx, cfg.PollingDB)
	if err != nil {
		return sqlite.SetupError(err, "Polling", cfg.PollingDB, "./bin/chop setup --polling --polling-db "+xerr.ShellArg(cfg.PollingDB))
	}
	defer func() { err = errors.Join(err, failures.Close()) }()

	analysis, err := filingstore.OpenExisting(ctx, cfg.AnalysisDB)
	if err != nil {
		return sqlite.SetupError(err, "Analysis", cfg.AnalysisDB, "./bin/chop setup --analysis --analysis-db "+xerr.ShellArg(cfg.AnalysisDB))
	}
	defer func() { err = errors.Join(err, analysis.Close()) }()

	ownership, err := ownershipstore.OpenExisting(ctx, cfg.OwnershipDB)
	if err != nil {
		return sqlite.SetupError(err, "Ownership", cfg.OwnershipDB, "./bin/chop setup --ownership --ownership-db "+xerr.ShellArg(cfg.OwnershipDB))
	}
	defer func() { err = errors.Join(err, ownership.Close()) }()

	if err := checkJetStream(ctx, cfg.NATSURL, "processing", events.ExtractionDurable,
		events.OwnershipProcessDurable); err != nil {
		return err
	}

	return process.Run(ctx, cfg, failures, analysis, ownership, logger)
}

func checkJetStream(ctx context.Context, natsURL, service string, durables ...string) error {
	bus, err := events.Connect(ctx, natsURL)
	if err != nil {
		return err
	}
	defer bus.CloseImmediately()

	if err := bus.CheckResources(ctx, durables...); err != nil {
		return fmt.Errorf("%s JetStream resources: %w; inspect with ./bin/chop doctor", service, err)
	}

	return nil
}
