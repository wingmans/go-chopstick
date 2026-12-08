package edgar

import (
	"context"
	"encoding/json"
	"fmt"
	"log/slog"
	"time"
	"wingmans/chopstick/internal/edgar/events"
	"wingmans/chopstick/internal/edgar/ownership"
	"wingmans/chopstick/internal/edgar/sec"
	"wingmans/chopstick/internal/platform/outbound"

	"github.com/nats-io/nats.go"

	filingforms "wingmans/chopstick/internal/edgar/filing/forms"
	ownershipstore "wingmans/chopstick/internal/edgar/ownership/store"
	pollingstore "wingmans/chopstick/internal/ingest/edgar/polling/store"
)

const submissionTimeout = 30 * time.Second

// RunSubmission acquires authoritative raw submissions for selected filings.
func RunSubmission(ctx context.Context, bus *events.NATS, cfg SubmissionConfig,
	logger *slog.Logger,
) error {
	owned, err := ownershipstore.OpenReadOnly(ctx, cfg.OwnershipDB)
	if err != nil {
		return err
	}
	defer func() { _ = owned.Close() }()

	downloader, err := sec.NewFilingDownloader(
		outbound.NewClient(submissionTimeout), sec.FilingDownloadConfig{
			Directory: cfg.Directory, UserAgent: cfg.UserAgent,
			BaseURL: cfg.BaseURL, RequestGate: cfg.RequestGate,
		})
	if err != nil {
		return err
	}

	subscription, err := events.Subscribe(bus, events.SelectedSubject+".>",
		events.SubmissionDurable)
	if err != nil {
		return err
	}

	return events.Consume(ctx, subscription, logger, events.ConsumeConfig{
		Stage: "download", Drain: cfg.Drain, MaxAttempts: cfg.MaxAttempts,
		Failures: cfg.Store, MinFilingYear: sec.EarliestPipelineYear,
		RetryDelay: sec.WorkRetryDelay,
	}, func(message *nats.Msg,
		event events.Event,
	) (string, error) {
		filing, err := cfg.Store.GetFiling(ctx, event.AccessionNumber)
		if err != nil {
			return "", fmt.Errorf("read filing reference: %w", err)
		}

		isOwnership := ownership.RecognizesForm(filing.FormType)
		if isOwnership && event.SelectionMode != "on-demand" {
			needed, err := owned.NeedsImport(ctx, event.AccessionNumber, ownership.ParserVersion)
			if err != nil {
				return "", err
			}

			if !needed {
				return "reused", message.Ack()
			}
		}

		if err := downloader.Download(ctx, sec.EdgarIndex{FilingPath: filing.FilingPath}); err != nil {
			return "", err
		}

		logger.Info("filing ready", "accession", event.AccessionNumber)

		if !isOwnership && !filingforms.SupportsFormType(filing.FormType) {
			return "", message.Ack()
		}

		subject := events.DownloadedSubject
		if isOwnership {
			subject = events.OwnershipAcquiredSubject
		}

		metadata, err := message.Metadata()
		if err != nil {
			return "", err
		}

		event.EventID = fmt.Sprintf("%s:%s:%d", subject, event.AccessionNumber, metadata.Sequence.Stream)
		event.CIK, event.CompanyName = filing.CIK, filing.CompanyName
		event.FilingDate, event.FormType = filing.FilingDate, filing.FormType
		event.FilingPath, event.FilingURL = filing.FilingPath, filing.FilingURL
		event.SourceFeed = filing.SourceFeed
		event.IndexPath = ""

		payload, err := json.Marshal(event)
		if err != nil {
			return "", err
		}

		if err := bus.Publish(ctx, events.SubjectFor(subject, event.FormType), event.EventID, payload); err != nil {
			return "", err
		}

		return "", message.Ack()
	})
}

// SubmissionConfig configures the serial submission-acquisition worker.
type SubmissionConfig struct {
	Directory   string
	OwnershipDB string
	UserAgent   string
	BaseURL     string
	Drain       bool
	MaxAttempts int
	Store       *pollingstore.Store
	RequestGate *sec.RequestGate
}
