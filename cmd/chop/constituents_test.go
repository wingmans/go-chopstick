package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"wingmans/chopstick/internal/platform/appdata"
	"wingmans/chopstick/internal/platform/outbound"
)

func TestConstituentsListOffline(t *testing.T) {
	root := t.TempDir()
	t.Setenv(appdata.EnvName, root)
	t.Setenv(outbound.GatewayURLEnv, "invalid")

	if code := Run([]string{"constituents", "list"}); code != 0 {
		t.Fatalf("list exit code %d", code)
	}

	if files, err := os.ReadDir(root); err != nil || len(files) != 0 {
		t.Fatalf("list should not write data: %v, %v", files, err)
	}

	var out strings.Builder
	if err := printConstituentSources(&out); err != nil {
		t.Fatal(err)
	}

	lines := strings.Split(strings.TrimSpace(out.String()), "\n")

	want := []string{
		"INDEX SOURCE OPERATIONS DESTINATION",
		"sp500 Wikipedia + SEC sync, import, reprocess Register + sets",
		"nasdaq100 Reviewed JSON import, reprocess Register + sets",
		"russell1000 iShares IWB + SEC sync raw/constituents/",
		"russell2500 iShares SMMD + SEC sync raw/constituents/",
	}
	if len(lines) != len(want) {
		t.Fatalf("unexpected list:\n%s", out.String())
	}

	for i, line := range lines {
		if got := strings.Join(strings.Fields(line), " "); got != want[i] {
			t.Errorf("got %q, want %q", got, want[i])
		}
	}
}

func TestConstituentsRegisterCommands(t *testing.T) {
	root := t.TempDir()
	t.Setenv(appdata.EnvName, root)
	t.Setenv(outbound.GatewayURLEnv, "invalid")

	if err := environmentDefaults().localRegister().Setup(t.Context()); err != nil {
		t.Fatal(err)
	}

	const baseline = "../../golden/nasdaq100-2026-11-02.json"
	if code := Run([]string{"constituents", "import", baseline}); code != 0 {
		t.Fatalf("import exit code %d", code)
	}

	path := filepath.Join(root, "sets", "nasdaq100.json")
	if err := os.Remove(path); err != nil {
		t.Fatal(err)
	}

	if code := Run([]string{"constituents", "reprocess", "--index", "nasdaq100"}); code != 0 {
		t.Fatalf("reprocess exit code %d", code)
	}

	if _, err := os.Stat(path); err != nil {
		t.Fatal(err)
	}
}

func TestConstituentsUnsupportedOperations(t *testing.T) {
	t.Setenv(appdata.EnvName, t.TempDir())
	t.Setenv(outbound.GatewayURLEnv, "invalid")

	for _, args := range [][]string{
		{"sync", "--index", "nasdaq100"},
		{"sync", "--index", "sp500", "--index", "russell1000"},
		{"reprocess", "--index", "russell2500"},
		{"import"},
		{"list", "--index", "sp500"},
	} {
		if code := Run(append([]string{"constituents"}, args...)); code == 0 {
			t.Errorf("accepted %v", args)
		}
	}
}
