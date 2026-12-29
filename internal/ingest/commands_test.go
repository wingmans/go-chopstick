package ingest

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"log/slog"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
	"wingmans/chopstick/internal/ingest/daemon"
	"wingmans/chopstick/internal/ingest/edgar"
)

func TestAdminHandlerRejectsUnknownCommand(t *testing.T) {
	handler := &adminHandler{}

	payload, err := json.Marshal(daemon.Request{Command: "missing"})
	if err != nil {
		t.Fatal(err)
	}

	encoded := handler.Handle(context.Background(), payload)

	var response daemon.Response
	if err := json.Unmarshal(encoded, &response); err != nil {
		t.Fatal(err)
	}

	if response.Error != `unknown command "missing"` {
		t.Fatalf("error = %q", response.Error)
	}
}

func TestFinishedPreviewVisibleAfterImportStops(t *testing.T) {
	var logs bytes.Buffer

	h := &adminHandler{config: indexCommandConfig(t), logger: slog.New(slog.NewTextHandler(&logs, nil))}

	path := filepath.Join(filepath.Dir(h.config.MasterPath), "import-state.json")
	if err := os.WriteFile(path, []byte(`{"version":1,"last":{"examined":73,"queued":42}}`), 0o600); err != nil {
		t.Fatal(err)
	}

	for _, failure := range []bool{false, true} {
		h.importer = func(_ context.Context, c edgar.Config, _ *slog.Logger) error {
			c.Progress(edgar.Progress{Files: 2, Examined: 17, Phase: "dry-run"})

			if failure {
				return errors.New("invalid quarter")
			}

			return nil
		}
		if _, err := h.startIndexImport(t.Context(), &daemon.IndexImportRequest{Latest: true, DryRun: true}); err != nil {
			t.Fatal(err)
		}

		h.imports.Wait()

		result := decodeResponse(t, h.Handle(t.Context(), encodeRequest(t, daemon.Request{Command: daemon.CommandIndexStatus}))).IndexStatus
		if result == nil || result.ActiveImport != nil || result.LastPreview == nil || result.LastPreview.Examined != 17 ||
			strings.Contains(result.LastPreview.Error, "invalid quarter") != failure ||
			result.LastImport == nil ||
			result.LastImport.Examined != 73 ||
			result.LastImport.Queued != 42 {
			t.Fatalf("preview status: %+v", result)
		}
	}

	if !strings.Contains(logs.String(), "index import complete") || !strings.Contains(logs.String(), "invalid quarter") {
		t.Errorf("daemon log: %s", &logs)
	}
}

func TestAdminHandlerAcceptsOneBackgroundIndexImport(t *testing.T) {
	started := make(chan struct{})
	release := make(chan struct{})
	finished := make(chan struct{})

	handler := &adminHandler{
		config: indexCommandConfig(t),
		logger: slog.New(slog.DiscardHandler),
		importer: func(_ context.Context, config edgar.Config,
			_ *slog.Logger,
		) error {
			config.Progress(edgar.Progress{
				Phase: "read", Files: 2, Examined: 10,
				Queued: 7, Duplicates: 3,
			})
			close(started)
			<-release
			close(finished)

			return nil
		},
	}

	request := daemon.Request{
		Command: daemon.CommandImportIndex,
		IndexImport: &daemon.IndexImportRequest{
			Latest: true,
		},
	}
	encoded := handler.Handle(t.Context(), encodeRequest(t, request))

	response := decodeResponse(t, encoded)
	if response.IndexImport == nil || !response.IndexImport.Accepted {
		t.Fatalf("index import was not accepted: %s", response.Error)
	}

	select {
	case <-started:
	case <-time.After(time.Second):
		t.Fatal("background import did not start")
	}

	if active := handler.activeIndexImport(); active == nil ||
		active.Phase != "read" ||
		active.Examined != 10 || active.Queued != 7 ||
		active.Duplicates != 3 {
		t.Fatalf("active operation = %+v", active)
	}

	busy := decodeResponse(t,
		handler.Handle(t.Context(), encodeRequest(t, request)))
	if busy.Error != "an index import is already running" {
		t.Fatalf("second import error = %q", busy.Error)
	}

	close(release)

	select {
	case <-finished:
	case <-time.After(time.Second):
		t.Fatal("background import did not finish")
	}

	waitForNoActiveIndexImport(t, handler)
}

