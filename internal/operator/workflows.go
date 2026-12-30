// Package operator contains the application workflows invoked by the Chop CLI.
package operator

import (
	"context"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"time"
	"wingmans/chopstick/internal/edgar/filing/workflow"
	"wingmans/chopstick/internal/edgar/sec"
	"wingmans/chopstick/internal/platform/appdata"
	"wingmans/chopstick/internal/register"

	filingview "wingmans/chopstick/internal/edgar/filing"
	filingreport "wingmans/chopstick/internal/edgar/filing/report"
	ownershipimporter "wingmans/chopstick/internal/edgar/ownership/importer"
)

// ParseConfig selects local filing submissions for parsing.
type ParseConfig struct {
	DataDir    appdata.Dir
	Files      []string
	MasterPath string
	AnalysisDB string
	Filter     sec.IndexFilter
	Noop       bool
	Reprocess  bool
}

// parse processes local filing submissions.
func parse(ctx context.Context, output io.Writer, cfg ParseConfig) error {
	dir := cfg.DataDir

	processing := workflow.ProcessingConfig{
		Directory:        dir.Path("parsed"),
		FilingsDirectory: dir.Path("cache", "filings"),
		AnalysisDBPath:   cfg.AnalysisDB,
		Register:         register.At(dir.Root()),
		Reprocess:        cfg.Reprocess,
		Noop:             cfg.Noop,
	}
	if len(cfg.Files) > 0 {
		summary, err := workflow.ProcessLocalSubmissions(
			ctx,
			cfg.Files,
			processing,
		)

		return processingResult(output, cfg.Noop, summary, err)
	}

	summary, err := workflow.ProcessLocalFilings(
		ctx,
		cfg.MasterPath,
		dir.Path("cache", "filings"),
		processing,
		cfg.Filter,
	)

	return processingResult(output, cfg.Noop, summary, err)
}

func processingResult(output io.Writer, noop bool, summary workflow.ProcessingSummary, err error) error {
	if !noop {
		if err != nil && summary.Selected == 0 {
			return err
		}

		_, writeErr := fmt.Fprintf(output, "EDGAR selected=%d processed=%d reused=%d failed=%d\n",
			summary.Selected, summary.Processed, summary.Reused, summary.Failed)

		return errors.Join(err, writeErr)
	}

	_, writeErr := fmt.Fprintf(output, "EDGAR preview selected=%d planned=%d reused=%d failed=%d\n",
		summary.Selected, summary.Planned, summary.Reused, summary.Failed)

	return errors.Join(err, writeErr)
}

// CoverageConfig selects inputs for a coverage report.
type CoverageConfig struct {
	Noop       bool
	MasterPath string
	IndexesDir string
	FilingsDir string
	ParsedDir  string
	AnalysisDB string
	OutputPath string
	Filter     sec.IndexFilter
	SetName    string
	FromYear   int
	ToYear     int
}

// Coverage builds and writes a filing coverage report.
func Coverage(ctx context.Context, output io.Writer, logger *slog.Logger, cfg CoverageConfig) error {
	taxonomy, err := filingview.LoadTaxonomy("")
	if err != nil {
		return err
	}

	report, err := filingreport.Build(ctx, filingreport.Config{
		MasterPath:  cfg.MasterPath,
		IndexesDir:  cfg.IndexesDir,
		FilingsDir:  cfg.FilingsDir,
		ParsedDir:   cfg.ParsedDir,
		AnalysisDB:  cfg.AnalysisDB,
		Filter:      cfg.Filter,
		SetName:     cfg.SetName,
		FromYear:    cfg.FromYear,
		ToYear:      cfg.ToYear,
		Taxonomy:    taxonomy,
		GeneratedAt: time.Now().UTC(),
	})
	if err != nil {
		return err
	}

	if cfg.Noop {
		_, err = fmt.Fprintf(output, "Preview of %s: expected=%d parsed=%d missing=%d filings\n",
			cfg.OutputPath, report.Summary.Expected, report.Summary.Parsed, report.Summary.Missing)

		return err
	}

	if err := filingreport.WriteJSON(cfg.OutputPath, report); err != nil {
		return err
	}

	logger.Info("EDGAR coverage report written",
		"path", cfg.OutputPath,
		"expected", report.Summary.Expected,
		"downloaded", report.Summary.Downloaded,
		"parsed", report.Summary.Parsed,
		"missing", report.Summary.Missing,
		"unparsed", report.Summary.Unparsed,
		"missing_metrics", report.Summary.MissingMetrics,
		"acquisition_requests", len(report.Acquisition),
	)

	_, err = fmt.Fprintf(output, "Coverage in %s: expected=%d parsed=%d missing=%d filings\n",
		cfg.OutputPath, report.Summary.Expected, report.Summary.Parsed, report.Summary.Missing)

	return err
}

// processFilings downloads and processes selected filings.
func processFilings(
	ctx context.Context,
	client *http.Client, output io.Writer,
	dir appdata.Dir,
	masterPath string,
	analysisDB string,
	config sec.FilingDownloadConfig,
	filter sec.IndexFilter,
	reprocess bool,
) error {
	summary, err := workflow.ProcessFilings(
		ctx,
		client,
		masterPath,
		config,
		workflow.ProcessingConfig{
			Directory:        dir.Path("parsed"),
			FilingsDirectory: config.Directory,
			AnalysisDBPath:   analysisDB,
			Register:         register.At(dir.Root()),
			Reprocess:        reprocess,
			Noop:             config.Noop,
		},
		filter,
	)

	return processingResult(output, config.Noop, summary, err)
}

// ImportOwnership runs the finite ownership import workflow.
func ImportOwnership(
	ctx context.Context,
	client *http.Client,
	config ownershipimporter.Config,
) (ownershipimporter.Summary, error) {
	return ownershipimporter.Run(ctx, client, config)
}
