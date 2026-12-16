package register

import (
	"net/url"
	"strconv"
	"strings"
	"wingmans/chopstick/internal/edgar/calendar"
	"wingmans/chopstick/internal/register"
	"wingmans/chopstick/internal/web/templates/base"
)

type CalendarView struct {
	Filter  register.CalendarFilter
	Report  register.CalendarReport
	Page    int
	Notice  string
	Cleared bool
}

func (v CalendarView) URL(page int, event string) string {
	path := base.CalendarPath
	if event != "" {
		path += "/" + url.PathEscape(event)
	}

	q := url.Values{}
	if page > 1 {
		q.Set("page", strconv.Itoa(page))
	}

	for key, value := range map[string]string{
		"company": v.Filter.Company, "event": v.Filter.Kind, "from": v.Filter.From,
		"as_of": v.Filter.AsOf, "known_at": v.Filter.KnownAt,
	} {
		if value != "" {
			q.Set(key, value)
		}
	}

	if len(q) == 0 {
		return path
	}

	return path + "?" + q.Encode()
}

func calendarKind(kind string) string {
	for _, event := range calendar.EventTypes() {
		if event.Kind == kind {
			return event.Label
		}
	}

	return kind
}

func calendarLabel(value string) string {
	value = strings.ReplaceAll(value, "_", " ")
	if value == "" {
		return ""
	}

	return strings.ToUpper(value[:1]) + value[1:]
}

func calendarTime(entry register.CalendarEntry) string {
	return strings.TrimSpace(entry.Time + " " + entry.Zone)
}
