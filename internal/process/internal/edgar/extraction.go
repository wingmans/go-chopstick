package edgar

import (
	"context"
	"log/slog"
	"wingmans/chopstick/internal/edgar/events"
	"wingmans/chopstick/internal/edgar/filing/workflow"
	"wingmans/chopstick/internal/edgar/sec"
	"wingmans/chopstick/internal/platform/appdata"
	"wingmans/chopstick/internal/register"

	filingstore "wingmans/chopstick/internal/edgar/filing/store"

	"github.com/nats-io/nats.go"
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
	}, func(_ *nats.Msg,
		event events.Event,
	) (string, error) {
		path, err := sec.LocalFilingPath(cfg.FilingsDirectory,
			event.FilingPath)
		if err != nil {
			return "", err
		}

		result, err := workflow.ProcessSubmission(ctx, path,
			workflow.ProcessingConfig{
				Directory:         cfg.ParsedDirectory,
				FilingsDirectory:  cfg.FilingsDirectory,
				AnalysisDBPath:    cfg.AnalysisDBPath,
				AnalysisStore:     cfg.AnalysisStore,
				Register:          register.At(cfg.DataDir.Root()),
				FormType:          event.FormType,
				ExpectedAccession: event.AccessionNumber,
			})
		if err != nil {
			if result.Action != "" {
				logger.Warn("filing persisted with processing diagnostics",
					"accession", event.AccessionNumber,
					"action", result.Action, "error", err)

				return "", nil
			}

			return "", err
		}

		logger.Info("filing processed", "accession", event.AccessionNumber,
			"action", result.Action)

		return "", nil
	})
}

// ExtractionConfig configures the serial filing-extraction worker.
type ExtractionConfig struct {
	DataDir          appdata.Dir
	FilingsDirectory string
	ParsedDirectory  string
	AnalysisDBPath   string
	AnalysisStore    *filingstore.Store
	Drain            bool
	MaxAttempts      int
	Failures         events.FailureStore
}
