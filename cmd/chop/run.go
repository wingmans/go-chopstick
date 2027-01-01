package main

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
	"wingmans/chopstick/cmd/internal/startup"
	"wingmans/chopstick/internal/edgar/ownership"
	"wingmans/chopstick/internal/edgar/sec"
	"wingmans/chopstick/internal/ingest/prices"
	"wingmans/chopstick/internal/platform/appdata"
	"wingmans/chopstick/internal/platform/outbound"

	appconfig "wingmans/chopstick/internal/config"
	operator "wingmans/chopstick/internal/operator"
)

type commandRuntime struct {
	commandDefaults

	Logger   *slog.Logger
	LogLevel string
	Verbose  bool
}

type commandDefaults struct {
	Env     startup.Environment
	DataDir appdata.Dir

	FromYear       string
	Set            string
	NATSURL        string
	UserAgent      string
	BaseURL        string
	CommandAddress string
	HTTPAddress    string
}

func (d commandDefaults) client(timeout time.Duration) (*http.Client, error) {
	gateway, err := d.Env.Gateway(d.DataDir)
	if err != nil {
		return nil, err
	}

	return outbound.NewClient(gateway, timeout), nil
}

func (d commandDefaults) secClient() (*http.Client, error) {
	return d.client(30 * time.Second)
}

func commandDefaultsFromEnvironment(env startup.Environment) commandDefaults {
	cfg := appconfig.Defaults(env.DataDir())

	return commandDefaults{
		Env: env, DataDir: cfg.DataDir,
		FromYear:       env.Value("CHOP_EDGAR_FROM_YEAR", strconv.Itoa(cfg.FromYear)),
		Set:            env.Value("CHOP_EDGAR_SET", cfg.SetName),
		NATSURL:        env.Value("CHOP_NATS_URL", cfg.NATSURL),
		UserAgent:      env.Value("CHOP_SEC_USER_AGENT", cfg.UserAgent),
		BaseURL:        env.Value("CHOP_SEC_BASE_URL", cfg.BaseURL),
		CommandAddress: env.Value("CHOP_INGEST_COMMAND_ADDRESS", cfg.CommandAddress),
		HTTPAddress:    env.Value("CHOP_WEB_ADDRESS", cfg.HTTPAddress),
	}
}

func (d commandDefaults) vars(version string) map[string]string {
	cfg := appconfig.Defaults(d.DataDir)
	interval := cfg.Interval.String()

	if cfg.Interval%time.Minute == 0 {
		interval = fmt.Sprintf("%dm", cfg.Interval/time.Minute)
	}

	return map[string]string{
		"version":            version,
		"from_year":          d.FromYear,
		"max_attempts":       strconv.Itoa(cfg.MaxAttempts),
		"interval":           interval,
		"set":                d.Set,
		"nats_url":           d.NATSURL,
		"user_agent":         d.UserAgent,
		"base_url":           d.BaseURL,
		"command_address":    d.CommandAddress,
		"http_address":       d.HTTPAddress,
		"polling_db":         cfg.PollingDB,
		"analysis_db":        cfg.AnalysisDB,
		"ownership_db":       cfg.OwnershipDB,
		"price_max_symbols":  strconv.Itoa(prices.DefaultMaxSymbols),
		"price_sync_timeout": prices.DefaultSyncTimeout.String(),
		"market_db":          d.DataDir.Path("market.db"),
		"forex_db":           d.DataDir.Path("forex.db"),
		"forex_cache_dir":    d.DataDir.Path("cache", "forex", "ecb"),
		"market_batch_dir":   d.DataDir.Path("market", "yahoo", "batches"),
		"market_manifest":    prices.DefaultManifest,
		"master":             cfg.MasterPath,
		"indexes_dir":        cfg.IndexDirectory,
		"index_zips":         cfg.IndexZipDirectory,
		"filings_dir":        cfg.FilingsDirectory,
		"parsed_dir":         cfg.ParsedDirectory,
		"artifacts_dir":      d.DataDir.Path("tmp", "artifacts"),
		"coverage_output": d.DataDir.Path(
			"validation", "coverage-report.json"),
	}
}

func (d commandDefaults) ownershipFrom(flag *string) (time.Time, error) {
	name := "CHOP_OWNERSHIP_FROM_DATE"
	raw := d.Env.Value(name, "")

	if flag != nil {
		name, raw = "--from-date", *flag
	} else if raw == "" {
		return time.Time{}, nil
	}

	date, err := parseCalendarDate(name, raw)
	if err != nil {
		return time.Time{}, err
	}

	if date.Year() < sec.EarliestPipelineYear || date.After(time.Now().UTC()) {
		return time.Time{}, fmt.Errorf("ownership start must be between %d-01-01 and today", sec.EarliestPipelineYear)
	}

	return date, nil
}

func parseCalendarDate(name, value string) (time.Time, error) {
	parsed, err := time.Parse(time.DateOnly, strings.TrimSpace(value))
	if err != nil {
		return time.Time{}, fmt.Errorf("invalid %s date %q: %w", name, value, err)
	}

	return parsed, nil
}

