package edgar

import (
	"context"
	"log/slog"

	"wingman.com/chopstick/internal/edgar/events"

	"github.com/nats-io/nats.go"
	filingprocess "wingman.com/chopstick/internal/edgar/filing/process"
	filingstore "wingman.com/chopstick/internal/edgar/filing/store"
	"wingman.com/chopstick/internal/edgar/sec"
)

// RunExtraction parses acquired submissions and stores normalized results.
func RunExtraction(ctx context.Context, bus *events.NATS, cfg ExtractionConfig,
	logger *slog.Logger,
) error {
	subscription, err := events.Subscribe(bus,
		events.DownloadedSubject+".>", events.ExtractionDurable)
	if err != nil {
		return err
	}

	return events.Consume(ctx, subscription, logger, events.ConsumeConfig{
		Stage: "process", Drain: cfg.Drain, MaxAttempts: cfg.MaxAttempts,
		Failures: cfg.Failures, MinFilingYear: sec.EarliestPipelineYear,
	}, func(message *nats.Msg,
		event events.Event,
	) (string, error) {
		path, err := sec.LocalFilingPath(cfg.FilingsDirectory,
			event.FilingPath)
		if err != nil {
			return "", err
		}

		result, err := filingprocess.ProcessSubmission(ctx, path,
			filingprocess.ProcessingConfig{
				Directory:        cfg.ParsedDirectory,
				FilingsDirectory: cfg.FilingsDirectory,
				AnalysisDBPath:   cfg.AnalysisDBPath,
				AnalysisStore:    cfg.AnalysisStore,
				FormType:         event.FormType,
			})
		if err != nil {
			if result.Action != "" {
				logger.Warn("filing persisted with processing diagnostics",
					"accession", event.AccessionNumber,
					"action", result.Action, "error", err)

				return "", message.Ack()
			}

			return "", err
		}

		logger.Info("filing processed", "accession", event.AccessionNumber,
			"action", result.Action)

		return "", message.Ack()
	})
}

// ExtractionConfig configures the serial filing-extraction worker.
type ExtractionConfig struct {
	FilingsDirectory string
	ParsedDirectory  string
	AnalysisDBPath   string
	AnalysisStore    *filingstore.Store
	Drain            bool
	MaxAttempts      int
	Failures         events.FailureStore
}
