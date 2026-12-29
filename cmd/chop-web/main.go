// Command chop-web serves the local Chopstick views.
package main

import (
	"context"
	"fmt"
	"os"
	"os/signal"
	"syscall"
	"wingmans/chopstick/cmd/internal/startup"
	"wingmans/chopstick/cmd/internal/viewer"
	"wingmans/chopstick/internal/platform/buildinfo"
	"wingmans/chopstick/internal/platform/ctxlog"
	"wingmans/chopstick/internal/web"

	"github.com/alecthomas/kong"
)

type cli struct {
	Version        kong.VersionFlag `help:"Print version"                            short:"v"`
	Verbose        bool             `help:"Enable debug logging"`
	Log            *string          `enum:"critical,error,warn,info,debug,trace,off" help:"Log level"`
	Address        string           `default:"${address}"                            help:"HTTP listen address"`
	CommandAddress string           `default:"${command_address}"                    help:"Ingest command address for on-demand downloads"`
	PollingDB      string           `default:"${polling_db}"                         help:"Polling database"`
	AnalysisDB     string           `default:"${analysis_db}"                        help:"Analysis database"`
	OwnershipDB    string           `default:"${ownership_db}"                       help:"Ownership database"`
	ParsedDir      string           `default:"${parsed_dir}"                         help:"Parsed filing directory"`
}

func main() {
	os.Exit(run(os.Args[1:]))
}

func run(args []string) int {
	env, err := startup.Load(".env")
	if err != nil {
		fmt.Fprintln(os.Stderr, err)

		return 1
	}

	var model cli

	parser, err := newParser(&model, env)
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

	level, err := env.LogLevel(model.Log, model.Verbose)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)

		return 1
	}

	logger := ctxlog.New(os.Stdout, level)

	ctx, stop := signal.NotifyContext(ctxlog.WithLogger(context.Background(), logger), os.Interrupt, syscall.SIGTERM)
	defer stop()

	return serveExitCode(viewer.Serve(ctx, model.config(env), logger))
}

func serveExitCode(err error) int {
	if err != nil && !startup.CancellationOnly(err) {
		fmt.Fprintln(os.Stderr, err)

		return 1
	}

	return 0
}

func newParser(model *cli, env startup.Environment) (*kong.Kong, error) {
	cfg := web.Defaults(env.DataDir())

	return kong.New(model, kong.Name("chop-web"), kong.Description("Serve local Chopstick views."),
		kong.Vars{
			"version":         buildinfo.Version,
			"address":         env.Value("CHOP_WEB_ADDRESS", cfg.HTTPAddress),
			"command_address": env.Value("CHOP_INGEST_COMMAND_ADDRESS", cfg.CommandAddress),
			"polling_db":      cfg.PollingDB, "analysis_db": cfg.AnalysisDB,
			"ownership_db": cfg.OwnershipDB, "parsed_dir": cfg.ParsedDirectory,
		})
}

func (c cli) config(env startup.Environment) web.Config {
	return web.Config{
		DataDir:     env.DataDir(),
		HTTPAddress: c.Address, CommandAddress: c.CommandAddress,
		PollingDB: c.PollingDB, AnalysisDB: c.AnalysisDB, OwnershipDB: c.OwnershipDB,
		ParsedDirectory: c.ParsedDir, SetName: env.Value("CHOP_EDGAR_SET", ""),
	}
}
