// Package operator contains the application workflows invoked by the Chop CLI.
package operator

import (
	"context"
	"net/http"
	"time"
	"wingmans/chopstick/internal/edgar/filing/workflow"
	"wingmans/chopstick/internal/edgar/ownership"
	"wingmans/chopstick/internal/edgar/sec"
	"wingmans/chopstick/internal/platform/appdata"
	"wingmans/chopstick/internal/platform/ctxlog"
	"wingmans/chopstick/internal/register"

	filingview "wingmans/chopstick/internal/edgar/filing"
	filingreport "wingmans/chopstick/internal/edgar/filing/report"
	ownershipimporter "wingmans/chopstick/internal/edgar/ownership/importer"
	ownershipstore "wingmans/chopstick/internal/edgar/ownership/store"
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

// Parse processes local filing submissions.
func Parse(ctx context.Context, cfg ParseConfig) error {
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
		_, err := workflow.ProcessLocalSubmissions(
			ctx,
			cfg.Files,
			processing,
		)

		return err
	}

	_, err := workflow.ProcessLocalFilings(
		ctx,
		cfg.MasterPath,
		dir.Path("cache", "filings"),
		processing,
		cfg.Filter,
	)

	return err
}

// CoverageConfig selects inputs for a coverage report.
type CoverageConfig struct {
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
func Coverage(ctx context.Context, cfg CoverageConfig) error {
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

	if err := filingreport.WriteJSON(cfg.OutputPath, report); err != nil {
		return err
	}

	ctxlog.FromContext(ctx).Info("EDGAR coverage report written",
		"path", cfg.OutputPath,
		"expected", report.Summary.Expected,
		"downloaded", report.Summary.Downloaded,
		"parsed", report.Summary.Parsed,
		"missing", report.Summary.Missing,
		"unparsed", report.Summary.Unparsed,
		"missing_metrics", report.Summary.MissingMetrics,
		"acquisition_requests", len(report.Acquisition),
	)

	return nil
}

// ProcessFilings downloads and processes selected filings.
func ProcessFilings(
	ctx context.Context,
	client *http.Client,
	dir appdata.Dir,
	masterPath string,
	analysisDB string,
	config sec.FilingDownloadConfig,
	filter sec.IndexFilter,
	reprocess bool,
) error {
	_, err := workflow.ProcessFilings(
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

	return err
}

// ImportOwnership runs the finite ownership import workflow.
func ImportOwnership(
	ctx context.Context,
	client *http.Client,
	config ownershipimporter.Config,
) (ownershipimporter.Summary, error) {
	return ownershipimporter.Run(ctx, client, config)
}

// OwnershipStatus loads durable ownership coverage and outcome counts.
func OwnershipStatus(
	ctx context.Context,
	databasePath string,
) ([]ownershipstore.Coverage, []ownershipstore.Count, error) {
	store, err := ownershipstore.OpenReadOnly(ctx, databasePath)
	if err != nil {
		return nil, nil, ownershipstore.SetupError(databasePath, err)
	}
	defer func() { _ = store.Close() }()

	coverage, err := store.LatestCoverage(ctx, ownership.ParserVersion)
	if err != nil {
		return nil, nil, err
	}

	counts, err := store.Counts(ctx, "", "")
	if err != nil {
		return nil, nil, err
	}

	return coverage, counts, nil
}
