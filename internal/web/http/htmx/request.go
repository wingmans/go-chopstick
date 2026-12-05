// Package htmx reads the request headers used to select HTML fragments.
package htmx

import (
	"net/http"
	"strings"
)

// IsRequest reports whether the browser requested an HTMX response.
func IsRequest(r *http.Request) bool {
	return strings.EqualFold(r.Header.Get("Hx-Request"), "true")
}

// Target returns the requested swap target for an HTMX request.
func Target(r *http.Request) string {
	if !IsRequest(r) {
		return ""
	}

	return strings.TrimPrefix(strings.TrimSpace(r.Header.Get("Hx-Target")), "#")
}

// VaryByTarget marks a response that can be either a page or a fragment.
func VaryByTarget(w http.ResponseWriter) {
	w.Header().Add("Vary", "HX-Request, HX-Target")
}
