package edgar

import (
	"context"
	"encoding/json"
	"fmt"
	"log/slog"
	"net/http"
	"wingmans/chopstick/internal/edgar/events"
	"wingmans/chopstick/internal/edgar/ownership"
	"wingmans/chopstick/internal/edgar/sec"

	"github.com/nats-io/nats.go"

	filingforms "wingmans/chopstick/internal/edgar/filing/forms"
	ownershipstore "wingmans/chopstick/internal/edgar/ownership/store"
	pollingstore "wingmans/chopstick/internal/ingest/edgar/polling/store"
)

// RunSubmission acquires authoritative raw submissions for selected filings.
func RunSubmission(ctx context.Context, bus *events.NATS, client *http.Client, cfg SubmissionConfig,
	logger *slog.Logger,
) error {
	downloader, err := sec.NewFilingDownloader(
		client, sec.FilingDownloadConfig{
			Directory: cfg.Directory, UserAgent: cfg.UserAgent,
			BaseURL: cfg.BaseURL, RequestGate: cfg.RequestGate,
		})
	if err != nil {
		return err
	}

	filter, durable := events.SelectedSubject, events.SubmissionDurable
	if cfg.History {
		filter, durable = events.OwnershipHistorySubject, events.OwnershipHistoryDurable
	}

	subscription, err := events.Subscribe(bus, filter+".>", durable)
	if err != nil {
		return err
	}

	var requested *nats.Subscription
	if !cfg.History {
		requested, err = events.Subscribe(bus, events.RequestedSubject+".>", events.RequestedDurable)
		if err != nil {
			return err
		}
	}

	return events.Consume(ctx, subscription, logger, events.ConsumeConfig{
		Priority: requested,
		Stage:    "download", Drain: cfg.Drain, MaxAttempts: cfg.MaxAttempts,
		Failures: cfg.Store, MinFilingYear: sec.EarliestPipelineYear,
		RetryDelay: sec.WorkRetryDelay,
	}, func(message *nats.Msg,
		event events.Event,
	) (string, error) {
		// Check the queued decision, including selections made before the
		// split. Atom, scheduled catch-up and on-demand requests stay live.
		if !cfg.History && historicalOwnership(event) {
			target := events.SubjectFor(events.OwnershipHistorySubject, event.FormType)

			metadata, err := message.Metadata()
			if err != nil {
				return events.Deferred, err
			}

			id := fmt.Sprintf("filing.history:%d", metadata.Sequence.Stream)
			if err := bus.Publish(ctx, target, id, message.Data); err != nil {
				return events.Deferred, err
			}

			return events.Deferred, nil
		}

		filing, err := cfg.Store.GetFiling(ctx, event.AccessionNumber)
		if err != nil {
			return "", fmt.Errorf("read filing reference: %w", err)
		}

		isOwnership := ownership.RecognizesForm(filing.FormType)
		if isOwnership && event.SelectionMode != "on-demand" {
			needed, err := cfg.Ownership.NeedsImport(ctx, event.AccessionNumber, ownership.ParserVersion)
			if err != nil {
				return "", err
			}

			if !needed {
				return "reused", nil
			}
		}

		if err := downloader.Download(ctx, sec.EdgarIndex{FilingPath: filing.FilingPath}); err != nil {
			return "", err
		}

		logger.Info("filing ready", "accession", event.AccessionNumber)

		if !isOwnership && !filingforms.SupportsFormType(filing.FormType) {
			return "", nil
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

		return "", nil
	})
}

func historicalOwnership(event events.Event) bool {
	return event.SourceFeed == "BATCH" && (event.SelectionMode == "" || event.SelectionMode == "automatic") &&
		ownership.SupportsForm(event.FormType)
}

// SubmissionConfig configures the serial submission-acquisition worker.
type SubmissionConfig struct {
	Directory   string
	Ownership   *ownershipstore.Store
	UserAgent   string
	BaseURL     string
	Drain       bool
	History     bool
	MaxAttempts int
	Store       *pollingstore.Store
	RequestGate *sec.RequestGate
}
