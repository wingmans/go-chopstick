// Package web runs the Chopstick HTTP application.
package web

import (
	"context"
	"errors"
	"log/slog"
	"net/http"
	"os"
	"strings"
	"time"

	newsstore "wingman.com/chopstick/internal/edgar/news/store"
	"wingman.com/chopstick/internal/ingest/forex"
	"wingman.com/chopstick/internal/ingest/prices"
	"wingman.com/chopstick/internal/platform/appdata"
	"wingman.com/chopstick/internal/platform/sqlite"
	"wingman.com/chopstick/internal/platform/transport"
	"wingman.com/chopstick/internal/platform/xerr"
	"wingman.com/chopstick/internal/register"
	"wingman.com/chopstick/internal/web/handlers/news"
	"wingman.com/chopstick/internal/web/site"
)

// Config contains the web listener, read models, and ingest command endpoint.
type Config struct {
	HTTPAddress     string
	CommandAddress  string
	NewsDB          string
	AnalysisDB      string
	OwnershipDB     string
	ParsedDirectory string
	SetName         string
}

// Defaults resolves the web service's environment settings and local paths.
func Defaults() Config {
	return Config{
		HTTPAddress:     value("127.0.0.1:8083", "EDGAR_HTTP_ADDRESS", "EDGAR_FILINGS_ADDRESS", "EDGAR_NEWS_ADDRESS"),
		CommandAddress:  value(transport.DefaultAddress, "CHOP_COMMAND_ADDRESS"),
		NewsDB:          appdata.Path("feed.db"),
		AnalysisDB:      appdata.Path("analysis.db"),
		OwnershipDB:     appdata.Path("ownership.db"),
		ParsedDirectory: appdata.Path("parsed"),
		SetName:         value("", "EDGAR_SET"),
	}
}

// Run serves the provisioned SQLite views and local filing artifacts.
func Run(ctx context.Context, cfg Config, logger *slog.Logger) error {
	if cfg.OwnershipDB == "" {
		return errors.New("ownership database path is required")
	}

	unlock, err := appdata.AcquireServiceLocks("chop-web")
	if err != nil {
		return err
	}
	defer func() { _ = unlock() }()

	store, err := newsstore.OpenReadOnly(ctx, cfg.NewsDB)
	if err != nil {
		return sqlite.SetupError(err, "News", cfg.NewsDB, "./bin/chop setup --news-db "+xerr.ShellArg(cfg.NewsDB))
	}
	defer func() { _ = store.Close() }()

	newsPage := news.NewHandler(store, downloadRequester{address: cfg.CommandAddress}, logger)

	application, err := site.Open(ctx, site.Config{
		DataDir: appdata.Root(), ParsedDir: cfg.ParsedDirectory,
		AnalysisDB: cfg.AnalysisDB, OwnershipDB: cfg.OwnershipDB,
		SetDir: appdata.Path("sets"), SetName: cfg.SetName,
	}, newsPage, logger)
	if err != nil {
		return err
	}

	defer func() { _ = application.Close() }()

	if err := prices.InspectSchema(ctx, appdata.Path("market.db")); err != nil {
		return err
	}

	if err := forex.InspectSchema(ctx, appdata.Path("forex.db")); err != nil {
		return err
	}

	if err := register.At(appdata.Root()).InspectSchema(ctx); err != nil {
		return err
	}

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

func value(fallback string, names ...string) string {
	for _, name := range names {
		if setting := strings.TrimSpace(os.Getenv(name)); setting != "" {
			return setting
		}
	}

	return fallback
}

type downloadRequester struct {
	address string
}

func (r downloadRequester) RequestDownload(ctx context.Context, item newsstore.Item) error {
	ctx, cancel := context.WithTimeout(ctx, 12*time.Second)
	defer cancel()

	_, err := transport.Send(ctx, r.address, transport.Request{
		Command: transport.CommandDownload, Accession: item.AccessionNumber,
	})

	return err
}
