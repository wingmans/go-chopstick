package forex

import (
	"context"
	"io"
	"net/http"

	"wingman.com/chopstick/internal/ingest/forex/internal/ecb"
)

// Config describes the exchange rate series, period and export format.
type Config = ecb.Config

// RequestTimeout is the timeout used for requests to the ECB.
const RequestTimeout = ecb.RequestTimeout

// IsCurrencyCode reports whether value is a three-letter currency code.
func IsCurrencyCode(value string) bool {
	return ecb.IsCurrencyCode(value)
}

// Export fetches an exchange rate series and writes it in the selected format.
func Export(ctx context.Context, client *http.Client, cfg Config, out io.Writer) error {
	return ecb.FetchAndWrite(ctx, client, cfg, out)
}
