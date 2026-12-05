package cli

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	appconfig "wingman.com/chopstick/internal/config"
	"wingman.com/chopstick/internal/edgar/events"
	"wingman.com/chopstick/internal/edgar/sec"
	"wingman.com/chopstick/internal/ingest/forex"
	"wingman.com/chopstick/internal/ingest/prices"
	operator "wingman.com/chopstick/internal/operator"
	"wingman.com/chopstick/internal/platform/appdata"
	"wingman.com/chopstick/internal/platform/transport"
)

const defaultUserAgent = "wingman paul@wingmen.io"

type commandRuntime struct {
	Client  *http.Client
	Logger  *slog.Logger
	Verbose bool
}

type commandDefaults struct {
	FromYear       int
	Set            string
	NATSURL        string
	UserAgent      string
	BaseURL        string
	CommandAddress string
	HTTPAddress    string
}

func commandDefaultsFromEnvironment() (commandDefaults, error) {
	fromYear := sec.EarliestPipelineYear

	if value := strings.TrimSpace(os.Getenv("EDGAR_FROM_YEAR")); value != "" {
		parsed, err := strconv.Atoi(value)
		if err != nil {
			return commandDefaults{}, fmt.Errorf(
				"EDGAR_FROM_YEAR must be an integer: %w", err)
		}

		fromYear = parsed
	}

	return commandDefaults{
		FromYear:       fromYear,
		Set:            environmentValue("EDGAR_SET", ""),
		NATSURL:        environmentValue("EDGAR_NATS_URL", events.DefaultURL),
		UserAgent:      environmentValue("EDGAR_USER_AGENT", defaultUserAgent),
		BaseURL:        environmentValue("EDGAR_BASE_URL", ""),
		CommandAddress: environmentValue("CHOP_COMMAND_ADDRESS", transport.DefaultAddress),
		HTTPAddress:    webAddressFromEnvironment(),
	}, nil
}

func (d commandDefaults) vars(version string) map[string]string {
	return map[string]string{
		"version":          version,
		"from_year":        strconv.Itoa(d.FromYear),
		"set":              d.Set,
		"nats_url":         d.NATSURL,
		"user_agent":       d.UserAgent,
		"base_url":         d.BaseURL,
		"command_address":  d.CommandAddress,
		"http_address":     d.HTTPAddress,
		"polling_db":       appdata.Path("polling.db"),
		"news_db":          appdata.Path("feed.db"),
		"analysis_db":      appdata.Path("analysis.db"),
		"ownership_db":     appdata.Path("ownership.db"),
		"market_db":        appdata.Path("market.db"),
		"forex_db":         appdata.Path("forex.db"),
		"forex_cache_dir":  appdata.Path("cache", "forex", "ecb"),
		"market_batch_dir": appdata.Path("market", "yahoo", "batches"),
		"market_manifest":  prices.DefaultManifest,
		"master":           appdata.Path("cache", "indexes", "master.tsv"),
		"indexes_dir":      appdata.Path("cache", "indexes", "quarterly"),
		"index_zips":       appdata.Path("cache", "index-zips"),
		"filings_dir":      appdata.Path("cache", "filings"),
		"parsed_dir":       appdata.Path("parsed"),
		"artifacts_dir":    appdata.Path("tmp", "artifacts"),
		"coverage_output": appdata.Path(
			"validation", "coverage-report.json"),
	}
}

func parseCalendarDate(name, value string) (time.Time, error) {
	parsed, err := time.Parse(time.DateOnly, strings.TrimSpace(value))
	if err != nil {
		return time.Time{}, fmt.Errorf("invalid %s date %q: %w", name, value, err)
	}

	return parsed, nil
}

func environmentValue(name, fallback string) string {
	if value := strings.TrimSpace(os.Getenv(name)); value != "" {
		return value
	}

	return fallback
}

func webAddressFromEnvironment() string {
	for _, name := range []string{
		"EDGAR_HTTP_ADDRESS", "EDGAR_FILINGS_ADDRESS", "EDGAR_NEWS_ADDRESS",
	} {
		if value := strings.TrimSpace(os.Getenv(name)); value != "" {
			return value
		}
	}

	return "127.0.0.1:8083"
}

