package web

import (
	"bytes"
	"log/slog"
	"net/http"
	"strings"
	"testing"
	"time"
)

func TestWebStartupUsesCallerLoggerOnListenFailure(t *testing.T) {
	var logs bytes.Buffer

	server := &http.Server{Addr: "invalid:address:port", ReadHeaderTimeout: 5 * time.Second}
	if err := Run(t.Context(), server, slog.New(slog.NewTextHandler(&logs, nil))); err == nil || !strings.Contains(logs.String(), server.Addr) {
		t.Fatalf("listen error %v log %s", err, &logs)
	}
}
