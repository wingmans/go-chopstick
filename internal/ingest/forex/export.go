package forex

import (
	"context"
	"io"
	"net/http"

	"wingman.com/chopstick/internal/ingest/forex/internal/ecb"
)

// RequestTimeout is the timeout used for requests to the ECB.
const RequestTimeout = ecb.RequestTimeout

// Export fetches an exchange rate series and writes it in the selected format.
func Export(ctx context.Context, client *http.Client, cfg Config, out io.Writer) error {
	return ecb.FetchAndWrite(ctx, client, cfg.ecbRequest(), cfg.Output, out)
}