func (c *backfillCLI) Run(ctx context.Context, runtime *commandRuntime) error {
	if strings.TrimSpace(c.Set) == "" {
		return errors.New("--set is required")
	}

	if err := validatePipelineYear(c.FromYear); err != nil {
		return err
	}

	return operator.Backfill(ctx, operator.BackfillConfig{
		SetName: c.Set, FromYear: c.FromYear, NATSURL: c.NATSURL,
	}, runtime.Logger)
}

func (c *rebuildEdgarCLI) Run(ctx context.Context, runtime *commandRuntime) error {
	if !c.Confirm {
		return errors.New("--confirm is required")
	}

	if strings.TrimSpace(c.Set) == "" {
		return errors.New("--set is required")
	}

	if err := validatePipelineYear(c.FromYear); err != nil {
		return err
	}

	return operator.Rebuild(ctx, operator.RebuildConfig{
		SetName: c.Set, FromYear: c.FromYear, NATSURL: c.NATSURL,
	}, runtime.Logger)
}

func validatePipelineYear(year int) error {
	if year < sec.EarliestPipelineYear {
		return fmt.Errorf("--from-year must be %d or later",
			sec.EarliestPipelineYear)
	}

	return nil
}

func (c *indexRefreshCLI) Run(ctx context.Context, runtime *commandRuntime) error {
	if err := validatePipelineYear(c.FromYear); err != nil {
		return err
	}

	return operator.DownloadIndex(ctx, runtime.Client, sec.Config{
		Directory:     appdata.Path("cache", "indexes", "quarterly"),
		ZipDirectory:  appdata.Path("cache", "index-zips"),
		MasterPath:    appdata.Path("cache", "indexes", "master.tsv"),
		SinceYear:     c.FromYear,
		UserAgent:     environmentValue("EDGAR_USER_AGENT", defaultUserAgent),
		RefreshLatest: c.Latest, Stitch: true,
		BaseURL: environmentValue("EDGAR_BASE_URL", ""), Noop: c.Noop,
	})
}

func (c *indexImportCLI) Run(ctx context.Context) error {
	file := c.File
	if file != "" {
		absolute, err := filepath.Abs(file)
		if err != nil {
			return fmt.Errorf("resolve index file: %w", err)
		}

		file = absolute
	}

	return operator.SubmitIndexImport(ctx, operator.IndexImportConfig{
		Address: c.CommandAddress, File: file, Latest: c.Latest,
		Year: c.Year, FromYear: c.FromYear, ToYear: c.ToYear,
		DryRun: c.DryRun,
	})
}

func (c *indexStatusCLI) Run(ctx context.Context) error {
	return operator.PrintIndexStatus(ctx, operator.IndexStatusConfig{
		Address: c.CommandAddress,
	})
}

func (s selectionCLI) filter() (sec.IndexFilter, error) {
	return operator.BuildFilter(s.CIK, s.Set, s.FormTypes, s.Year,
		s.FromYear, s.ToYear)
}

func (c *filingsCLI) Run(ctx context.Context, runtime *commandRuntime) error {
	filter, err := c.filter()
	if err != nil {
		return err
	}

	userAgent := environmentValue("EDGAR_USER_AGENT", defaultUserAgent)
	if strings.TrimSpace(userAgent) == "" {
		return errors.New("EDGAR_USER_AGENT cannot be empty")
	}

	return operator.DownloadFilings(ctx, runtime.Client,
		operator.DownloadFilingsConfig{
			MasterPath: appdata.Path("cache", "indexes", "master.tsv"),
			AnalysisDB: c.AnalysisDB,
			Download: sec.FilingDownloadConfig{
				Directory: appdata.Path("cache", "filings"),
				UserAgent: userAgent,
				BaseURL:   environmentValue("EDGAR_BASE_URL", ""),
				Noop:      c.Noop,
			},
			Filter: filter, SetName: c.Set, Reprocess: c.Reprocess,
		})
}

