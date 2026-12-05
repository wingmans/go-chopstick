// Package status serves the operational status page.
package status

import (
	"log/slog"
	"net/http"

	"wingman.com/chopstick/internal/web/http/response"
	"wingman.com/chopstick/internal/web/ui"
)

// Register mounts the operational status page.
func Register(mux *http.ServeMux, newsAvailable bool, logger *slog.Logger) {
	mux.HandleFunc("GET "+ui.StatusPath, func(w http.ResponseWriter, r *http.Request) {
		response.HTML(w, r, logger, http.StatusOK, page(newsAvailable))
	})
}
