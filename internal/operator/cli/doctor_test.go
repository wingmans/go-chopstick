package cli

import (
	"bytes"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

	appconfig "wingman.com/chopstick/internal/config"
	"wingman.com/chopstick/internal/platform/appdata"
)

func TestPathSizeAndFormatBytes(t *testing.T) {
	directory := t.TempDir()

	path := filepath.Join(directory, "payload")
	if err := os.WriteFile(path, make([]byte, 1536), 0o600); err != nil {
		t.Fatal(err)
	}

	bytes, err := pathSize(directory)
	if err != nil {
		t.Fatalf("pathSize returned error: %v", err)
	}

	if bytes != 1536 {
		t.Fatalf("pathSize = %d, want 1536", bytes)
	}

	if got := formatBytes(bytes); got != "1.5 KiB" {
		t.Fatalf("formatBytes = %q, want %q", got, "1.5 KiB")
	}
}

func TestDoctorStorageShowsConfiguredPathsAndAlignedSizes(t *testing.T) {
	t.Setenv(appdata.EnvName, t.TempDir())

	config, err := appconfig.ConfigForSet(new(""))
	if err != nil {
		t.Fatal(err)
	}

	config.AnalysisDB = appdata.Path("custom analysis.db")
	if err := os.WriteFile(config.AnalysisDB, make([]byte, 1536), 0o600); err != nil {
		t.Fatal(err)
	}

	var output bytes.Buffer
	printStorageUsage(&output, config)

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

func TestDoctorRepairDryRunReportsSettingsSeparately(t *testing.T) {
	t.Setenv(appdata.EnvName, t.TempDir())
	t.Setenv("EDGAR_SET", "other-set")

	config, settingsErr := appconfig.ConfigForSet(new("missing"))
	config.NATSURL = "nats://127.0.0.1:0"

	var output bytes.Buffer
	if err := runDoctorRepair(t.Context(), &output, config, true, true, settingsErr); err == nil {
		t.Fatal("expected invalid settings to block repair")
	}

	report := output.String()
	for _, line := range []string{
		"Infrastructure\n  Would create polling SQLite database",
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
