package edgar

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"math/rand/v2"
	"os"
	"time"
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

	return events.Consume(ctx, subscription, logger, cfg.consumer("process"), func(_ *nats.Msg,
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
				Reprocess:         cfg.Reprocess,
			})
		if err != nil {
			if source, ok := errors.AsType[*os.PathError](err); ok && source.Path == path && errors.Is(err, os.ErrNotExist) {
				return events.Blocked, fmt.Errorf("extraction blocked for %s: %w", event.AccessionNumber, err)
			}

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
	Reprocess        bool
	Drain            bool
	MaxAttempts      int
	Failures         events.FailureStore
}

func (cfg ExtractionConfig) consumer(stage string) events.ConsumeConfig {
	return events.ConsumeConfig{
		Stage: stage, Drain: cfg.Drain, MaxAttempts: cfg.MaxAttempts,
		Failures: cfg.Failures, MinFilingYear: sec.EarliestPipelineYear,
		RetryDelay: processingRetryDelay,
	}
}

func processingRetryDelay(_ error, attempts int) time.Duration {
	// Keep the jittered windows disjoint until the 16-minute cap.
	limit := time.Minute << min(max(attempts-1, 0), 4)

	return limit - rand.N(limit/4)
}