func (c *parseCLI) Run(ctx context.Context) error {
	if len(c.Files) > 0 && c.hasSelection() {
		return errors.New("--file cannot be combined with filing filters")
	}

	for _, path := range c.Files {
		if filepath.Ext(path) != ".txt" {
			return errors.New("--file must name a .txt submission")
		}
	}

	filter, err := c.filter()
	if err != nil {
		return err
	}

	return operator.ProcessSubmissions(ctx, operator.ParseConfig{
		Files:      c.Files,
		MasterPath: appdata.Path("cache", "indexes", "master.tsv"),
		AnalysisDB: c.AnalysisDB, Filter: filter,
		Noop: c.Noop, Reprocess: c.Reprocess,
	})
}

func (c *parseCLI) hasSelection() bool {
	return c.CIK != "" || c.Set != "" || len(c.FormTypes) > 0 ||
		c.Year != "" || c.FromYear != 0 || c.ToYear != 0
}

func (c *coverageCLI) Run(ctx context.Context) error {
	filter, err := operator.BuildFilter(c.CIK, c.Set, c.FormTypes, "",
		c.FromYear, c.ToYear)
	if err != nil {
		return err
	}

	return operator.Coverage(ctx, operator.CoverageConfig{
		MasterPath: c.Master, IndexesDir: c.IndexesDir,
		FilingsDir: c.FilingsDir, ParsedDir: c.ParsedDir,
		AnalysisDB: c.AnalysisDB, OutputPath: c.Output,
		Filter: filter, SetName: c.Set,
		FromYear: c.FromYear, ToYear: c.ToYear,
	})
}

func (c *ownershipBackfillCLI) Run(ctx context.Context,
	runtime *commandRuntime,
) error {
	return operator.Ownership(ctx, runtime.Client,
		operator.OwnershipConfig{
			Operation: "backfill", MasterPath: c.Master,
			DatabasePath: c.Database, CacheDir: c.CacheDir,
			UserAgent: environmentValue("EDGAR_USER_AGENT", defaultUserAgent),
			BaseURL:   environmentValue("EDGAR_BASE_URL", ""),
			FormTypes: c.FormTypes, FromYear: c.FromYear,
			ToYear: c.ToYear, Reprocess: c.Reprocess, Noop: c.Noop,
		})
}

func (c *ownershipStatusCLI) Run(ctx context.Context, runtime *commandRuntime) error {
	return operator.Ownership(ctx, runtime.Client,
		operator.OwnershipConfig{
			Operation: "status", DatabasePath: c.Database,
		})
}

func artifactConfig(operation string, options artifactOptions) operator.ArtifactsConfig {
	return operator.ArtifactsConfig{
		Operation: operation, CIK: options.CIK,
		Accession: options.Accession, ParsedDir: options.ParsedDir,
		FilingsDir: options.FilingsDir, ArtifactsDir: options.ArtifactsDir,
	}
}

func (c *artifactListCLI) Run(ctx context.Context) error {
	return operator.Artifacts(ctx,
		artifactConfig("list", c.artifactOptions))
}

func (c *artifactCleanCLI) Run(ctx context.Context) error {
	return operator.Artifacts(ctx,
		artifactConfig("clean", c.artifactOptions))
}

func (c *artifactExtractCLI) Run(ctx context.Context) error {
	cfg := artifactConfig("extract", c.artifactOptions)
	cfg.Types = c.Types
	cfg.Filenames = c.Documents
	cfg.All = c.All

	return operator.Artifacts(ctx, cfg)
}

func (c *artifactServeCLI) Run(ctx context.Context) error {
	cfg := artifactConfig("serve", c.artifactOptions)
	cfg.Address = c.Address

	return operator.Artifacts(ctx, cfg)
}

func (c taxonomyOptions) run(ctx context.Context, operation string,
) error {
	if strings.TrimSpace(c.File) != "" && c.hasSelection() {
		return errors.New("--file cannot be combined with filters")
	}

	if strings.TrimSpace(c.ParsedDir) == "" {
		return errors.New("--parsed-dir cannot be empty")
	}

	filter, err := operator.BuildFilter(c.CIK, c.Set, c.FormTypes,
		c.Year, c.FromYear, c.ToYear)
	if err != nil {
		return err
	}

	return operator.Taxonomy(ctx, operator.TaxonomyConfig{
		Operation: operation, File: c.File, TaxonomyPath: c.Taxonomy,
		ParsedDir: c.ParsedDir, Filter: filter, SetName: c.Set,
		FromYear: c.FromYear, ToYear: c.ToYear,
		Format: c.Format, OutputPath: c.Output,
	})
}

