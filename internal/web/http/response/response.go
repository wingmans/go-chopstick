// Package response writes HTML and JSON responses for the local web app.
package response

import (
	"bytes"
	"encoding/json"
	"log/slog"
	"net/http"

	"github.com/a-h/templ"
)

// HTML renders a full page or fragment before committing the response.
func HTML(w http.ResponseWriter, r *http.Request, logger *slog.Logger, status int, component templ.Component) {
	var body bytes.Buffer

	if err := component.Render(r.Context(), &body); err != nil {
		Error(w, r, logger, http.StatusInternalServerError, "could not render page", err)

		return
	}

	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.WriteHeader(status)

	if _, err := body.WriteTo(w); err != nil && logger != nil {
		logger.DebugContext(r.Context(), "write HTML response", "path", r.URL.Path, "error", err)
	}
}

// JSON encodes a response before setting the content type or writing its body.
func JSON(w http.ResponseWriter, r *http.Request, logger *slog.Logger, value any) {
	data, err := json.Marshal(value)
	if err != nil {
		Error(w, r, logger, http.StatusInternalServerError, "could not encode response", err)

		return
	}

	w.Header().Set("Content-Type", "application/json")

	if _, err := w.Write(append(data, '\n')); err != nil && logger != nil {
		logger.DebugContext(r.Context(), "write JSON response", "path", r.URL.Path, "error", err)
	}
}

// Error sends a public message and logs the underlying cause on the server.
func Error(w http.ResponseWriter, r *http.Request, logger *slog.Logger, status int, message string, err error) {
	if logger != nil && err != nil {
		logger.ErrorContext(r.Context(), "local web request failed",
			"path", r.URL.Path, "status", status, "error", err)
	}

	http.Error(w, message, status)
}
