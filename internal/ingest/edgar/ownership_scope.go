package edgar

import (
	"time"
	"wingmans/chopstick/internal/edgar/ownership"
	"wingmans/chopstick/internal/edgar/sec"
)

func (cfg DiscoveryConfig) financialFilter() sec.IndexFilter {
	filter := sec.IndexFilter{FromYear: cfg.FromYear, FormTypes: cfg.FormTypes}
	if cfg.SetName != "" {
		filter.CIKs = cfg.CIKs
	}

	return filter
}

func shouldDiscover(record sec.EdgarIndex, financialFilter sec.IndexFilter, from, through time.Time) bool {
	// An ownership CIK can identify a reporting manager or insider.
	// The submission identifies the underlying issuers.
	if ownership.SupportsForm(record.FormType) {
		return !from.IsZero() && !record.DateFiled.Before(from) && !record.DateFiled.After(through)
	}

	return len(financialFilter.CIKs) > 0 && len(financialFilter.FormTypes) > 0 &&
		sec.MatchesIndexFilter(record, financialFilter)
}
