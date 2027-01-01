package main

import (
	"os"
	"strings"
	"testing"
	"wingmans/chopstick/internal/platform/appdata"
	"wingmans/chopstick/internal/platform/outbound"
)

func TestConstituentsListOffline(t *testing.T) {
	root := t.TempDir()
	t.Setenv(appdata.EnvName, root)
	t.Setenv(outbound.GatewayURLEnv, "invalid")

	code, out, diag := captureCommand(t, "constituents", "list")
	if code != 0 {
		t.Fatalf("list exit %d: %s", code, diag)
	}

	if files, err := os.ReadDir(root); err != nil || len(files) != 0 {
		t.Fatalf("list should not write data: %v, %v", files, err)
	}

	lines := strings.Split(strings.TrimSpace(out), "\n")

	want := []string{
		"INDEX SOURCE OPERATIONS DESTINATION",
		"sp500 Wikipedia + SEC sync, import, reprocess Register + sets",
		"nasdaq100 Reviewed JSON import, reprocess Register + sets",
		"russell1000 iShares IWB + SEC sync raw/constituents/",
		"russell2500 iShares SMMD + SEC sync raw/constituents/",
		"4 indexes supported",
	}
	if len(lines) != len(want) {
		t.Fatalf("unexpected list:\n%s", out)
	}

	for i, line := range lines {
		if got := strings.Join(strings.Fields(line), " "); got != want[i] {
			t.Errorf("got %q, want %q", got, want[i])
		}
	}
}
