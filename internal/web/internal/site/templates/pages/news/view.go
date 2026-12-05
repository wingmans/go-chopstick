package news

import (
	news "wingman.com/chopstick/internal/edgar/news/store"
	"wingman.com/chopstick/internal/web/internal/site/templates/base"
)

type View struct {
	Page           base.Page
	Items          []news.Item
	Filter         news.Filter
	SupportedForms []string
}
