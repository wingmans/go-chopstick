package web

import (
	"bytes"
	"log/slog"
	"net/http"
	"strings"
	"testing"
)

func TestWebStartupUsesCallerLoggerOnListenFailure(t *testing.T) {
	var logs bytes.Buffer
	server := &http.Server{Addr: "invalid:address:port"}
	if err := Run(t.Context(), server, slog.New(slog.NewTextHandler(&logs, nil))); err == nil || !strings.Contains(logs.String(), server.Addr) {
		t.Fatalf("listen error %v log %s", err, &logs)
	}
}
