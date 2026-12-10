// Package site assembles the local Chopstick web application.
package site

import (
	"context"
	"errors"
	"log/slog"
	"net/http"
	"path/filepath"
	"wingmans/chopstick/internal/constituents"
	"wingmans/chopstick/internal/platform/sqlite"
	"wingmans/chopstick/internal/platform/xerr"
	"wingmans/chopstick/internal/web/handlers/news"

	filingstore "wingmans/chopstick/internal/edgar/filing/store"
	ownershipstore "wingmans/chopstick/internal/edgar/ownership/store"
	pollingstore "wingmans/chopstick/internal/ingest/edgar/polling/store"
)

// Config selects the read models and company set served by the site.
type Config struct {
	DataDir     string
	ParsedDir   string
	AnalysisDB  string
	PollingDB   string
	OwnershipDB string
	SetDir      string
	SetName     string
}

// Server owns the router and read-only databases used by the site.
type Server struct {
	analysis  *filingstore.Store
	news      *pollingstore.Store
	ownership *ownershipstore.Store
	logger    *slog.Logger
	mux       *http.ServeMux
}

// Open assembles the local site from provisioned databases.
func Open(ctx context.Context, cfg Config, requester news.DownloadRequester, logger *slog.Logger) (*Server, error) {
	var set constituents.Set

	if cfg.SetName != "" {
		if filepath.Base(cfg.SetName) != cfg.SetName || filepath.Ext(cfg.SetName) != "" {
			return nil, errors.New("constituent set must be a name, not a path")
		}

		loaded, err := constituents.LoadJSON(filepath.Join(cfg.SetDir, cfg.SetName+".json"))
		if err != nil {
			return nil, err
		}

		set = *loaded
		set.Name = cfg.SetName
	}

	analysis, err := filingstore.OpenReadOnly(ctx, cfg.AnalysisDB)
	if err != nil {
		return nil, filingstore.SetupError(cfg.AnalysisDB, err)
	}

	server := &Server{analysis: analysis, logger: logger}
	if cfg.OwnershipDB != "" {
		server.ownership, err = ownershipstore.OpenReadOnly(ctx, cfg.OwnershipDB)
		if err != nil {
			_ = analysis.Close()

			return nil, ownershipstore.SetupError(cfg.OwnershipDB, err)
		}
	}

	if cfg.PollingDB != "" {
		server.news, err = pollingstore.OpenReadOnly(ctx, cfg.PollingDB)
		if err != nil {
			_ = server.Close()

			return nil, sqlite.SetupError(err, "Polling", cfg.PollingDB, "./bin/chop setup --polling --polling-db "+xerr.ShellArg(cfg.PollingDB))
		}
	}

	server.mux = server.routes(cfg, set, requester)

	return server, nil
}

// Close releases the read-only databases.
func (s *Server) Close() error {
	err := s.analysis.Close()
	if s.ownership != nil {
		err = errors.Join(err, s.ownership.Close())
	}

	if s.news != nil {
		err = errors.Join(err, s.news.Close())
	}

	return err
}
