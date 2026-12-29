package main

import (
	"context"
	"encoding/json"
	"errors"
	"log/slog"
	"net"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
	"time"
	"wingmans/chopstick/cmd/internal/viewer"
	"wingmans/chopstick/internal/edgar/events"
	"wingmans/chopstick/internal/ingest/forex"
	"wingmans/chopstick/internal/ingest/prices"
	"wingmans/chopstick/internal/operator/maintenance"
	"wingmans/chopstick/internal/platform/appdata"
	"wingmans/chopstick/internal/platform/outbound"
	"wingmans/chopstick/internal/register"
	"wingmans/chopstick/internal/web"

	appconfig "wingmans/chopstick/internal/config"

	"github.com/nats-io/nats.go"
)

func TestPreflightPreservesCauses(t *testing.T) {
	cause := errors.New("connection refused")
	if !errors.Is(gatewayError("", cause), cause) {
		t.Fatal("gateway check lost the connection failure")
	}

	config := appconfig.Defaults(appdata.Dir(t.TempDir()))
	if err := maintenance.CheckInfrastructure(t.Context(), config); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("missing storage lost its cause: %v", err)
	}
}

func TestSetupProvisionsWithoutStartupCreatingResources(t *testing.T) {
	dir := appdata.Dir(t.TempDir())

	gateway := httptest.NewServer(http.HandlerFunc(func(response http.ResponseWriter, _ *http.Request) {
		response.WriteHeader(http.StatusServiceUnavailable)
	}))
	defer gateway.Close()

	config := appconfig.Defaults(dir)
	config.NATSURL = startTestJetStream(t)

	ctx := t.Context()
	logger := slog.New(slog.DiscardHandler)

	// Exercise setup and web startup while the former global lock is held.
	legacyLock, err := appdata.AcquireLock(dir.Path("chopd.lock"))
	if err != nil {
		t.Fatal(err)
	}

	t.Cleanup(func() { _ = legacyLock.Close() })

	err = runIngest(ctx, config.Ingest(), outbound.Config{GatewayURL: gateway.URL}, logger)
	if err == nil || strings.Contains(err.Error(), "doctor repair") ||
		!strings.Contains(err.Error(), config.PollingDB) ||
		!strings.Contains(err.Error(), "./bin/chop setup") {
		t.Fatalf("startup error = %v", err)
	}

	if _, err := os.Stat(config.PollingDB); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("startup created polling database: %v", err)
	}

	bus, err := events.Connect(ctx, config.NATSURL)
	if err != nil {
		t.Fatal(err)
	}
	defer bus.CloseImmediately()

	if _, err := bus.JetStream().StreamInfo(events.StreamName); !errors.Is(err, nats.ErrStreamNotFound) {
		t.Fatalf("startup created JetStream stream: %v", err)
	}

	plan := maintenance.PlanInfrastructureRepair(ctx, config)
	if len(plan.Manual) != 0 || len(plan.Create) != 6 {
		t.Fatalf("unexpected fresh repair plan: %+v", plan)
	}

	if _, err := os.Stat(config.AnalysisDB); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("repair preview created an analysis database: %v", err)
	}

	if _, err := bus.JetStream().StreamInfo(events.StreamName); !errors.Is(err, nats.ErrStreamNotFound) {
		t.Fatalf("repair preview created a stream: %v", err)
	}

	if _, err := bus.JetStream().AddStream(&nats.StreamConfig{
		Name: events.StreamName, Subjects: []string{"edgar.filing.>"},
	}); err != nil {
		t.Fatal(err)
	}

	if err := maintenance.Setup(ctx, config); err == nil || !strings.Contains(err.Error(), "captures [edgar.filing.>]") {
		t.Fatalf("expected setup to report incompatible stream: %v", err)
	}

	if plan := maintenance.PlanInfrastructureRepair(ctx, config); len(plan.Manual) != 1 {
		t.Fatalf("preview did not flag the incompatible stream: %+v", plan)
	}

	if _, err := os.Stat(config.PollingDB); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("incompatible stream allowed setup to create polling database: %v", err)
	}

	if err := bus.JetStream().DeleteStream(events.StreamName); err != nil {
		t.Fatal(err)
	}

	if err := maintenance.RepairInfrastructure(ctx, config); err != nil {
		t.Fatalf("repair: %v", err)
	}

	before, err := bus.JetStream().ConsumerInfo(events.StreamName, events.SubmissionDurable)
	if err != nil {
		t.Fatal(err)
	}

	if err := maintenance.Setup(ctx, config); err != nil {
		t.Fatalf("repeat setup: %v", err)
	}

	after, err := bus.JetStream().ConsumerInfo(events.StreamName, events.SubmissionDurable)
	if err != nil || !before.Created.Equal(after.Created) {
		t.Fatalf("repeat setup replaced download consumer: before=%v after=%v error=%v", before, after, err)
	}

	if err := maintenance.CheckInfrastructure(ctx, config); err != nil {
		t.Fatalf("check infrastructure: %v", err)
	}

	verifyServicesRejectMissingDatabases(t, config, logger)
	verifyViewerStarts(t, web.Defaults(dir), logger)
}

