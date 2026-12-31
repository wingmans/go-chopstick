// Package workflow coordinates local filing processing and writes both
// parsed filing artifacts and normalized filing read models.
package workflow

import (
	"context"
	"errors"
	"fmt"
	"time"
	"wingmans/chopstick/internal/edgar/parser"
	"wingmans/chopstick/internal/register"

	filingstore "wingmans/chopstick/internal/edgar/filing/store"
)

const (
	ActionProcessed = "processed"
	ActionReused    = "reused"
	ActionPlanned   = "planned"
)

type ProcessingConfig struct {
	Directory         string
	FilingsDirectory  string
	AnalysisDBPath    string
	AnalysisStore     *filingstore.Store
	Register          register.Register
	FormType          string
	ExpectedAccession string
	Reprocess         bool
	Noop              bool
	SkipDividendView  bool
}

type ProcessingResult struct {
	Action string
	Path   string
	Filing *parser.ParsedFiling
}

// ProcessSubmission parses one SEC submission and writes filing.json plus
// filing-view.json. Noop checks existing results but never parses or persists a
// stale result.
func ProcessSubmission(ctx context.Context, path string, cfg ProcessingConfig) (result ProcessingResult, err error) {
	cfg, closeStore, err := attachAnalysisStore(ctx, cfg)
	if err != nil {
		return result, err
	}
	defer func() { err = errors.Join(err, closeStore()) }()

	metadata, err := parser.ReadSubmissionMetadata(ctx, path)
	if err != nil {
		return result, err
	}

	return processSubmission(ctx, path, cfg, metadata)
}

func processSubmission(ctx context.Context, path string, cfg ProcessingConfig,
	metadata parser.FilingMetadata,
) (ProcessingResult, error) {
	var (
		result ProcessingResult
		err    error
	)

	started := time.Now()

	if cfg.ExpectedAccession != "" && metadata.Accession != cfg.ExpectedAccession {
		return result, fmt.Errorf("selected accession %s does not match submission %s", cfg.ExpectedAccession, metadata.Accession)
	}

	var identity parser.ParsedFiling

	identity.Metadata = metadata
	if err := setSourceReference(&identity, path, cfg.FilingsDirectory); err != nil {
		return result, err
	}

	result.Path, err = identity.ParsedPath(cfg.Directory)
	if err != nil {
		return result, err
	}

	if !cfg.Reprocess {
		result, err = reuseSubmission(ctx, path, cfg, identity, result)
		if err != nil {
			return result, err
		}

		if result.Action == ActionReused {
			if !cfg.Noop {
				if err := cfg.Register.SaveFilingProfile(ctx, path, metadata, result.Filing); err != nil {
					result.Action = ""

					return result, fmt.Errorf("save Register filing profile: %w", err)
				}
			}

			logProcessing(ctx, path, result, cfg, started)

			if result.Filing != nil {
				return result, extractionFailure(result.Filing)
			}

			return result, nil
		}
	}

	if cfg.Noop {
		result.Action = ActionPlanned
		logProcessing(ctx, path, result, cfg, started)

		return result, nil
	}

	result.Filing, err = parser.ParseSubmission(ctx, path)
	if err != nil {
		return result, err
	}

	if err := setSourceReference(result.Filing, path, cfg.FilingsDirectory); err != nil {
		return result, err
	}

	if err := ctx.Err(); err != nil {
		return result, err
	}

	result.Path, err = persistSubmission(ctx, path, cfg, result.Filing)
	if err != nil {
		return result, err
	}

	if err := cfg.Register.SaveFilingProfile(ctx, path, result.Filing.Metadata, result.Filing); err != nil {
		return result, fmt.Errorf("save Register filing profile: %w", err)
	}

	result.Action = ActionProcessed
	logProcessing(ctx, path, result, cfg, started)

	return result, extractionFailure(result.Filing)
}

// Unsupported features are limitations, while malformed XML and broken
// references are processing failures even when their diagnostics are persisted.
func extractionFailure(filing *parser.ParsedFiling) error {
	for _, diagnostic := range filing.Diagnostics {
		if diagnostic.IsExtractionError() {
			return fmt.Errorf("filing %s has extraction errors; inspect diagnostics", filing.AccessionNumber())
		}
	}

	return nil
}
