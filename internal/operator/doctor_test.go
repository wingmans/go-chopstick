package operator

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"os"
	"strings"
	"testing"
	appconfig "wingmans/chopstick/internal/config"
	"wingmans/chopstick/internal/operator/maintenance"
	"wingmans/chopstick/internal/platform/appdata"
	"wingmans/chopstick/internal/platform/outbound"
)

func TestDoctorStorageShowsConfiguredPathsAndAlignedSizes(t *testing.T) {
	config := appconfig.Defaults(appdata.Dir(t.TempDir()))

	config.AnalysisDB = config.DataDir.Path("custom analysis.db")
	if err := os.WriteFile(config.AnalysisDB, make([]byte, 1536), 0o600); err != nil {
		t.Fatal(err)
	}

	var output bytes.Buffer

	ctx, cancel := context.WithCancel(t.Context())
	cancel()

	if _, err := maintenance.ScanStorage(ctx, config); !errors.Is(err, context.Canceled) {
		t.Errorf("canceled scan: %v", err)
	}

	storage, err := maintenance.ScanStorage(t.Context(), config)
	if err != nil {
		t.Fatal(err)
	}

	printStorageUsage(&output, storage)

	lines := strings.Split(strings.TrimRight(output.String(), "\n"), "\n")
	for _, line := range lines[2:] {
		if len(line) != len(lines[1]) {
			t.Errorf("storage size column is not aligned: %q", line)
		}
	}

	report := output.String()
	for _, want := range []string{config.AnalysisDB, "1.5 KiB", "not created"} {
		if !strings.Contains(report, want) {
			t.Errorf("storage report missing %q:\n%s", want, report)
		}
	}

	if strings.Contains(report, "1536 bytes") {
		t.Errorf("storage report includes a raw byte count:\n%s", report)
	}
}

func TestDoctorCountsInfrastructureAndUnavailableUpstreamFailures(t *testing.T) {
	cfg := appconfig.Defaults(appdata.Dir(t.TempDir()))
	cfg.NATSURL = "nats://127.0.0.1:0"
	cfg.SetName = "example"

	report, err := maintenance.Diagnose(t.Context(), cfg, outbound.Config{}, errors.New("gateway offline"), true, []string{"sec"})

	var out strings.Builder
	if err := Doctor(&out, cfg, "info", true, report, err); err == nil || !strings.Contains(out.String(), "2 failure(s), 2 warning(s)") {
		t.Fatalf("diagnostics: %v\n%s", err, out.String())
	}
}

func TestDoctorRepairDryRunReportsSettingsSeparately(t *testing.T) {
	config := appconfig.Defaults(appdata.Dir(t.TempDir()))
	config.SetName = "missing"
	config.NATSURL = "nats://127.0.0.1:0"

	settingsErr := fmt.Errorf("constituent set %q: %w", config.SetName, os.ErrNotExist)

	var output bytes.Buffer
	if err := DoctorRepair(t.Context(), &output, config, true, true, settingsErr); err == nil {
		t.Fatal("expected invalid settings to block repair")
	}

	report := output.String()
	for _, line := range []string{
		"Manual action required:", "chop setup --polling",
		"Settings\n  Constituent set: missing (from --set)",
		"Invalid: constituent set",
		"Dry run. No repairs applied.",
	} {
		if !strings.Contains(report, line) {
			t.Errorf("report missing %q:\n%s", line, report)
		}
	}

	if _, err := os.Stat(config.PollingDB); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("dry run created a database: %v", err)
	}
}
