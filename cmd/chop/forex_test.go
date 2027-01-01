package main

import (
	"strings"
	"testing"
	"time"
)

func TestForexExportFlagsOverrideEnvironment(t *testing.T) {
	t.Setenv("CHOP_FOREX_CURRENCY", "cad")
	t.Setenv("CHOP_FOREX_CURRENCY_DENOM", "jpy")
	t.Setenv("CHOP_FOREX_START_PERIOD", "2025-01-01")
	unsetSettings(t, "CHOP_FOREX_END_PERIOD")
	t.Setenv("CHOP_FOREX_OUTPUT", "text")

	var model cli

	parser, err := newParser(&model, testDefaults())
	if err != nil {
		t.Fatal(err)
	}

	parsed, err := parser.Parse([]string{"forex", "export", "-c", "gbp", "-d", "", "--output", "JSON"})
	if err != nil {
		t.Fatal(err)
	}

	now := time.Date(2026, time.March, 12, 15, 30, 0, 0, time.FixedZone("CET", 3600))

	config := model.Forex.Export.config(environmentDefaults().Env, now)
	if parsed.Command() != "forex export" || config.Currency != "GBP" || config.CurrencyDenom != "JPY" ||
		config.StartPeriod != "" || config.EndPeriod != "2026-03-12" || config.Output != "json" {
		t.Fatalf("command = %q, config = %+v", parsed.Command(), config)
	}
}

func TestForexExportValidatesCodesBeforeGateway(t *testing.T) {
	t.Setenv("CHOP_OUTBOUND_GATEWAY_URL", "invalid")
	t.Setenv("CHOP_FOREX_CURRENCY_DENOM", "EU1")

	for _, test := range []struct{ currency, want string }{
		{"USA123", "currency must be"},
		{"usd", "denomination must be"},
	} {
		got := failedCommand(t, "forex", "export", "--currency="+test.currency)
		if !strings.Contains(got, test.want) {
			t.Errorf("currency %s: %s", test.currency, got)
		}
	}
}
