// Package ctxlog stores a standard logger in a context.
package ctxlog

import (
	"context"
	"io"
	"log/slog"
	"strings"

	"github.com/lmittmann/tint"
)

type loggerKeyType struct{}

func LoggerKey() loggerKeyType {
	return loggerKeyType{}
}

func New(output io.Writer, level string) *slog.Logger {
	return slog.New(tint.NewTextHandler(output, tintOptions(parseLogLevel(level))))
}

func tintOptions(level slog.Level) *tint.Options {
	return &tint.Options{
		Level:      level,
		AddSource:  false,
		TimeFormat: "",
		NoColor:    false,
		ReplaceAttr: func(groups []string, a slog.Attr) slog.Attr {
			if strings.ToLower(a.Key) == "id" {
				return slog.Attr{
					Key:   a.Key,
					Value: slog.StringValue(colorCyan + a.Value.String() + colorReset),
				}
			}

			return a
		},
	}
}

func WithLogger(ctx context.Context, logger *slog.Logger) context.Context {
	if ctx == nil || logger == nil {
		return ctx
	}

	return context.WithValue(ctx, LoggerKey(), logger)
}

// FromContext returns a logger from context.Context.
func FromContext(ctx context.Context) *slog.Logger {
	if ctx == nil {
		return slog.Default()
	}

	if log, ok := ctx.Value(LoggerKey()).(*slog.Logger); ok && log != nil {
		return log
	}

	return slog.Default()
}

// // WithFields adds a field to the context.Context.
// func WithFields(ctx context.Context, attrs ...any) context.Context {
// 	log := FromContext(ctx)
// 	log = log.With(attrs...)

// 	return context.WithValue(ctx, LoggerKey(), log)
// }

// // MustFromContext generates a panic when the logger is missing:
// // panic: ctxlog: logger missing from context.
// func MustFromContext(ctx context.Context) *slog.Logger {
// 	log := FromContext(ctx)
// 	if log == slog.Default() {
// 		panic("ctxlog: logger missing from context")
// 	}

// 	return log
// }

// ParseLogLevel maps string config values to slog.Level. default vakue is INFO.
func parseLogLevel(raw string) slog.Level {
	if raw == "" {
		return slog.LevelInfo
	}

	switch strings.ToLower(raw) {
	case "trace":
		return slog.LevelDebug - 4
	case "debug":
		return slog.LevelDebug
	case "info":
		return slog.LevelInfo
	case "warn", "warning":
		return slog.LevelWarn
	case "error":
		return slog.LevelError
	case "critical":
		return slog.LevelError + 4
	case "off":
		return slog.Level(127)
	default:
		return slog.LevelInfo
	}
}

const (
	colorReset = "\x1b[0m"
	colorCyan  = "\x1b[36m"
)
