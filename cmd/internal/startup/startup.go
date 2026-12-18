// Package startup holds conventions shared by the two command entrypoints.
package startup

import (
	"cmp"
	"os"
	"slices"
	"strings"
)

// LogLevel keeps worker verbosity separate from detailed operator reports.
func LogLevel(level *string, debug bool) string {
	if debug {
		return "debug"
	}

	if level != nil {
		return *level
	}

	return cmp.Or(os.Getenv("LOG_LEVEL"), os.Getenv("LOGLEVEL"), "info")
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