func setupViewerDatabases(t *testing.T, dir appdata.Dir) {
	t.Helper()

	if err := prices.Setup(t.Context(), dir.Path("market.db"), dir.Path("market", "yahoo", "batches")); err != nil {
		t.Fatal(err)
	}

	if err := forex.Setup(t.Context(), dir.Path("forex.db")); err != nil {
		t.Fatal(err)
	}

	if err := register.At(dir.Root()).Setup(t.Context()); err != nil {
		t.Fatal(err)
	}
}

func verifyServicesRejectMissingDatabases(t *testing.T, cfg appconfig.Config, logger *slog.Logger) {
	t.Helper()

	webCfg := web.Defaults(cfg.DataDir)
	webCfg.HTTPAddress, cfg.CommandAddress = "127.0.0.1:0", "127.0.0.1:0"
	startWeb := func(ctx context.Context) error { return viewer.Serve(ctx, webCfg, logger) }
	startIngest := func(ctx context.Context) error { return runIngest(ctx, cfg.Ingest(), outbound.Config{}, logger) }
	startProcess := func(ctx context.Context) error { return runProcess(ctx, cfg.Processing(), logger) }

	for _, test := range []struct {
		name, path, command string
		start               func(context.Context) error
	}{
		{"web catalog", webCfg.PollingDB, "./bin/chop setup --polling --polling-db", startWeb},
		{"web analysis", webCfg.AnalysisDB, "./bin/chop setup --analysis", startWeb},
		{"web ownership", webCfg.OwnershipDB, "./bin/chop setup --ownership", startWeb},
		{"ingest catalog", cfg.PollingDB, "./bin/chop setup --polling --polling-db", startIngest},
		{"ingest ownership", cfg.OwnershipDB, "./bin/chop setup --ownership --ownership-db", startIngest},
		{"processing analysis", cfg.AnalysisDB, "./bin/chop setup --analysis --analysis-db", startProcess},
		{"processing ownership", cfg.OwnershipDB, "./bin/chop setup --ownership --ownership-db", startProcess},
	} {
		t.Run(test.name, func(t *testing.T) {
			retained := test.path + ".test-retained"
			if err := os.Rename(test.path, retained); err != nil {
				t.Fatal(err)
			}

			t.Cleanup(func() {
				if err := os.Rename(retained, test.path); err != nil {
					t.Error(err)
				}
			})

			ctx, cancel := context.WithTimeout(t.Context(), time.Second)
			defer cancel()

			err := test.start(ctx)
			if !errors.Is(err, os.ErrNotExist) || !strings.Contains(err.Error(), test.path) ||
				!strings.Contains(err.Error(), test.command) {
				t.Fatalf("startup error = %v, want missing database %s and %s", err, test.path, test.command)
			}

			if _, err := os.Stat(test.path); !errors.Is(err, os.ErrNotExist) {
				t.Fatalf("startup created %s: %v", test.path, err)
			}
		})
	}
}

