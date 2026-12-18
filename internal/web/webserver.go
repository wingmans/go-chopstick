// Package web runs the Chopstick HTTP application.
package web

import (
	"context"
	"errors"
	"log/slog"
	"net/http"
	"time"
	"wingmans/chopstick/internal/ingest/daemon"
	"wingmans/chopstick/internal/platform/appdata"
)

// Config contains the web listener, read models, and ingest command endpoint.
type Config struct {
	DataDir         appdata.Dir
	HTTPAddress     string
	CommandAddress  string
	PollingDB       string
	AnalysisDB      string
	OwnershipDB     string
	ParsedDirectory string
	SetName         string
}

// Defaults provides local paths and default listener addresses.
func Defaults(dir appdata.Dir) Config {
	return Config{
		DataDir:         dir,
		HTTPAddress:     "127.0.0.1:8083",
		CommandAddress:  daemon.DefaultAddress,
		PollingDB:       dir.Path("polling.db"),
		AnalysisDB:      dir.Path("analysis.db"),
		OwnershipDB:     dir.Path("ownership.db"),
		ParsedDirectory: dir.Path("parsed"),
	}
}

// Run serves the configured HTTP application until cancellation or listener failure.
func Run(ctx context.Context, server *http.Server, logger *slog.Logger) error {
	logger.Info("starting web", "address", server.Addr)

	done := make(chan error, 1)
	go func() { done <- server.ListenAndServe() }()

	select {
	case err := <-done:
		return err
	case <-ctx.Done():
		shutdown, cancel := context.WithTimeout(context.WithoutCancel(ctx), 5*time.Second)
		defer cancel()

		err := server.Shutdown(shutdown)
		if err != nil {
			_ = server.Close()
		}

		serveErr := <-done
		if errors.Is(serveErr, http.ErrServerClosed) {
			serveErr = nil
		}

		return errors.Join(err, serveErr)
	}
}
