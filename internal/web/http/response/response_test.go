package response

import (
	"context"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/a-h/templ"
)

func TestHTMLDiscardsPartialOutputOnRenderError(t *testing.T) {
	t.Parallel()

	request := httptest.NewRequestWithContext(t.Context(), http.MethodGet, "/", nil)
	record := httptest.NewRecorder()
	broken := templ.ComponentFunc(func(_ context.Context, w io.Writer) error {
		_, _ = io.WriteString(w, "<main>incomplete markup")

		return errors.New("render failed")
	})

	HTML(record, request, nil, http.StatusOK, broken)

	if record.Code != http.StatusInternalServerError ||
		!strings.HasPrefix(record.Header().Get("Content-Type"), "text/plain") ||
		record.Body.String() != "could not render page\n" {
		t.Fatalf("render failure response: %d, %v, %q", record.Code, record.Header(), record.Body)
	}
}
