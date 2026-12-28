package register

import (
	"errors"
	"math"
	"net/http"
	"strconv"
	"strings"
	"wingmans/chopstick/internal/register"
	"wingmans/chopstick/internal/web/response"

	pages "wingmans/chopstick/internal/web/templates/pages/register"
)

func calendarRequest(r *http.Request) pages.CalendarView {
	q := r.URL.Query()

	page, err := strconv.Atoi(q.Get("page"))
	if err != nil || page < 1 || page >= math.MaxInt/resultsPerPage {
		page = 1
	}

	return pages.CalendarView{
		Page: page,
		Filter: register.CalendarFilter{
			Company: strings.TrimSpace(q.Get("company")), Kind: q.Get("event"),
			From: q.Get("from"), AsOf: q.Get("as_of"),
			KnownAt: strings.TrimSpace(q.Get("known_at")),
		},
	}
}

func (p registerPage) calendarReport(w http.ResponseWriter, r *http.Request) {
	view := calendarRequest(r)
	status := http.StatusOK

	if r.URL.Query().Get("clear") == "1" {
		view = pages.CalendarView{Page: 1, Cleared: true}
	} else {
		var err error

		view.Report, err = p.store.CalendarReport(r.Context(), view.Filter, (view.Page-1)*resultsPerPage, resultsPerPage)
		status = p.calendarError(r, &view, err)
	}

	w.Header().Add("Vary", "HX-Request, HX-Target")

	switch response.HTMXTarget(r) {
	case "section#calendar-results", "calendar-results":
		// Allow HTMX to swap validation messages while preserving service failures.
		if status == http.StatusBadRequest {
			status = http.StatusOK
		}

		response.HTML(w, r, p.logger, status, pages.CalendarResults(view))

		return
	}

	response.HTML(w, r, p.logger, status, pages.CalendarPage(view))
}

func (p registerPage) calendarEvidence(w http.ResponseWriter, r *http.Request) {
	view := calendarRequest(r)
	entries, err := p.store.CalendarEvidence(r.Context(), view.Filter, r.PathValue("event_id"))
	status := p.calendarError(r, &view, err)
	response.HTML(w, r, p.logger, status, pages.CalendarEvidence(view, entries))
}

func (p registerPage) calendarError(r *http.Request, view *pages.CalendarView, err error) int {
	switch {
	case err == nil:
		return http.StatusOK
	case errors.Is(err, register.ErrInput):
		view.Notice = err.Error()

		return http.StatusBadRequest
	case errors.Is(err, register.ErrEventNotFound):
		view.Notice = "No matching event for these dates."

		return http.StatusNotFound
	default:
		view.Notice = err.Error()
		if p.logger != nil {
			p.logger.ErrorContext(r.Context(), "load corporate calendar", "error", err)
		}

		return http.StatusServiceUnavailable
	}
}
