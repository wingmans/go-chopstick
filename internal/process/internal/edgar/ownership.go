package edgar

import (
	"context"
	"fmt"
	"log/slog"
	"time"
	"wingmans/chopstick/internal/edgar/events"
	"wingmans/chopstick/internal/edgar/sec"

	"github.com/nats-io/nats.go"

	ownershipimporter "wingmans/chopstick/internal/edgar/ownership/importer"
	ownershipstore "wingmans/chopstick/internal/edgar/ownership/store"
)

// RunOwnership consumes acquisition outcomes and applies them from local files.
func RunOwnership(ctx context.Context, bus *events.NATS, cfg ExtractionConfig,
	store *ownershipstore.Store, logger *slog.Logger,
) error {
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
		ctx, store, directory, record)

	// Batch imports retain a failed outcome and continue. The consumer
	// needs an error to retry that same accession instead of acknowledging it.
	if err == nil && decision == ownershipimporter.DecisionFailed {
		status, readErr := store.Status(ctx, event.AccessionNumber)
		if readErr != nil {
			return decision, readErr
		}

		return decision, fmt.Errorf("process ownership %s: %s", event.AccessionNumber, status.Diagnostic)
	}

	return decision, err
}
