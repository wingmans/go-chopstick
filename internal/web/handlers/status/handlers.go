// Package status serves the operational status page.
package status

import (
	"log/slog"
	"net/http"

	"wingman.com/chopstick/internal/web/response"
	"wingman.com/chopstick/internal/web/templates/base"
	statuspages "wingman.com/chopstick/internal/web/templates/pages/status"
)

// Register mounts the operational status page.
func Register(mux *http.ServeMux, newsAvailable bool, logger *slog.Logger) {
	mux.HandleFunc("GET "+base.StatusPath, func(w http.ResponseWriter, r *http.Request) {
		response.HTML(w, r, logger, http.StatusOK, statuspages.Page(newsAvailable))
	})
}
