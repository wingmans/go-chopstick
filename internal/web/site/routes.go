package site

import (
	"embed"
	"io/fs"
	"net/http"
	"path/filepath"

	"wingman.com/chopstick/internal/constituents"
	"wingman.com/chopstick/internal/web/components/chart"
	"wingman.com/chopstick/internal/web/handlers/charts"
	"wingman.com/chopstick/internal/web/handlers/filings"
	"wingman.com/chopstick/internal/web/handlers/news"
	"wingman.com/chopstick/internal/web/handlers/ownership"
	"wingman.com/chopstick/internal/web/handlers/register"
	"wingman.com/chopstick/internal/web/handlers/status"
)

//go:embed static
var staticFiles embed.FS

func (s *Server) routes(cfg Config, set constituents.Set, requester news.DownloadRequester) *http.ServeMux {
	mux := http.NewServeMux()

	filings.Register(mux, s.analysis, set, s.logger)
	filings.RegisterRaw(mux, cfg.ParsedDir, s.ownership, s.logger)
	ownership.Register(mux, s.ownership, set, s.logger)
	charts.Register(mux, filepath.Join(cfg.DataDir, "market.db"), filepath.Join(cfg.DataDir, "forex.db"), s.logger)
	register.Register(mux, cfg.DataDir, s.logger)

	if s.news != nil {
		news.NewHandler(s.news, requester, s.logger).Register(mux)
	}

	status.Register(mux, s.news != nil, s.logger)
	chart.RegisterAssets(mux)

	publicFiles, _ := fs.Sub(staticFiles, "static") // The embed directive requires this directory.
	assets := http.StripPrefix("/assets/", http.FileServerFS(publicFiles))

	mux.HandleFunc("GET /assets/{category}/{file}", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("X-Content-Type-Options", "nosniff")
		assets.ServeHTTP(w, r)
	})

	return mux
}

func (s *Server) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	if s.logger != nil {
		s.logger.DebugContext(r.Context(), "local web request", "method", r.Method, "path", r.URL.Path)
	}

	s.mux.ServeHTTP(w, r)
}
