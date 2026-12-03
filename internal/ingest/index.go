package ingest

import (
	"context"
	"time"

	"wingman.com/chopstick/internal/config"
	"wingman.com/chopstick/internal/ingest/internal/edgar"
)

// IndexedFiling is a filing matched by the local index coverage check.
type IndexedFiling = edgar.IndexedFiling

// IndexCoverage reports the local index and retained filing coverage.
type IndexCoverage = edgar.IndexCoverage

// InspectIndexCoverage reports coverage from the local SEC indexes and files.
func InspectIndexCoverage(ctx context.Context, cfg config.Config, now time.Time,
	includeFilings bool,
) (IndexCoverage, error) {
	return edgar.InspectIndexCoverage(ctx, cfg, now, includeFilings)
}
