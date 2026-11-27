// Command chop manages the local Chop application and its data.
package main

import (
	"context"
	"errors"
	"fmt"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/alecthomas/kong"

	"wingman.com/chopstick/internal/chopstick"
	operator "wingman.com/chopstick/internal/chopstick/operator"
	"wingman.com/chopstick/internal/platform/buildinfo"
	"wingman.com/chopstick/internal/platform/ctxlog"
	"wingman.com/chopstick/internal/platform/envfile"
	"wingman.com/chopstick/internal/platform/outbound"
	"wingman.com/chopstick/internal/platform/xerr"
)

func main() {
	os.Exit(runMain(os.Args[1:]))
}

func runMain(args []string) int {
	if err := envfile.Load(".env"); err != nil {
		fmt.Fprintln(os.Stderr, err)

		return 1
	}

	defaults, err := commandDefaultsFromEnvironment()
	if err != nil {
		fmt.Fprintln(os.Stderr, chopstick.ConfigurationError(err))

		return 1
	}

	var model cli

	parser, err := newParser(&model, defaults)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)

		return 1
	}

	args = commandArgs(args)

	parsed, err := parser.Parse(args)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)

		return 1
	}

	if model.Verbose {
		level := "debug"
		model.Log = &level
	}

	if model.Log != nil {
		if err := os.Setenv("LOG_LEVEL", *model.Log); err != nil {
			fmt.Fprintln(os.Stderr, err)

			return 1
		}
	}

	var loggerOptions []ctxlog.Option
	if parsed.Command() == "forex export" {
		loggerOptions = append(loggerOptions, ctxlog.WithOutput(os.Stderr))
	}

	logger := ctxlog.New(loggerOptions...)
	ctx := ctxlog.WithLogger(context.Background(), logger)

	ctx, stop := signal.NotifyContext(ctx, os.Interrupt, syscall.SIGTERM)
	defer stop()

	runtime := &commandRuntime{
		Client:  outbound.NewClient(30 * time.Second),
		Logger:  logger,
		Verbose: model.Verbose,
	}

	started := time.Now()

	if err := runCommand(parsed, ctx, runtime); err != nil {
		if preflight, ok := errors.AsType[*xerr.PreflightError](err); ok {
			fmt.Fprintln(os.Stderr, preflight)

			return 1
		}

		err = operator.ClassifyError(ctx, err)
		if errors.Is(err, context.Canceled) {
			logger.Info("shutdown requested")

			return 0
		}

		logger.Error("command failed", "error", err)

		return 1
	}

	logger.Debug("finished Chop command", "command", parsed.Command(),
		"duration_ms", time.Since(started).Milliseconds())

	return 0
}

func runCommand(parsed *kong.Context, ctx context.Context,
	runtime *commandRuntime,
) error {
	parsed.BindTo(ctx, (*context.Context)(nil))

	return parsed.Run(runtime)
}

func commandArgs(args []string) []string {
	if len(args) == 0 {
		return []string{"--help"}
	}

	if args[0] == "forex" && (len(args) == 1 || len(args) == 2 && args[1] == "-?") {
		return []string{"forex", "--help"}
	}

	return args
}

func newParser(model *cli, defaults commandDefaults) (*kong.Kong, error) {
	return kong.New(model,
		kong.Name("chop"),
		kong.Description("Operate the local Chop application and its data."),
		kong.Writers(os.Stdout, os.Stderr),
		kong.Vars(defaults.vars(buildinfo.Version)),
		kong.Groups{
			"operations": "Operations",
			"data":       "EDGAR data",
			"market":     "Market data",
			"diag":       "Troubleshooting",
		},
		kong.ConfigureHelp(kong.HelpOptions{
			Compact: true, Summary: true, NoExpandSubcommands: true,
			WrapUpperBound: 100,
		}),
	)
}
