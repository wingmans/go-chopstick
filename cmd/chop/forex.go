package main

import (
	"context"
	"fmt"
	"io"
	"os"
	"strings"
	"time"
	"wingmans/chopstick/cmd/internal/startup"
	"wingmans/chopstick/internal/ingest/forex"
	"wingmans/chopstick/internal/operator"
	"wingmans/chopstick/internal/platform/xerr"
)

type forexCLI struct {
	Status    forexStatusCLI    `cmd:"" help:"List stored currency pairs, date ranges, and possible gaps"`
	Sync      forexSyncCLI      `cmd:"" help:"Synchronize stored ECB pairs or a selected pair"`
	Reprocess forexReprocessCLI `cmd:"" help:"Import retained ECB XML offline"`
	Export    forexExportCLI    `cmd:"" help:"Export ECB rates as text, JSON, or CSV"`
}

type forexOptions struct {
	Database string `default:"${forex_db}" help:"Forex SQLite database" placeholder:"path"`

	Currency      string `help:"Currency code, such as USD"     placeholder:"code"`
	CurrencyDenom string `help:"Denomination code, such as EUR" placeholder:"code"`

	From *string `help:"First date to check or sync" placeholder:"YYYY-MM-DD"`
	To   *string `help:"Last date to check or sync"  placeholder:"YYYY-MM-DD"`
}

type forexStatusCLI struct {
	forexOptions `embed:""`
}

type forexSyncCLI struct {
	forexCacheOptions `embed:""`
}

type forexReprocessCLI struct {
	forexCacheOptions `embed:""`
}

type forexExportCLI struct {
	Noop          bool    `help:"Show the selected ECB series without requesting data"`
	Currency      *string `help:"Currency code, such as USD"        placeholder:"code"          short:"c"`
	CurrencyDenom *string `help:"Denomination code, such as EUR"    placeholder:"code"          short:"n"`
	From          *string `aliases:"start,d"                        help:"First date to export" placeholder:"YYYY-MM-DD" short:"s"`
	To            *string `aliases:"end"                            help:"Last date to export"  placeholder:"YYYY-MM-DD" short:"e"`
	Output        *string `help:"Output format: text, json, or csv" placeholder:"format"        short:"o"`
}

type forexCacheOptions struct {
	Noop         bool `short:"n" help:"Show selected currency pairs without storing observations"`
	forexOptions `embed:""`

	CacheDir string `default:"${forex_cache_dir}" help:"Retained ECB XML directory" placeholder:"path"`
}

func (c *forexStatusCLI) Run(ctx context.Context, runtime *commandRuntime) error {
	return c.printStatus(ctx, os.Stdout, time.Now(), runtime.Verbose)
}

func (c *forexStatusCLI) printStatus(ctx context.Context, out io.Writer, now time.Time, verbose bool) error {
	return operator.ForexStatus(ctx, out, c.Database, c.filter(), now, verbose)
}

func (c *forexSyncCLI) Run(ctx context.Context, runtime *commandRuntime) error {
	filter := c.filter()
	filter.StartPeriod = flagEnvOrDefault(runtime.Env, c.From, "CHOP_FOREX_START_PERIOD", "")
	filter.EndPeriod = flagEnvOrDefault(runtime.Env, c.To, "CHOP_FOREX_END_PERIOD", "")

	if c.Noop {
		filter.Noop = true

		return operator.ForexSync(ctx, nil, os.Stdout, c.Database, c.CacheDir, filter, runtime.Verbose)
	}

	client, err := runtime.client(forex.RequestTimeout)
	if err != nil {
		return err
	}
	defer client.CloseIdleConnections()

	return operator.ForexSync(ctx, client, os.Stdout, c.Database, c.CacheDir, filter, runtime.Verbose)
}

func (c *forexReprocessCLI) Run(ctx context.Context) error {
	filter := c.filter()
	filter.Noop = c.Noop

	return operator.ForexReprocess(ctx, os.Stdout, c.Database, c.CacheDir, filter)
}

func (c *forexExportCLI) Run(ctx context.Context, runtime *commandRuntime) error {
	config := c.config(runtime.Env, time.Now())
	if err := config.Validate(); err != nil {
		return xerr.Wrap(xerr.InvalidInput, "INVALID_FOREX_EXPORT", err.Error(), err)
	}

	if c.Noop {
		_, err := fmt.Printf("Would export 1 ECB series (%s/%s from %s through %s)\n",
			config.Currency, config.CurrencyDenom, config.StartPeriod, config.EndPeriod)

		return err
	}

	client, err := runtime.client(forex.RequestTimeout)
	if err != nil {
		return err
	}
	defer client.CloseIdleConnections()

	runtime.Logger.DebugContext(ctx, "exporting ECB rates", "currency", config.Currency,
		"denomination", config.CurrencyDenom, "from", config.StartPeriod, "through", config.EndPeriod)

	return forex.Export(ctx, client, config, os.Stdout)
}

func (c *forexExportCLI) config(env startup.Environment, now time.Time) forex.Config {
	defaults := forex.ExportDefaults(now)

	return forex.Config{
		Currency:      strings.ToUpper(flagEnvOrDefault(env, c.Currency, "CHOP_FOREX_CURRENCY", defaults.Currency)),
		CurrencyDenom: strings.ToUpper(flagEnvOrDefault(env, c.CurrencyDenom, "CHOP_FOREX_CURRENCY_DENOM", defaults.CurrencyDenom)),
		StartPeriod:   flagEnvOrDefault(env, c.From, "CHOP_FOREX_START_PERIOD", defaults.StartPeriod),
		EndPeriod:     flagEnvOrDefault(env, c.To, "CHOP_FOREX_END_PERIOD", defaults.EndPeriod),
		Output:        strings.ToLower(flagEnvOrDefault(env, c.Output, "CHOP_FOREX_OUTPUT", defaults.Output)),
	}
}

func flagEnvOrDefault(settings startup.Environment, flag *string, env, fallback string) string {
	if flag != nil {
		return strings.TrimSpace(*flag)
	}

	return settings.Value(env, fallback)
}

func valueOrEmpty(value *string) string {
	if value == nil {
		return ""
	}

	return *value
}

func (o forexOptions) filter() forex.Config {
	return forex.Config{
		Currency: o.Currency, CurrencyDenom: o.CurrencyDenom,
		StartPeriod: valueOrEmpty(o.From), EndPeriod: valueOrEmpty(o.To), Output: "text",
	}
}
