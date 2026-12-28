package news

import (
	pollingstore "wingmans/chopstick/internal/ingest/edgar/polling/store"
	"wingmans/chopstick/internal/web/templates/base"
)

// DownloadPrefix is the route prefix for queueing a filing download.
const DownloadPrefix = base.NewsPath + "/actions/download/"

// View contains the News filters and matching filings.
type View struct {
	Items          []Item
	Filter         pollingstore.FilingFilter
	Topic          string
	Cleared        bool
	SupportedForms []string
}

type Item struct {
	pollingstore.Filing

	Cached, CacheUnavailable bool
	Topic                    string
}
