// Package web runs the Chopstick HTTP application and artifact viewer.
package web

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"time"

	news "wingman.com/chopstick/internal/edgar/news/store"
	"wingman.com/chopstick/internal/platform/appdata"
	"wingman.com/chopstick/internal/platform/transport"
	"wingman.com/chopstick/internal/web/internal/site"
)

// Run serves the provisioned SQLite views and local filing artifacts.
func Run(ctx context.Context, cfg Config, logger *slog.Logger) error {
	unlock, err := appdata.AcquireService("chop-web")
	if err != nil {
		return err
	}
	defer func() { _ = unlock() }()

	store, err := news.OpenReadOnly(ctx, cfg.NewsDB)
	if err != nil {
		return fmt.Errorf("open news database %s: %w", cfg.NewsDB, err)
	}
	defer func() { _ = store.Close() }()

	application, err := site.OpenConfiguredServer(ctx,
		cfg.ParsedDirectory, cfg.AnalysisDB, cfg.OwnershipDB,
		appdata.Path("sets"), cfg.SetName, logger)
	if err != nil {
		return err
	}
	defer func() { _ = application.Close() }()

	application.MountNews(site.NewNewsServer(store, downloadRequester{address: cfg.CommandAddress}, logger))
	server := &http.Server{
		Addr: cfg.HTTPAddress, Handler: application, ReadHeaderTimeout: 5 * time.Second,
	}

	logger.Info("starting web", "address", cfg.HTTPAddress)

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

type downloadRequester struct {
	address string
}

func (r downloadRequester) RequestDownload(ctx context.Context, item news.Item) error {
	ctx, cancel := context.WithTimeout(ctx, 12*time.Second)
	defer cancel()

	_, err := transport.Send(ctx, r.address, transport.Request{
		Command: transport.CommandDownload, Accession: item.AccessionNumber,
	})

	return err
}
