package register

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"slices"
	"strings"
	"time"
	"wingmans/chopstick/internal/edgar/calendar"
	"wingmans/chopstick/internal/platform/sqlite"
	"wingmans/chopstick/internal/register/dbgen"
)

var ErrEventNotFound = errors.New("calendar event not found")

type CalendarFilter struct {
	Company, Kind, From, AsOf, KnownAt string
}

type CalendarEntry struct {
	EventID, Kind, RelatedEventID, Company, CIK    string
	Milestone, Date, Time, Zone, Exchange, Status  string
	Accession, Form, SourceURL, Document, Sequence string
	DisclosedOn, DisclosurePrecision, ProcessedAt  string
	Evidence                                       string
	Terms                                          map[string]string
	Participants                                   []calendar.Participant
}

type CalendarReport struct {
	Entries     []CalendarEntry
	HasData     bool
	HasNextPage bool
}

func (r Register) CalendarReport(ctx context.Context, filter CalendarFilter, offset, limit int) (CalendarReport, error) {
	rows, present, err := r.readCalendar(ctx, filter, "")
	if err != nil {
		return CalendarReport{}, err
	}

	current, err := currentCalendar(rows)
	if err != nil {
		return CalendarReport{}, err
	}

	var entries []CalendarEntry

	for _, entry := range current {
		if entry.Date == "" || entry.Date < filter.From || !matchesCalendarCompany(entry, filter.Company) {
			continue
		}

		entries = append(entries, entry)
	}

	slices.SortFunc(entries, func(a, b CalendarEntry) int {
		if order := strings.Compare(b.Date, a.Date); order != 0 {
			return order
		}

		if order := strings.Compare(a.Time, b.Time); order != 0 {
			return order
		}

		return strings.Compare(a.EventID+"|"+a.Milestone+"|"+a.Exchange, b.EventID+"|"+b.Milestone+"|"+b.Exchange)
	})
	start := min(max(offset, 0), len(entries))
	end := start + min(max(limit, 0), len(entries)-start)

	return CalendarReport{Entries: entries[start:end], HasData: present, HasNextPage: end < len(entries)}, nil
}

func (r Register) CalendarEvidence(ctx context.Context, filter CalendarFilter, id string) ([]CalendarEntry, error) {
	if id == "" {
		return nil, ErrEventNotFound
	}

	rows, _, err := r.readCalendar(ctx, CalendarFilter{AsOf: filter.AsOf, KnownAt: filter.KnownAt}, id)
	if err != nil {
		return nil, err
	}

	if len(rows) == 0 {
		return nil, ErrEventNotFound
	}

	evidence := make([]CalendarEntry, 0, len(rows))

	confirmed := calendarContext(rows)
	for _, row := range rows {
		entry, err := calendarEntry(row)
		if err != nil {
			return nil, err
		}

		if row.IsContextRequired == 1 && !confirmed[row.EventID] {
			entry.Status = "review"
		}

		evidence = append(evidence, entry)
	}

	slices.Reverse(evidence)

	return evidence, nil
}

func (r Register) readCalendar(ctx context.Context, filter CalendarFilter, id string) ([]dbgen.ListEventObservationsRow, bool, error) {
	args := dbgen.ListEventObservationsParams{EventID: id, Kind: filter.Kind, AsOf: filter.AsOf, KnownAt: ""}
	for _, value := range []string{filter.From, filter.AsOf} {
		if value != "" && !validDate(value) {
			return nil, false, fmt.Errorf("%w: enter dates as YYYY-MM-DD", ErrInput)
		}
	}

	if filter.Kind != "" && !slices.ContainsFunc(calendar.EventTypes(), func(t calendar.EventType) bool { return t.Kind == filter.Kind }) {
		return nil, false, fmt.Errorf("%w: unknown calendar event type", ErrInput)
	}

	if filter.KnownAt != "" {
		instant, err := time.Parse(time.RFC3339Nano, filter.KnownAt)
		if err != nil {
			return nil, false, fmt.Errorf("%w: enter Processed by as RFC3339 with a time zone", ErrInput)
		}

		args.KnownAt = instant.UTC().Format(sqlite.TimestampLayout)
	}

	db, err := sqlite.OpenReadOnly(ctx, r.Database)
	if err != nil {
		return nil, false, setupError(err)
	}

	defer func() { _ = db.Close() }()

	tx, err := db.BeginTx(ctx, nil)
	if err != nil {
		return nil, false, err
	}

	defer func() { _ = tx.Rollback() }()

	q := dbgen.New(tx)

	rows, err := q.ListEventObservations(ctx, args)
	if err != nil {
		return nil, false, err
	}

	present, err := q.HasCalendarData(ctx)

	return rows, present, err
}

