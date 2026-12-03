// Package servicecli handles foreground command lifecycle and common flags.
package servicecli

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"log/slog"
	"os"
	"os/signal"
	"syscall"

	"wingman.com/chopstick/internal/platform/buildinfo"
	"wingman.com/chopstick/internal/platform/ctxlog"
	"wingman.com/chopstick/internal/platform/envfile"
)

type Runner func(context.Context, *slog.Logger) error

// Run loads settings, binds flags, and runs until the service exits or is stopped.
func Run(name string, configure func(*flag.FlagSet) Runner) int {
	if err := envfile.Load(".env"); err != nil {
		fmt.Fprintln(os.Stderr, err)

		return 1
	}

	flags := flag.NewFlagSet(name, flag.ContinueOnError)

	var version bool
	flags.BoolVar(&version, "version", false, "print version")
	flags.BoolVar(&version, "v", false, "print version")
	verbose := flags.Bool("verbose", false, "enable debug logging")
	level := flags.String("log", "", "log level")

	run := configure(flags)
	if err := flags.Parse(os.Args[1:]); err != nil {
		if errors.Is(err, flag.ErrHelp) {
			return 0
		}

		return 1
	}

	if flags.NArg() != 0 {
		fmt.Fprintf(os.Stderr, "%s: unexpected argument %q\n", name, flags.Arg(0))

		return 1
	}

	if version {
		fmt.Println(buildinfo.Version)

		return 0
	}

	if *verbose {
		*level = "debug"
	}

	if *level != "" {
		if err := os.Setenv("LOG_LEVEL", *level); err != nil {
			fmt.Fprintln(os.Stderr, err)

			return 1
		}
	}

	logger := ctxlog.New()
	ctx := ctxlog.WithLogger(context.Background(), logger)

	ctx, stop := signal.NotifyContext(ctx, os.Interrupt, syscall.SIGTERM)
	defer stop()

	if err := run(ctx, logger); err != nil && !errors.Is(err, context.Canceled) {
		fmt.Fprintln(os.Stderr, err)

		return 1
	}

	return 0
}
