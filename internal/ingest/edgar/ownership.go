package edgar

import (
	"context"
	"encoding/json"
	"fmt"
	"log/slog"

	"github.com/nats-io/nats.go"

	"wingman.com/chopstick/internal/edgar/events"
	"wingman.com/chopstick/internal/edgar/ownership"
	ownershipstore "wingman.com/chopstick/internal/edgar/ownership/store"
	"wingman.com/chopstick/internal/edgar/sec"
	"wingman.com/chopstick/internal/platform/outbound"
)

// RunOwnershipAcquisition keeps the discovery consumer's cursor and hands
// completed acquisitions to the ownership processor.
func RunOwnershipAcquisition(ctx context.Context, bus *events.NATS,
	cfg SubmissionConfig, ownershipDB string, logger *slog.Logger,
) error {
	store, err := ownershipstore.OpenReadOnly(ctx, ownershipDB)
	if err != nil {
		return err
	}
	defer func() { _ = store.Close() }()

	downloader, err := sec.NewFilingDownloader(
		outbound.NewClient(submissionTimeout), sec.FilingDownloadConfig{
			Directory: cfg.Directory, UserAgent: cfg.UserAgent,
			BaseURL: cfg.BaseURL, RequestGate: cfg.RequestGate,
		})
	if err != nil {
		return err
	}

	subscription, err := events.Subscribe(bus, events.DiscoverySubject+".>", events.OwnershipDurable)
	if err != nil {
		return err
	}

	return events.Consume(ctx, subscription, logger, events.ConsumeConfig{
		Stage: "ownership", Drain: cfg.Drain, MaxAttempts: cfg.MaxAttempts,
		Failures: cfg.Failures, MinFilingYear: sec.EarliestPipelineYear,
		RetryDelay: sec.WorkRetryDelay,
	}, func(message *nats.Msg, event events.Event) (string, error) {
		if !ownership.RecognizesForm(event.FormType) {
			return "ignored", message.Ack()
		}

		accession, err := ownership.AccessionFromPath(event.FilingPath)
		if err != nil {
			return "", err
		}

		needed, err := store.NeedsImport(ctx, accession, ownership.ParserVersion)
		if err != nil {
			return "", err
		}

		if !needed {
			return "reused", message.Ack()
		}

		metadata, err := message.Metadata()
		if err != nil {
			return "", err
		}

		record := sec.EdgarIndex{
			CIK: event.CIK, CompanyName: event.CompanyName,
			FormType: event.FormType, FilingPath: event.FilingPath,
		}
		event.AcquisitionError = ""

		if err := downloader.Download(ctx, record); err != nil {
			if ctx.Err() != nil {
				return "", ctx.Err()
			}

			event.AcquisitionError = err.Error()
		}

		// Redelivery republishes the same outcome. An explicit retry
		// republished as a new discovery has its own stream sequence.
		event.EventID = fmt.Sprintf("filing.ownership.acquired:%s:%d",
			accession, metadata.Sequence.Stream)

		payload, err := json.Marshal(event)
		if err != nil {
			return "", err
		}

		subject := events.SubjectFor(events.OwnershipAcquiredSubject, event.FormType)
		if err := bus.Publish(ctx, subject, event.EventID, payload); err != nil {
			return "", err
		}

		return "", message.Ack()
	})
}