func calendarEntry(row dbgen.ListEventObservationsRow) (CalendarEntry, error) {
	entry := CalendarEntry{
		EventID: row.EventID, Kind: row.Kind, RelatedEventID: row.RelatedEventID.String,
		Company: row.Company, CIK: row.CIK, Milestone: row.Milestone, Date: row.LocalDate,
		Time: row.LocalTime, Zone: row.TimeZone, Exchange: row.Exchange, Status: row.Status,
		Accession: row.SourceKey, Form: row.FormType, SourceURL: row.SourceURL, Document: row.DocumentName,
		Sequence: row.DocumentSequence, Evidence: row.Evidence, DisclosedOn: row.DisclosedOn,
		ProcessedAt: row.ProcessedAt, DisclosurePrecision: row.DisclosurePrecision,
	}

	if err := json.Unmarshal([]byte(row.Participants), &entry.Participants); err != nil {
		return entry, fmt.Errorf("read calendar participants: %w", err)
	}

	if err := json.Unmarshal([]byte(row.Terms), &entry.Terms); err != nil {
		return entry, fmt.Errorf("read calendar terms: %w", err)
	}

	return entry, nil
}

type calendarSlot struct{ event, milestone, exchange string }

func calendarContext(rows []dbgen.ListEventObservationsRow) map[string]bool {
	confirmed := make(map[string]bool)

	for _, row := range rows {
		if row.IsContextRequired == 0 {
			confirmed[row.EventID] = true
		}
	}

	return confirmed
}

func currentCalendar(rows []dbgen.ListEventObservationsRow) ([]CalendarEntry, error) {
	slots := make(map[calendarSlot]CalendarEntry)
	parties := make(map[string][]calendar.Participant)

	confirmed := calendarContext(rows)
	for _, row := range rows {
		if row.IsContextRequired == 1 && !confirmed[row.EventID] {
			continue
		}

		entry, err := calendarEntry(row)
		if err != nil {
			return nil, err
		}

		for _, person := range entry.Participants {
			if !slices.Contains(parties[entry.EventID], person) {
				parties[entry.EventID] = append(parties[entry.EventID], person)
			}
		}

		inactive := entry.Status == "cancelled" || entry.Status == "postponed"
		if entry.Status == "review" || (entry.Date == "" && !inactive) {
			continue
		}

		key := calendarSlot{event: entry.EventID, milestone: entry.Milestone, exchange: entry.Exchange}

		prior, exists := slots[key]
		if !exists {
			slots[key] = entry

			continue
		}

		if inactive {
			entry.Date, entry.Time, entry.Zone = prior.Date, prior.Time, prior.Zone
		}

		switch {
		case row.IsRevision != 0 || inactive:
			slots[key] = entry
		case prior.Status == "cancelled" || prior.Status == "postponed":
			continue
		case prior.Date != entry.Date:
			prior.Status = "review"
			slots[key] = prior
		case prior.Status != "occurred" || entry.Status == "occurred":
			if entry.Time == "" {
				entry.Time, entry.Zone = prior.Time, prior.Zone
			}

			slots[key] = entry
		}
	}

	venues := make(map[string]bool)

	for key := range slots {
		if key.milestone == "first_trading" && key.exchange != "" {
			venues[key.event] = true
		}
	}

	entries := make([]CalendarEntry, 0, len(slots))
	for key, entry := range slots {
		entry.Participants = parties[key.event]
		// A summary that cites several exchanges is superseded by the dated
		// admission observations for the individual venues.
		if key.milestone == "first_trading" && key.exchange == "" && venues[key.event] {
			continue
		}

		entries = append(entries, entry)
	}

	return entries, nil
}

func matchesCalendarCompany(entry CalendarEntry, company string) bool {
	name := normalizeSearchName(company)
	if name == "" {
		return true
	}

	cik, err := normalizeCIK(strings.TrimSpace(company))
	if err != nil {
		cik = ""
	}

	return (cik != "" && cik == entry.CIK) || strings.HasPrefix(normalizeSearchName(entry.Company), name)
}
