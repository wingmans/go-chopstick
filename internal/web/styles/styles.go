// Package styles serves the shared Chopstick stylesheet.
package styles

import (
	_ "embed"
	"io"
	"net/http"
)

const URL = "/assets/chopstick.css"

//go:embed chopstick.css
var css string

// ServeCSS serves the application stylesheet.
func ServeCSS(w http.ResponseWriter, _ *http.Request) {
	w.Header().Set("Content-Type", "text/css; charset=utf-8")
	w.Header().Set("X-Content-Type-Options", "nosniff")
	_, _ = io.WriteString(w, css)
}
