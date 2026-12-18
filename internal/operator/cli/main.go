// Package cli handles command-line parsing and execution for chop.
package cli

import (
	"context"
	"errors"
	"fmt"
	"os"
	"os/signal"
	"syscall"
	"time"
	"wingmans/chopstick/internal/operator/internal/maintenance"
	"wingmans/chopstick/internal/platform/buildinfo"
	"wingmans/chopstick/internal/platform/ctxlog"
	"wingmans/chopstick/internal/platform/envfile"
	"wingmans/chopstick/internal/platform/outbound"
	"wingmans/chopstick/internal/platform/xerr"

	"github.com/alecthomas/kong"

	operator "wingmans/chopstick/internal/operator"
)

// Run executes the operator CLI and returns its exit code.
func Run(args []string) int {
	if err := envfile.Load(".env"); err != nil {
		fmt.Fprintln(os.Stderr, err)

		return 1
	}

	defaults, err := commandDefaultsFromEnvironment()
	if err != nil {
		fmt.Fprintln(os.Stderr, maintenance.ConfigurationError(err))

		return 1
	}

	var model cli

	parser, err := newParser(&model, defaults)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)

		return 1
	}

	args = argsWithDefaultHelp(args)

	parsed, err := parser.Parse(args)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)

		return 1
	}

	if model.Log != nil {
		if err := os.Setenv("LOG_LEVEL", *model.Log); err != nil {
			fmt.Fprintln(os.Stderr, err)

			return 1
		}
	}

	logger := ctxlog.New(ctxlog.WithOutput(os.Stderr))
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

		if classified := operator.ClassifyError(ctx, err); errors.Is(classified, context.Canceled) {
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

func argsWithDefaultHelp(args []string) []string {
	if len(args) == 0 {
		return []string{"--help"}
	}

	if (args[0] == "forex" || args[0] == "constituents") && (len(args) == 1 || len(args) == 2 && args[1] == "-?") {
		return []string{args[0], "--help"}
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
