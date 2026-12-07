package forex

import (
	"context"
	"io"
	"net/http"
	"time"

	"wingman.com/chopstick/internal/ingest/forex/internal/ecb"
)

// RequestTimeout is the timeout used for requests to the ECB.
const RequestTimeout = ecb.RequestTimeout

// ExportDefaults returns the default ECB series and UTC export window.
func ExportDefaults(now time.Time) Config {
	utc := now.UTC()

	return Config{
		Currency: "USD", CurrencyDenom: "EUR", Output: "text",
		StartPeriod: utc.AddDate(0, -1, 0).Format(time.DateOnly),
		EndPeriod:   utc.Format(time.DateOnly),
	}
}

// Export fetches an exchange rate series and writes it in the selected format.
func Export(ctx context.Context, client *http.Client, cfg Config, out io.Writer) error {
	return ecb.FetchAndWrite(ctx, client, cfg.ecbRequest(), cfg.Output, out)
}