func (c taxonomyOptions) hasSelection() bool {
	return c.CIK != "" || c.Set != "" || len(c.FormTypes) > 0 ||
		c.Year != "" || c.FromYear != 0 || c.ToYear != 0
}

func (c *taxonomyLintCLI) Run(ctx context.Context) error {
	return c.run(ctx, "lint")
}

func (c *taxonomyCoverageCLI) Run(ctx context.Context) error {
	return c.run(ctx, "coverage")
}

func (c *doctorCheckCLI) Run(ctx context.Context, runtime *commandRuntime, doctor *doctorCLI) error {
	config, err := appconfig.ConfigForSet(doctor.Set)
	if err != nil {
		return operator.ConfigurationError(err)
	}

	doctor.applyInfrastructure(&config)

	config.MasterPath = c.Master

	return operator.Doctor(ctx, operator.DoctorConfig{
		Config: config, Verbose: runtime.Verbose, Upstreams: c.Upstream,
	})
}

func (c *doctorRepairCLI) Run(ctx context.Context, doctor *doctorCLI) error {
	config, err := appconfig.ConfigForSet(doctor.Set)
	doctor.applyInfrastructure(&config)

	if err == nil {
		err = config.Validate()
	}

	return operator.RepairDoctor(ctx, os.Stdout, config, doctor.Set != nil, c.DryRun, err)
}

func (c *setupCLI) Run(ctx context.Context) error {
	if c.Register {
		if c.Database != nil {
			return errors.New("--database requires --market or --forex")
		}

		if err := localRegister().Setup(ctx); err != nil {
			return err
		}

		fmt.Println("Securities register is ready.")

		return nil
	}

	if c.Forex {
		if err := forex.Setup(ctx, c.databasePath("forex.db")); err != nil {
			return err
		}

		fmt.Println("Forex database is ready.")

		return nil
	}

	if c.Market {
		if err := prices.Setup(ctx, c.databasePath("market.db"), c.BatchDir); err != nil {
			return err
		}

		fmt.Println("Market database and batch directory are ready.")

		return nil
	}

	if c.Database != nil {
		return errors.New("--database requires --market or --forex")
	}

	config, err := c.config()
	if err != nil {
		return err
	}

	if err := operator.Setup(ctx, config); err != nil {
		return err
	}

	if err := localRegister().Setup(ctx); err != nil {
		return fmt.Errorf("set up securities register: %w", err)
	}

	fmt.Println("Chopstick infrastructure is ready. Start chop-ingest, chop-process, and chop-web.")

	return nil
}

func (c *setupCLI) databasePath(name string) string {
	if c.Database != nil {
		return *c.Database
	}

	return appdata.Path(name)
}

func (options infrastructureOptions) config() (appconfig.Config, error) {
	config, err := appconfig.ConfigFromEnvironment()
	if err != nil {
		return appconfig.Config{}, operator.ConfigurationError(err)
	}

	options.applyInfrastructure(&config)

	return config, nil
}

func (options infrastructureOptions) applyInfrastructure(config *appconfig.Config) {
	config.NATSURL = options.NATSURL
	config.PollingDB = options.PollingDB
	config.NewsDB = options.NewsDB
	config.AnalysisDB = options.AnalysisDB
	config.OwnershipDB = options.OwnershipDB
	config.FilingsDirectory = options.FilingsDir
	config.ParsedDirectory = options.ParsedDir
}

func (c *statusCLI) Run(ctx context.Context) error {
	return operator.PrintStatus(ctx, operator.StatusConfig{
		Address: c.CommandAddress,
	})
}

func (c *failuresListCLI) Run(ctx context.Context) error {
	return operator.PrintFailures(ctx, operator.FailureListConfig{
		Address: c.CommandAddress, Stage: c.Stage, Limit: c.Limit,
	})
}

func (c *failuresRetryCLI) Run(ctx context.Context) error {
	return operator.RetryFailureStage(ctx, operator.FailureRetryConfig{
		Address: c.CommandAddress, Stage: c.Stage,
	})
}
