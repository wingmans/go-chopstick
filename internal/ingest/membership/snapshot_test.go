package membership

import (
	"log/slog"
	"strings"
	"testing"
	"wingmans/chopstick/internal/constituents"
	"wingmans/chopstick/internal/edgar/sec"
	"wingmans/chopstick/internal/platform/ctxlog"
)

func TestResolveSP500UsesLatestIdentityOnlyForSECAbsence(t *testing.T) {
	var logs strings.Builder

	ctx := ctxlog.WithLogger(t.Context(), slog.New(slog.NewTextHandler(&logs, nil)))
	previous := constituents.Set{
		Name: "sp500", AsOf: "2026-12-17",
		Members: []constituents.Member{
			{Ticker: "SYY", CIK: "0000096021", Name: "SYSCO CORP"},
			{Ticker: "BRK-B", CIK: "0001067983", Name: "Old name"},
		},
	}
	set := constituents.Set{
		Name: "sp500", AsOf: "2026-12-18",
		Members: []constituents.Member{
			{Ticker: "BRK-B", CIK: "0001067983", Name: "Berkshire"},
			{Ticker: "SYY", CIK: "0000096021", Name: "Sysco"},
		},
	}

	companies := map[string][]sec.Company{
		"0001067983": {{Ticker: "BRK-A", Title: "Class A"}, {Ticker: "BRK.B", Title: "Class B"}},
	}
	if err := resolveSP500(ctx, &set, previous, companies); err != nil {
		t.Fatal(err)
	}

	if set.Members[0].Name != "Class B" || set.Members[1].Name != "SYSCO CORP" {
		t.Fatalf("unexpected names: %+v", set.Members)
	}

	for _, want := range []string{"level=WARN", "ticker=SYY", "cik=0000096021", "as_of=2026-12-17"} {
		if !strings.Contains(logs.String(), want) {
			t.Errorf("missing %q in %s", want, logs.String())
		}
	}

	previous.AsOf = "2026-12-19"
	if err := resolveSP500(ctx, &set, previous, companies); err == nil {
		t.Fatal("used a future snapshot")
	}

	if err := resolveSP500(ctx, &set, set, nil); err == nil {
		t.Fatal("accepted an empty SEC directory")
	}
}

func TestResolveSP500ReportsAllUnverifiedIdentities(t *testing.T) {
	set := constituents.Set{
		Name: "sp500", AsOf: "2026-12-18",
		Members: []constituents.Member{
			{Ticker: "AAA", CIK: "0000000001"},
			{Ticker: "BBB", CIK: "0000000002"},
			{Ticker: "CCC", CIK: "0000000003"},
			{Ticker: "DDD", CIK: "0000000004"},
		},
	}
	previous := constituents.Set{
		Name: "sp500", AsOf: "2026-12-17",
		Members: []constituents.Member{
			{Ticker: "AAA", CIK: "0000000001"},
			{Ticker: "BBB", CIK: "0000000002"},
			{Ticker: "CCC", CIK: "0000000099"},
		},
	}
	companies := map[string][]sec.Company{
		"0000000010": {{Ticker: "AAA"}},
		"0000000002": {{Ticker: "NEW"}},
	}

	err := resolveSP500(t.Context(), &set, previous, companies)
	if err == nil {
		t.Fatal("accepted unverified identities")
	}

	for _, want := range []string{
		"AAA 0000000001 conflicts with SEC AAA 0000000010",
		"BBB 0000000002 conflicts with SEC NEW 0000000002",
		"CCC 0000000003 missing", "DDD 0000000004 missing",
	} {
		if !strings.Contains(err.Error(), want) {
			t.Errorf("missing %q in %v", want, err)
		}
	}
}
