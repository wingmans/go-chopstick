package news

import (
	newsstore "wingman.com/chopstick/internal/edgar/news/store"
	"wingman.com/chopstick/internal/web/templates/base"
)

// DownloadPrefix is the route prefix for queueing a filing download.
const DownloadPrefix = base.NewsPath + "/actions/download/"

// View contains the News filters and matching filings.
type View struct {
	Items          []newsstore.Item
	Filter         newsstore.Filter
	SupportedForms []string
}