func (c *indexRefreshCLI) Run(ctx context.Context, runtime *commandRuntime) error {
	year, err := pipelineYear(c.FromYear)
	if err != nil {
		return err
	}

	var client *http.Client
	if !c.Noop {
		client, err = runtime.secClient()
		if err != nil {
			return err
		}
		defer client.CloseIdleConnections()
	}

	return operator.DownloadIndex(ctx, client, os.Stdout, runtime.Logger, sec.Config{
		Directory:     runtime.DataDir.Path("cache", "indexes", "quarterly"),
		ZipDirectory:  runtime.DataDir.Path("cache", "index-zips"),
		MasterPath:    runtime.DataDir.Path("cache", "indexes", "master.tsv"),
		SinceYear:     year,
		UserAgent:     runtime.UserAgent,
		RefreshLatest: c.Latest, Stitch: true,
		BaseURL: runtime.BaseURL, Noop: c.Noop,
	})
}

func (s selectionCLI) filter(dir appdata.Dir) (sec.IndexFilter, error) {
	return operator.BuildFilter(dir, s.CIK, s.Set, s.FormTypes, s.Year,
		s.FromYear, s.ToYear)
}

func (c *filingsCLI) Run(ctx context.Context, runtime *commandRuntime) error {
	filter, err := c.filter(runtime.DataDir)
	if err != nil {
		return err
	}

	if c.AccessionsFile != nil {
		filter.Accessions, err = readAccessions(*c.AccessionsFile)
		if err != nil {
			return err
		}
	}

	userAgent := runtime.UserAgent
	if strings.TrimSpace(userAgent) == "" {
		return errors.New("CHOP_SEC_USER_AGENT cannot be empty")
	}

	var client *http.Client
	if !c.Noop {
		client, err = runtime.secClient()
		if err != nil {
			return err
		}
		defer client.CloseIdleConnections()
	}

	return operator.DownloadFilings(ctx, client, os.Stdout, runtime.Logger,
		operator.DownloadFilingsConfig{
			DataDir:    runtime.DataDir,
			MasterPath: runtime.DataDir.Path("cache", "indexes", "master.tsv"),
			AnalysisDB: c.AnalysisDB,
			Download: sec.FilingDownloadConfig{
				Directory: runtime.DataDir.Path("cache", "filings"),
				UserAgent: userAgent,
				BaseURL:   runtime.BaseURL,
				Noop:      c.Noop,
			},
			Filter: filter, SetName: c.Set, Reprocess: c.Reprocess,
		})
}

func readAccessions(path string) (map[string]struct{}, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("read --accessions-file: %w", err)
	}

	accessions := make(map[string]struct{})

	for i, line := range strings.Split(string(data), "\n") {
		number := strings.TrimSpace(line)
		if number == "" {
			continue
		}

		if accession, err := ownership.AccessionFromPath(number); err != nil || accession != number {
			return nil, fmt.Errorf("%s:%d: invalid SEC accession %q", path, i+1, number)
		}

		accessions[number] = struct{}{}
	}

	if len(accessions) == 0 {
		return nil, errors.New("--accessions-file contains no accession numbers")
	}

	return accessions, nil
}

func (c *parseCLI) Run(ctx context.Context, runtime *commandRuntime) error {
	if len(c.Files) > 0 && c.hasSelection() {
		return errors.New("--file cannot be combined with filing filters")
	}

	for _, path := range c.Files {
		if filepath.Ext(path) != ".txt" {
			return errors.New("--file must name a .txt submission")
		}
	}

	filter, err := c.filter(runtime.DataDir)
	if err != nil {
		return err
	}

	return operator.ProcessSubmissions(ctx, os.Stdout, runtime.Logger, operator.ParseConfig{
		DataDir:    runtime.DataDir,
		Files:      c.Files,
		MasterPath: runtime.DataDir.Path("cache", "indexes", "master.tsv"),
		AnalysisDB: c.AnalysisDB, Filter: filter,
		Noop: c.Noop, Reprocess: c.Reprocess,
	})
}

func (c *parseCLI) hasSelection() bool {
	return c.CIK != "" || c.Set != "" || len(c.FormTypes) > 0 ||
		c.Year != "" || c.FromYear != 0 || c.ToYear != 0
}

func (c *coverageCLI) Run(ctx context.Context, runtime *commandRuntime) error {
	filter, err := operator.BuildFilter(runtime.DataDir, c.CIK, c.Set, c.FormTypes, "",
		c.FromYear, c.ToYear)
	if err != nil {
		return err
	}

	return operator.Coverage(ctx, os.Stdout, runtime.Logger, operator.CoverageConfig{
		Noop:       c.Noop,
		MasterPath: c.Master, IndexesDir: c.IndexesDir,
		FilingsDir: c.FilingsDir, ParsedDir: c.ParsedDir,
		AnalysisDB: c.AnalysisDB, OutputPath: c.Output,
		Filter: filter, SetName: c.Set,
		FromYear: c.FromYear, ToYear: c.ToYear,
	})
}

