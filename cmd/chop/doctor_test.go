package main

import (
	"bytes"
	"errors"
	"os"
	"strings"
	"testing"
	"wingmans/chopstick/internal/operator"
	"wingmans/chopstick/internal/platform/appdata"
)

func TestDoctorRepairDryRunReportsSettingsSeparately(t *testing.T) {
	t.Setenv(appdata.EnvName, t.TempDir())
	t.Setenv("CHOP_EDGAR_SET", "other-set")

	config, settingsErr := environmentDefaults().configForSet(new("missing"))
	config.NATSURL = "nats://127.0.0.1:0"

	var output bytes.Buffer
	if err := operator.DoctorRepair(t.Context(), &output, config, true, true, settingsErr); err == nil {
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
