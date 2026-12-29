// Package viewer wires the local HTTP application for chop-web.
package viewer

import (
	"context"
	"errors"
	"log/slog"
	"net/http"
	"time"
	"wingmans/chopstick/internal/ingest/daemon"
	"wingmans/chopstick/internal/platform/ctxlog"
	"wingmans/chopstick/internal/web"
	"wingmans/chopstick/internal/web/site"
)

// Serve opens the read models for the lifetime of the HTTP server.
func Serve(ctx context.Context, cfg web.Config, logger *slog.Logger) (err error) {
	if cfg.OwnershipDB == "" {
		return errors.New("ownership database path is required")
	}

	if cfg.PollingDB == "" {
		return errors.New("polling database path is required")
	}

	ctx = ctxlog.WithLogger(ctx, logger)
	application, err := site.Open(ctx, site.Config{
		DataDir: cfg.DataDir.Root(), ParsedDir: cfg.ParsedDirectory,
		AnalysisDB: cfg.AnalysisDB, OwnershipDB: cfg.OwnershipDB, PollingDB: cfg.PollingDB,
		SetDir: cfg.DataDir.Path("sets"), SetName: cfg.SetName,
	}, downloadRequester{address: cfg.CommandAddress}, logger)
	if err != nil {
		return err
	}
	defer func() { err = errors.Join(err, application.Close()) }()

	server := &http.Server{
		Addr: cfg.HTTPAddress, Handler: application, ReadHeaderTimeout: 5 * time.Second,
	}

	return web.Run(ctx, server, logger)
}

type downloadRequester struct {
	address string
}

func (r downloadRequester) RequestDownload(ctx context.Context, accession string) error {
	ctx, cancel := context.WithTimeout(ctx, 12*time.Second)
	defer cancel()

	_, err := daemon.Send(ctx, r.address, daemon.Request{
		Command: daemon.CommandDownload, Accession: accession,
	})

	return err
}
