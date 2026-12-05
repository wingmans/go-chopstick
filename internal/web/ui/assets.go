// Package ui owns the shared Chopstick page shell, components, and assets.
package ui

import (
	"embed"
	"log/slog"
	"net/http"
)

const (
	stylesheetPath = "/assets/chopstick.css"
	faviconPath    = "/assets/chopstick.svg"
	htmxPath       = "/assets/htmx.min.js"
)

//go:embed chopstick.css assets/chopstick.svg assets/htmx-4.0.0.min.js
var assets embed.FS

// RegisterAssets mounts the styles, icon, and HTMX script used by the page shell.
func RegisterAssets(mux *http.ServeMux, logger *slog.Logger) {
	for _, asset := range []struct {
		url, file, contentType string
	}{
		{stylesheetPath, "chopstick.css", "text/css; charset=utf-8"},
		{faviconPath, "assets/chopstick.svg", "image/svg+xml"},
		{htmxPath, "assets/htmx-4.0.0.min.js", "text/javascript"},
	} {
		mux.HandleFunc("GET "+asset.url, func(w http.ResponseWriter, r *http.Request) {
			data, err := assets.ReadFile(asset.file)
			if err != nil {
				http.NotFound(w, r)

				return
			}

			w.Header().Set("Content-Type", asset.contentType)
			w.Header().Set("X-Content-Type-Options", "nosniff")

			if _, err := w.Write(data); err != nil && logger != nil {
				logger.DebugContext(r.Context(), "write asset response", "path", r.URL.Path, "error", err)
			}
		})
	}

	for _, oldURL := range []string{"/assets/filingweb.css", "/assets/news.css"} {
		mux.Handle("GET "+oldURL, http.RedirectHandler(stylesheetPath, http.StatusTemporaryRedirect))
	}
}
