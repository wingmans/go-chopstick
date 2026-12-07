package maintenance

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

	"github.com/nats-io/nats.go"
	appconfig "wingman.com/chopstick/internal/config"
	"wingman.com/chopstick/internal/edgar/events"
	"wingman.com/chopstick/internal/ingest"
	"wingman.com/chopstick/internal/ingest/forex"
	"wingman.com/chopstick/internal/ingest/prices"
	"wingman.com/chopstick/internal/platform/appdata"
	"wingman.com/chopstick/internal/platform/outbound"
	"wingman.com/chopstick/internal/process"
	"wingman.com/chopstick/internal/register"
	"wingman.com/chopstick/internal/web"
)

func TestSetupProvisionsWithoutStartupCreatingResources(t *testing.T) {
	t.Setenv(appdata.EnvName, t.TempDir())
	t.Setenv("EDGAR_SET", "")

	gateway := httptest.NewServer(http.HandlerFunc(func(response http.ResponseWriter, _ *http.Request) {
		response.WriteHeader(http.StatusServiceUnavailable)
	}))
	defer gateway.Close()

	t.Setenv(outbound.GatewayURLEnv, gateway.URL)
	t.Setenv(outbound.GatewayUserEnv, "user")
	t.Setenv(outbound.GatewayPassEnv, "pass")
	t.Setenv("EDGAR_NATS_URL", startTestJetStream(t))

	config, err := appconfig.FromEnvironment()
	if err != nil {
		t.Fatal(err)
	}

	ctx := t.Context()
	logger := slog.New(slog.DiscardHandler)

	err = ingest.Run(ctx, config, logger)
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

	plan := PlanInfrastructureRepair(ctx, config)
	if len(plan.Manual) != 0 || len(plan.Create) != 7 {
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

	if err := Setup(ctx, config); err == nil || !strings.Contains(err.Error(), "captures [edgar.filing.>]") {
		t.Fatalf("expected setup to report incompatible stream: %v", err)
	}

	if plan := PlanInfrastructureRepair(ctx, config); len(plan.Manual) != 1 {
		t.Fatalf("preview did not flag the incompatible stream: %+v", plan)
	}

	if _, err := os.Stat(config.PollingDB); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("incompatible stream allowed setup to create polling database: %v", err)
	}

	if err := bus.JetStream().DeleteStream(events.StreamName); err != nil {
		t.Fatal(err)
	}

	if err := RepairInfrastructure(ctx, config); err != nil {
		t.Fatalf("repair: %v", err)
	}

	before, err := bus.JetStream().ConsumerInfo(events.StreamName, events.NewsDurable)
	if err != nil {
		t.Fatal(err)
	}

	if err := Setup(ctx, config); err != nil {
		t.Fatalf("repeat setup: %v", err)
	}

	after, err := bus.JetStream().ConsumerInfo(events.StreamName, events.NewsDurable)
	if err != nil || !before.Created.Equal(after.Created) {
		t.Fatalf("repeat setup replaced news consumer: before=%v after=%v error=%v", before, after, err)
	}

	if err := CheckInfrastructure(ctx, config); err != nil {
		t.Fatalf("check infrastructure: %v", err)
	}

	setupViewerDatabases(t)
	verifyServicesRejectMissingDatabases(t, config, logger)
	verifyViewerStarts(t, web.Defaults(), logger)
}

func TestMissingNewsWithConsumerProgressPointsToSetup(t *testing.T) {
	t.Setenv(appdata.EnvName, t.TempDir())
	t.Setenv("EDGAR_SET", "")
	t.Setenv("EDGAR_NATS_URL", startTestJetStream(t))

	config, err := appconfig.FromEnvironment()
	if err != nil {
		t.Fatal(err)
	}

	ctx := t.Context()
	if err := Setup(ctx, config); err != nil {
		t.Fatal(err)
	}

	bus, err := events.Connect(ctx, config.NATSURL)
	if err != nil {
		t.Fatal(err)
	}
	defer bus.CloseImmediately()

	subscription, err := bus.JetStream().PullSubscribe(events.SelectionSubject+".>", events.NewsDurable,
		nats.Bind(events.StreamName, events.NewsDurable))
	if err != nil {
		t.Fatal(err)
	}

	if _, err := bus.JetStream().Publish(events.SubjectFor(events.SelectionSubject, "10-K"), []byte("{}")); err != nil {
		t.Fatal(err)
	}

	messages, err := subscription.Fetch(1, nats.MaxWait(time.Second))
	if err != nil {
		t.Fatal(err)
	}

	if err := messages[0].AckSync(); err != nil {
		t.Fatal(err)
	}

	config.NewsDB = appdata.Path("replacement feed.db")
	want := "./bin/chop setup --news-db '" + config.NewsDB + "'"

	if err := CheckInfrastructure(ctx, config); err == nil || !strings.Contains(err.Error(), want) ||
		strings.Contains(err.Error(), "doctor repair") {
		t.Fatalf("doctor error = %v, want setup instructions", err)
	}

	plan := PlanInfrastructureRepair(ctx, config)
	if len(plan.Manual) != 1 || !strings.Contains(plan.Manual[0], want) {
		t.Fatalf("manual actions = %v, want setup instructions", plan.Manual)
	}
}

func setupViewerDatabases(t *testing.T) {
	t.Helper()

	if err := prices.Setup(t.Context(), appdata.Path("market.db"), appdata.Path("market", "yahoo", "batches")); err != nil {
		t.Fatal(err)
	}

	if err := forex.Setup(t.Context(), appdata.Path("forex.db")); err != nil {
		t.Fatal(err)
	}

	if err := register.At(appdata.Root()).Setup(t.Context()); err != nil {
		t.Fatal(err)
	}
}

func verifyServicesRejectMissingDatabases(t *testing.T, cfg appconfig.Config, logger *slog.Logger) {
	t.Helper()

	webCfg := web.Defaults()
	webCfg.HTTPAddress, cfg.CommandAddress = "127.0.0.1:0", "127.0.0.1:0"
	startWeb := func(ctx context.Context) error { return web.Run(ctx, webCfg, logger) }
	startIngest := func(ctx context.Context) error { return ingest.Run(ctx, cfg, logger) }
	startProcess := func(ctx context.Context) error { return process.Run(ctx, cfg, logger) }

	for _, test := range []struct {
		name, path, command string
		start               func(context.Context) error
	}{
		{"web news", webCfg.NewsDB, "./bin/chop setup --news-db", startWeb},
		{"web analysis", webCfg.AnalysisDB, "./bin/chop setup", startWeb},
		{"web ownership", webCfg.OwnershipDB, "./bin/chop setup", startWeb},
		{"web market", appdata.Path("market.db"), "./bin/chop setup --market", startWeb},
		{"web forex", appdata.Path("forex.db"), "./bin/chop setup --forex", startWeb},
		{"web register", appdata.Path("register.db"), "./bin/chop setup --register", startWeb},
		{"ingest news", cfg.NewsDB, "./bin/chop setup --news-db", startIngest},
		{"processing analysis", cfg.AnalysisDB, "./bin/chop setup --analysis-db", startProcess},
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
	go func() { finished <- web.Run(ctx, config, logger) }()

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

	const binary = "../../../../.tools/bin/nats-server"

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