func TestViewerWithoutWorkersBrokerOrGateway(t *testing.T) {
	dir := appdata.Dir(t.TempDir())
	t.Setenv("CHOP_NATS_URL", "invalid")
	t.Setenv(outbound.GatewayURLEnv, "invalid")
	t.Setenv(outbound.GatewayUserEnv, "")
	t.Setenv(outbound.GatewayPassEnv, "")

	cfg := web.Defaults(dir)
	for name, path := range map[string]string{
		"polling": cfg.PollingDB, "analysis": cfg.AnalysisDB, "ownership": cfg.OwnershipDB,
	} {
		if err := maintenance.SetupDatabase(t.Context(), name, path); err != nil {
			t.Fatal(err)
		}
	}

	verifyViewerStarts(t, cfg, slog.New(slog.DiscardHandler))
}

func verifyViewerStarts(t *testing.T, config web.Config, logger *slog.Logger) {
	t.Helper()

	listener, err := (&net.ListenConfig{}).Listen(t.Context(), "tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}

	config.HTTPAddress = listener.Addr().String()
	config.CommandAddress = "127.0.0.1:0"

	if err := listener.Close(); err != nil {
		t.Fatal(err)
	}

	ctx, cancel := context.WithTimeout(t.Context(), 5*time.Second)
	defer cancel()

	finished := make(chan error, 1)
	go func() { finished <- viewer.Serve(ctx, config, logger) }()

	ticker := time.NewTicker(20 * time.Millisecond)
	defer ticker.Stop()

	for {
		select {
		case err := <-finished:
			t.Fatalf("web exited before serving the viewer: %v", err)
		case <-ctx.Done():
			t.Fatal("viewer did not start with the gateway unavailable")
		case <-ticker.C:
			request, err := http.NewRequestWithContext(ctx, http.MethodGet, "http://"+config.HTTPAddress+"/", nil)
			if err != nil {
				t.Fatal(err)
			}

			response, err := http.DefaultClient.Do(request)
			if err != nil {
				continue
			}

			_ = response.Body.Close()

			if response.StatusCode != http.StatusOK {
				t.Fatalf("viewer returned HTTP %d", response.StatusCode)
			}

			cancel()

			if err := <-finished; err != nil {
				t.Fatalf("stop web: %v", err)
			}

			return
		}
	}
}

func startTestJetStream(t *testing.T) string {
	t.Helper()

	const binary = "../../.tools/bin/nats-server"

	if _, err := os.Stat(binary); errors.Is(err, os.ErrNotExist) {
		t.Skip("local nats-server is unavailable; install it with make deps")
	} else if err != nil {
		t.Fatal(err)
	}

	dir := t.TempDir()

	path, err := filepath.Abs(binary)
	if err != nil {
		t.Fatal(err)
	}

	ctx, cancel := context.WithCancel(t.Context())
	server := exec.CommandContext(ctx, binary, "-js", "-a", "127.0.0.1", "-p", "-1",
		"-sd", "stream", "--ports_file_dir", ".")
	server.Path = path

	server.Dir = dir
	if err := server.Start(); err != nil {
		cancel()
		t.Fatal(err)
	}

	t.Cleanup(func() {
		cancel()

		_ = server.Wait()
	})

	portFile := filepath.Join(dir, "nats-server_"+strconv.Itoa(server.Process.Pid)+".ports")

	ready, stop := context.WithTimeout(t.Context(), 5*time.Second)
	defer stop()

	ticker := time.NewTicker(20 * time.Millisecond)
	defer ticker.Stop()

	for {
		var ports struct {
			NATS []string `json:"nats"`
		}

		contents, err := os.ReadFile(portFile)
		if err == nil && json.Unmarshal(contents, &ports) == nil && len(ports.NATS) > 0 {
			return ports.NATS[0]
		}

		select {
		case <-ready.Done():
			t.Fatalf("read NATS ports file %s: %v", portFile, err)
		case <-ticker.C:
		}
	}
}
