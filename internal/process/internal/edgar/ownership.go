package edgar

import (
	"context"
	"log/slog"
	"time"

	"github.com/nats-io/nats.go"

	"wingman.com/chopstick/internal/edgar/events"
	ownershipimporter "wingman.com/chopstick/internal/edgar/ownership/importer"
	ownershipstore "wingman.com/chopstick/internal/edgar/ownership/store"
	"wingman.com/chopstick/internal/edgar/sec"
)

// RunOwnership consumes acquisition outcomes and applies them from local files.
func RunOwnership(ctx context.Context, bus *events.NATS, cfg ExtractionConfig,
	databasePath string, logger *slog.Logger,
) error {
	store, err := ownershipstore.OpenExisting(ctx, databasePath)
	if err != nil {
		return err
	}
	defer func() { _ = store.Close() }()

	subscription, err := events.Subscribe(bus,
		events.OwnershipAcquiredSubject+".>", events.OwnershipProcessDurable)
	if err != nil {
		return err
	}

	return events.Consume(ctx, subscription, logger, events.ConsumeConfig{
		Stage: events.OwnershipProcessStage, Drain: cfg.Drain, MaxAttempts: cfg.MaxAttempts,
		Failures: cfg.Failures, MinFilingYear: sec.EarliestPipelineYear,
	}, func(message *nats.Msg, event events.Event) (string, error) {
		decision, err := applyOwnership(ctx, store, cfg.FilingsDirectory, event)
		if err != nil {
			return "", err
		}

		return decision.String(), message.Ack()
	})
}

func applyOwnership(ctx context.Context, store *ownershipstore.Store,
	directory string, event events.Event,
) (ownershipimporter.Decision, error) {
	filed, err := time.Parse(time.DateOnly, event.FilingDate)
	if err != nil {
		return ownershipimporter.DecisionFailed, err
	}

	record := sec.EdgarIndex{
		CIK: event.CIK, CompanyName: event.CompanyName,
		FormType: event.FormType, DateFiled: filed, FilingPath: event.FilingPath,
	}

	decision, _, err := ownershipimporter.ProcessRetained(
		ctx, store, directory, record, event.AcquisitionError)

	return decision, err
}
