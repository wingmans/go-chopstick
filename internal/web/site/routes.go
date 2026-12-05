package site

import (
	"net/http"
	"path/filepath"

	"wingman.com/chopstick/internal/constituents"
	"wingman.com/chopstick/internal/web/site/charts"
	"wingman.com/chopstick/internal/web/site/filings"
	"wingman.com/chopstick/internal/web/site/news"
	"wingman.com/chopstick/internal/web/site/ownership"
	"wingman.com/chopstick/internal/web/site/register"
	"wingman.com/chopstick/internal/web/site/status"
	"wingman.com/chopstick/internal/web/ui"
)

func (s *Server) routes(cfg Config, set constituents.Set, newsPage *news.Handler) *http.ServeMux {
	mux := http.NewServeMux()

	filings.Register(mux, s.analysis, set, s.logger)
	filings.RegisterRaw(mux, cfg.ParsedDir, s.ownership, s.logger)
	ownership.Register(mux, s.ownership, set, s.logger)
	charts.Register(mux, filepath.Join(cfg.DataDir, "market.db"), filepath.Join(cfg.DataDir, "forex.db"), s.logger)
	register.Register(mux, cfg.DataDir, s.logger)

	if newsPage != nil {
		newsPage.Register(mux)
	}

	status.Register(mux, newsPage != nil, s.logger)
	ui.RegisterAssets(mux, s.logger)

	return mux
}

func (s *Server) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	if s.logger != nil {
		s.logger.DebugContext(r.Context(), "local web request", "method", r.Method, "path", r.URL.Path)
	}

	s.mux.ServeHTTP(w, r)
}
