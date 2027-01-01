package main

import (
	"os"
	"slices"
	"strings"
	"testing"
	"wingmans/chopstick/internal/platform/appdata"
	"wingmans/chopstick/internal/platform/outbound"
	"wingmans/chopstick/internal/register"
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
