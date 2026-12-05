package news

import (
	newsstore "wingman.com/chopstick/internal/edgar/news/store"
	"wingman.com/chopstick/internal/web/ui"
)

type pageView struct {
	Page           ui.Page
	Items          []newsstore.Item
	Filter         newsstore.Filter
	SupportedForms []string
}