func TestAdminHandlerCancelsIndexImportWithDaemon(t *testing.T) {
	ctx, cancel := context.WithCancel(t.Context())
	canceled := make(chan struct{})

	handler := &adminHandler{
		config: indexCommandConfig(t),
		logger: slog.New(slog.DiscardHandler),
		importer: func(ctx context.Context, _ edgar.Config,
			_ *slog.Logger,
		) error {
			<-ctx.Done()
			close(canceled)

			return ctx.Err()
		},
	}

	request := daemon.Request{
		Command: daemon.CommandImportIndex,
		IndexImport: &daemon.IndexImportRequest{
			Latest: true,
		},
	}

	response := decodeResponse(t,
		handler.Handle(ctx, encodeRequest(t, request)))
	if response.IndexImport == nil || !response.IndexImport.Accepted {
		t.Fatalf("index import was not accepted: %s", response.Error)
	}

	cancel()

	select {
	case <-canceled:
	case <-time.After(time.Second):
		t.Fatal("background import was not canceled")
	}

	waitForNoActiveIndexImport(t, handler)
}

func TestAdminHandlerReportsIndexStatus(t *testing.T) {
	config := indexCommandConfig(t)
	if err := os.MkdirAll(config.IndexDirectory, 0o750); err != nil {
		t.Fatal(err)
	}

	quarterly := filepath.Join(config.IndexDirectory, "2025-QTR1.tsv")
	if err := os.WriteFile(quarterly, []byte("quarter\n"), 0o600); err != nil {
		t.Fatal(err)
	}

	if err := os.WriteFile(config.MasterPath, []byte("quarter\n"), 0o600); err != nil {
		t.Fatal(err)
	}

	handler := &adminHandler{config: config}
	response := decodeResponse(t, handler.Handle(t.Context(),
		encodeRequest(t, daemon.Request{
			Command: daemon.CommandIndexStatus,
		})))

	if response.Error != "" || response.IndexStatus == nil {
		t.Fatalf("index status response = %+v", response)
	}

	status := response.IndexStatus
	if status.Directory != config.IndexDirectory ||
		status.MasterPath != config.MasterPath ||
		status.MasterState != "current" ||
		len(status.AvailablePeriods) != 1 ||
		status.AvailablePeriods[0] != "2025-QTR1" {
		t.Fatalf("index status = %+v", status)
	}
}

func indexCommandConfig(t *testing.T) Config {
	t.Helper()

	root := t.TempDir()

	return Config{
		NATSURL:        "nats://127.0.0.1:4222",
		PollingDB:      filepath.Join(root, "polling.db"),
		MasterPath:     filepath.Join(root, "master.tsv"),
		IndexDirectory: filepath.Join(root, "indexes"),
	}
}

func encodeRequest(t *testing.T, request daemon.Request) []byte {
	t.Helper()

	payload, err := json.Marshal(request)
	if err != nil {
		t.Fatal(err)
	}

	return payload
}

func decodeResponse(t *testing.T, payload []byte) daemon.Response {
	t.Helper()

	var response daemon.Response
	if err := json.Unmarshal(payload, &response); err != nil {
		t.Fatal(err)
	}

	return response
}

func waitForNoActiveIndexImport(t *testing.T, handler *adminHandler) {
	t.Helper()

	deadline := time.Now().Add(time.Second)
	for handler.activeIndexImport() != nil && time.Now().Before(deadline) {
		time.Sleep(time.Millisecond)
	}

	if active := handler.activeIndexImport(); active != nil {
		t.Fatalf("active operation was not cleared: %+v", active)
	}
}
