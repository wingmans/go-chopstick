// Command chop-web serves the local Chopstick views.
package main

import (
	"context"
	"errors"
	"fmt"
	"os"
	"os/signal"
	"strings"
	"syscall"
	"wingmans/chopstick/cmd/internal/startup"
	"wingmans/chopstick/internal/platform/buildinfo"
	"wingmans/chopstick/internal/platform/ctxlog"
	"wingmans/chopstick/internal/platform/envfile"
	"wingmans/chopstick/internal/web"

	"github.com/alecthomas/kong"
)

type cli struct {
	Version        kong.VersionFlag `help:"Print version."                           short:"v"`
	Verbose        bool             `help:"Enable debug logging."`
	Log            *string          `enum:"critical,error,warn,info,debug,trace,off" help:"Log level."`
	Address        string           `default:"${address}"                            help:"HTTP listen address."`
	CommandAddress string           `default:"${command_address}"                    help:"Ingest command address for on-demand downloads."`
	PollingDB      string           `default:"${polling_db}"                         help:"Polling database."`
	AnalysisDB     string           `default:"${analysis_db}"                        help:"Analysis database."`
	OwnershipDB    string           `default:"${ownership_db}"                       help:"Ownership database."`
	ParsedDir      string           `default:"${parsed_dir}"                         help:"Parsed filing directory."`
}

func main() {
	os.Exit(run(os.Args[1:]))
}

func run(args []string) int {
	if err := envfile.Load(".env"); err != nil {
		fmt.Fprintln(os.Stderr, err)

		return 1
	}

	var model cli

	parser, err := newParser(&model)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)

		return 1
	}

	exitCode := -1
	parser.Exit = func(code int) { exitCode = code }
	_, err = parser.Parse(startup.ServiceArgs(args))

	if exitCode >= 0 {
		return exitCode
	}

	if err != nil {
		fmt.Fprintln(os.Stderr, err)

		return 1
	}

	logger := ctxlog.New(os.Stdout, startup.LogLevel(model.Log, model.Verbose))

	ctx, stop := signal.NotifyContext(ctxlog.WithLogger(context.Background(), logger), os.Interrupt, syscall.SIGTERM)
	defer stop()

	if err := web.Run(ctx, model.config(), logger); err != nil && !errors.Is(err, context.Canceled) {
		fmt.Fprintln(os.Stderr, err)

		return 1
	}

	return 0
}

func newParser(model *cli) (*kong.Kong, error) {
	cfg := web.Defaults()

	return kong.New(model, kong.Name("chop-web"), kong.Description("Serve local Chopstick views."),
		kong.Vars{
			"version":         buildinfo.Version,
			"address":         value(cfg.HTTPAddress, "EDGAR_HTTP_ADDRESS", "EDGAR_FILINGS_ADDRESS", "EDGAR_NEWS_ADDRESS"),
			"command_address": value(cfg.CommandAddress, "CHOP_COMMAND_ADDRESS"),
			"polling_db":      cfg.PollingDB, "analysis_db": cfg.AnalysisDB,
			"ownership_db": cfg.OwnershipDB, "parsed_dir": cfg.ParsedDirectory,
		})
}

func (c cli) config() web.Config {
	return web.Config{
		HTTPAddress: c.Address, CommandAddress: c.CommandAddress,
		PollingDB: c.PollingDB, AnalysisDB: c.AnalysisDB, OwnershipDB: c.OwnershipDB,
		ParsedDirectory: c.ParsedDir, SetName: value("", "EDGAR_SET"),
	}
}

func value(fallback string, names ...string) string {
	for _, name := range names {
		if setting := strings.TrimSpace(os.Getenv(name)); setting != "" {
			return setting
		}
	}

	return fallback
}
