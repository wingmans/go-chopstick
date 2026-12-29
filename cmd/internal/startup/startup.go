// Package startup holds conventions shared by the two command entrypoints.
package startup

import (
	"context"
	"errors"
	"slices"
	"strings"
)

// LogLevel keeps worker verbosity separate from detailed operator reports.
func (env Environment) LogLevel(level *string, debug bool) (string, error) {
	if debug {
		return "debug", nil
	}

	if level != nil {
		return *level, nil
	}

	value := strings.ToLower(env.Value("CHOP_LOG_LEVEL", "info"))
	switch value {
	case "critical", "error", "warn", "warning", "info", "debug", "trace", "off":
		return value, nil
	default:
		return "", errors.New("invalid CHOP_LOG_LEVEL")
	}
}

// ServiceArgs preserves the single-dash long flags accepted by Go's flag package.
func ServiceArgs(args []string) []string {
	args = slices.Clone(args)
	for i, arg := range args {
		name, _, _ := strings.Cut(arg, "=")
		switch name {
		case "--":
			return args
		case "-help", "-version", "-verbose", "-log", "-address", "-command-address",
			"-nats-url", "-polling-db", "-analysis-db", "-ownership-db", "-filings-dir",
			"-parsed-dir", "-user-agent", "-base-url", "-interval", "-max-attempts":
			args[i] = "-" + arg
		}
	}

	return args
}

// CancellationOnly reports whether every cause is a graceful shutdown.
func CancellationOnly(err error) bool {
	var joined interface{ Unwrap() []error }
	if !errors.As(err, &joined) {
		return errors.Is(err, context.Canceled)
	}

	causes := joined.Unwrap()
	for _, cause := range causes {
		if !CancellationOnly(cause) {
			return false
		}
	}

	return len(causes) > 0
}
