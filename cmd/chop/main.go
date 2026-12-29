// Command chop runs operator commands and independent foreground workers.
package main

import (
	"context"
	"errors"
	"fmt"
	"os"
	"os/signal"
	"syscall"
	"time"
	"wingmans/chopstick/cmd/internal/startup"
	"wingmans/chopstick/internal/platform/buildinfo"
	"wingmans/chopstick/internal/platform/ctxlog"
	"wingmans/chopstick/internal/platform/xerr"

	"github.com/alecthomas/kong"

	operator "wingmans/chopstick/internal/operator"
)

func main() {
	os.Exit(Run(os.Args[1:]))
}

// Run executes a single command and returns its exit code.
func Run(args []string) int {
	env, err := startup.Load(".env")
	if err != nil {
		fmt.Fprintln(os.Stderr, err)

		return 1
	}

	var model cli

	defaults := commandDefaultsFromEnvironment(env)

	parser, err := newParser(&model, defaults)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)

		return 1
	}

	exitCode := -1
	parser.Exit = func(code int) { exitCode = code }

	parsed, err := parser.Parse(argsWithDefaultHelp(args))

	if exitCode >= 0 {
		return exitCode
	}

	if err != nil {
		fmt.Fprintln(os.Stderr, err)

		return 1
	}

	worker := parsed.Command() == "ingest run" || parsed.Command() == "process run"

	output := os.Stderr
	if worker {
		output = os.Stdout
	}

	level, err := env.LogLevel(model.Log, worker && model.Verbose)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)

		return 1
	}

	logger := ctxlog.New(output, level)
	ctx := ctxlog.WithLogger(context.Background(), logger)

	ctx, stop := signal.NotifyContext(ctx, os.Interrupt, syscall.SIGTERM)
	defer stop()

	runtime := &commandRuntime{
		commandDefaults: defaults,
		Logger:          logger,
		LogLevel:        level,
		Verbose:         model.Verbose,
	}

	started := time.Now()

	if err := runCommand(parsed, ctx, runtime); err != nil {
		if preflight, ok := errors.AsType[*xerr.PreflightError](err); ok {
			fmt.Fprintln(os.Stderr, preflight)

			return 1
		}

		if classified := operator.ClassifyError(ctx, err); cancellationOnly(classified) {
			logger.Info("shutdown requested")

			return 0
		}

		if worker {
			logger.Error("command failed", "error", err)
		} else {
			fmt.Fprintln(os.Stderr, err)
		}

		return 1
	}

	logger.Debug("finished Chop command", "command", parsed.Command(),
		"duration_ms", time.Since(started).Milliseconds())

	return 0
}

// A shutdown is graceful only if every cause is cancellation. A joined
// cleanup failure must still be logged and produce a nonzero exit.
func cancellationOnly(err error) bool {
	var joined interface{ Unwrap() []error }
	if !errors.As(err, &joined) {
		return errors.Is(err, context.Canceled)
	}

	causes := joined.Unwrap()
	for _, cause := range causes {
		if !cancellationOnly(cause) {
			return false
		}
	}

	return len(causes) > 0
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

	if len(args) >= 2 && (args[0] == "process" || args[0] == "ingest") && args[1] == "run" {
		return startup.ServiceArgs(args)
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