func (c *ownershipBackfillCLI) Run(ctx context.Context, runtime *commandRuntime) error {
	var from time.Time

	year := 2022

	if c.FromYear != nil {
		year = *c.FromYear
	} else {
		date, err := runtime.ownershipFrom(c.FromDate)
		if err != nil {
			return err
		}

		if !date.IsZero() {
			from, year = date, date.Year()
		}
	}

	var client *http.Client

	if !c.Noop {
		var err error

		client, err = runtime.secClient()
		if err != nil {
			return err
		}
		defer client.CloseIdleConnections()
	}

	return operator.Ownership(ctx, client, os.Stdout,
		operator.OwnershipConfig{
			Operation: "backfill", MasterPath: c.Master, CIK: c.CIK,
			DatabasePath: c.Database, CacheDir: c.CacheDir,
			UserAgent: runtime.UserAgent,
			BaseURL:   runtime.BaseURL,
			FormTypes: c.FormTypes, FromYear: year, FromDate: from,
			ToYear: c.ToYear, Reprocess: c.Reprocess, Noop: c.Noop,
		})
}

func (c *ownershipReplayCLI) Run(ctx context.Context, runtime *commandRuntime) error {
	return operator.ReplayOwnership(ctx, os.Stdout, runtime.Logger, c.Database, c.CacheDir, c.Noop)
}

func (c *ownershipStatusCLI) Run(ctx context.Context, runtime *commandRuntime) error {
	from, err := runtime.ownershipFrom(c.FromDate)
	if err != nil {
		return err
	}

	cfg := operator.OwnershipConfig{
		Operation: "status", DatabasePath: c.Database, FromDate: from, Verbose: runtime.Verbose,
		MasterPath: runtime.DataDir.Path("cache", "indexes", "master.tsv"),
		CacheDir:   runtime.DataDir.Path("cache", "filings"),
	}

	return operator.Ownership(ctx, nil, os.Stdout, cfg)
}

func artifactConfig(operation string, options artifactOptions) operator.ArtifactsConfig {
	return operator.ArtifactsConfig{
		Operation: operation, CIK: options.CIK,
		Accession: options.Accession, ParsedDir: options.ParsedDir,
		FilingsDir: options.FilingsDir, ArtifactsDir: options.ArtifactsDir,
	}
}

func (c *artifactListCLI) Run(ctx context.Context) error {
	return operator.Artifacts(ctx, os.Stdout,
		artifactConfig("list", c.artifactOptions))
}

func (c *artifactCleanCLI) Run(ctx context.Context) error {
	if !c.Noop && !c.Confirm {
		return errors.New("--confirm is required")
	}

	cfg := artifactConfig("clean", c.artifactOptions)
	cfg.Noop = c.Noop

	return operator.Artifacts(ctx, os.Stdout, cfg)
}

func (c *artifactExtractCLI) Run(ctx context.Context) error {
	cfg := artifactConfig("extract", c.artifactOptions)
	cfg.Noop = c.Noop
	cfg.Types = c.Types
	cfg.Filenames = c.Documents
	cfg.All = c.All

	return operator.Artifacts(ctx, os.Stdout, cfg)
}

func (c *artifactServeCLI) Run(ctx context.Context) error {
	cfg := artifactConfig("serve", c.artifactOptions)
	cfg.Address = c.Address

	return operator.Artifacts(ctx, os.Stdout, cfg)
}

func (c taxonomyOptions) run(ctx context.Context, runtime *commandRuntime, operation string,
) error {
	if strings.TrimSpace(c.File) != "" && c.hasSelection() {
		return errors.New("--file cannot be combined with filters")
	}

	if strings.TrimSpace(c.ParsedDir) == "" {
		return errors.New("--parsed-dir cannot be empty")
	}

	filter, err := operator.BuildFilter(runtime.DataDir, c.CIK, c.Set, c.FormTypes,
		c.Year, c.FromYear, c.ToYear)
	if err != nil {
		return err
	}

	return operator.Taxonomy(ctx, os.Stdout, operator.TaxonomyConfig{
		Operation: operation, File: c.File, TaxonomyPath: c.Taxonomy,
		ParsedDir: c.ParsedDir, Filter: filter, SetName: c.Set,
		FromYear: c.FromYear, ToYear: c.ToYear,
		Format: c.Format, OutputPath: c.Output, Noop: c.Noop,
	})
}

func (c taxonomyOptions) hasSelection() bool {
	return c.CIK != "" || c.Set != "" || len(c.FormTypes) > 0 ||
		c.Year != "" || c.FromYear != 0 || c.ToYear != 0
}

func (c *taxonomyLintCLI) Run(ctx context.Context, runtime *commandRuntime) error {
	return c.run(ctx, runtime, "lint")
}

func (c *taxonomyCoverageCLI) Run(ctx context.Context, runtime *commandRuntime) error {
	return c.run(ctx, runtime, "coverage")
}
