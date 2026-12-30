package main

import (
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"wingmans/chopstick/internal/ingest/membership"
	"wingmans/chopstick/internal/operator"
	"wingmans/chopstick/internal/platform/appdata"
	"wingmans/chopstick/internal/platform/outbound"
	"wingmans/chopstick/internal/register"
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
	if err := operator.ConstituentSources(&out); err != nil {
		t.Fatal(err)
	}

	lines := strings.Split(strings.TrimSpace(out.String()), "\n")

	want := []string{
		"INDEX SOURCE OPERATIONS DESTINATION",
		"sp500 Wikipedia + SEC sync, import, reprocess Register + sets",
		"nasdaq100 Reviewed JSON import, reprocess Register + sets",
		"russell1000 iShares IWB + SEC sync raw/constituents/",
		"russell2500 iShares SMMD + SEC sync raw/constituents/",
		"4 indexes supported",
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

func TestCalendarScopeKeepsSetMembersAndExplicitIssuers(t *testing.T) {
	dir := appdata.Dir(t.TempDir())
	writeIngestFixture(t, dir.Path("sets", "example.json"), `{
 "name":"example","as_of":"2026-10-01","source":"fixture",
 "members":[{"cik":"0000000001","ticker":"AAA","name":"Example"}]
 }`)

	scope, err := register.NewCalendarScope(dir, "2026-01-01", "example", []string{"2", "3"})
	if err != nil || !slices.Equal(scope.CIKs, []string{"0000000001", "0000000002", "0000000003"}) {
		t.Fatalf("scope: %+v, %v", scope, err)
	}

	t.Setenv(appdata.EnvName, dir.Root())

	for _, command := range []string{"sync", "reprocess", "status"} {
		code, _, msg := captureCommand(t, "register", "calendar", command, "--from=2026-01-01", "--set=example", "--cik=2", "--cik=bad")
		if code == 0 || !strings.Contains(msg, "CIK") {
			t.Errorf("%s: %s", command, msg)
		}
	}
}

func TestDirectSyncRejectsImportOnlyAndUnsupportedIndexes(t *testing.T) {
	for _, index := range []string{"nasdaq100", "unknown", "sp500", "russell1000", "russell2500"} {
		opts := membership.SyncOptions{Indexes: []string{index}}
		if err := opts.Validate(); (err != nil) != (index == "nasdaq100" || index == "unknown") {
			t.Errorf("%s: %v", index, err)
		}
	}
}
