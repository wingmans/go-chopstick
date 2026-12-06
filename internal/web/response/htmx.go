package response

import (
	"net/http"
	"strings"
)

// IsHTMX reports whether the browser requested an HTMX response.
func IsHTMX(r *http.Request) bool {
	return strings.EqualFold(r.Header.Get("Hx-Request"), "true")
}

// HTMXTarget returns the requested swap target for an HTMX request.
func HTMXTarget(r *http.Request) string {
	if !IsHTMX(r) {
		return ""
	}

	return strings.TrimPrefix(strings.TrimSpace(r.Header.Get("Hx-Target")), "#")
}
