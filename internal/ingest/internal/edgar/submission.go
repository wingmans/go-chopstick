package edgar

import (
	"context"
	"encoding/json"
	"log/slog"
	"time"

	"wingman.com/chopstick/internal/edgar/events"

	"github.com/nats-io/nats.go"
	"wingman.com/chopstick/internal/edgar/sec"
	"wingman.com/chopstick/internal/platform/outbound"
)

const submissionTimeout = 30 * time.Second

// RunSubmission acquires authoritative raw submissions for selected filings.
func RunSubmission(ctx context.Context, bus *events.NATS, cfg SubmissionConfig,
	logger *slog.Logger,
) error {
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
		Failures: cfg.Failures, MinFilingYear: sec.EarliestPipelineYear,
		RetryDelay: sec.WorkRetryDelay,
	}, func(message *nats.Msg,
		event events.Event,
	) (string, error) {
		record := sec.EdgarIndex{
			CIK:         event.CIK,
			CompanyName: event.CompanyName,
			FormType:    event.FormType,
			FilingPath:  event.FilingPath,
			IndexPath:   "",
		}
		if err := downloader.Download(ctx, record); err != nil {
			return "", err
		}

		event.IndexPath = ""

		payload, err := json.Marshal(event)
		if err != nil {
			return "", err
		}

		subject := events.SubjectFor(events.DownloadedSubject,
			event.FormType)

		messageID := "filing.downloaded:" + event.AccessionNumber
		if err := bus.Publish(ctx, subject, messageID, payload); err != nil {
			return "", err
		}

		logger.Info("filing ready", "accession", event.AccessionNumber)

		return "", message.Ack()
	})
}

// SubmissionConfig configures the serial submission-acquisition worker.
type SubmissionConfig struct {
	Directory   string
	UserAgent   string
	BaseURL     string
	Drain       bool
	MaxAttempts int
	Failures    events.FailureStore
	RequestGate *sec.RequestGate
}
