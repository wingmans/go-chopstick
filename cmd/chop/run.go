package main

import (
	"fmt"
	"log/slog"
	"net/http"
	"strconv"
	"strings"
	"time"
	"wingmans/chopstick/cmd/internal/startup"
	"wingmans/chopstick/internal/edgar/sec"
	"wingmans/chopstick/internal/ingest/prices"
	"wingmans/chopstick/internal/platform/appdata"
	"wingmans/chopstick/internal/platform/outbound"

	appconfig "wingmans/chopstick/internal/config"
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
		"polling_db":         cfg.PollingDB,
		"analysis_db":        cfg.AnalysisDB,
		"ownership_db":       cfg.OwnershipDB,
		"price_max_symbols":  strconv.Itoa(prices.DefaultMaxSymbols),
		"price_sync_timeout": prices.DefaultSyncTimeout.String(),
		"market_db":          d.DataDir.Path("market.db"),
		"forex_db":           d.DataDir.Path("forex.db"),
		"forex_cache_dir":    d.DataDir.Path("cache", "forex", "ecb"),
		"market_batch_dir":   d.DataDir.Path("market", "yahoo", "batches"),
		"master":             cfg.MasterPath,
		"indexes_dir":        cfg.IndexDirectory,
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
