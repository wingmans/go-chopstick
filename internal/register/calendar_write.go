package register

import (
	"context"
	"crypto/sha256"
	"database/sql"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"slices"
	"strings"
	"time"
	"wingmans/chopstick/internal/edgar/calendar"
	"wingmans/chopstick/internal/edgar/sec"
	"wingmans/chopstick/internal/register/dbgen"
)

type calendarEventRef struct {
	id          string
	needsReview bool
}

func recordCalendarExtraction(ctx context.Context, db *sql.DB, queries *dbgen.Queries,
	filing calendarFiling, path string, result calendar.Extraction, outcome string, issue error,
) (string, error) {
	tx, err := db.BeginTx(ctx, nil)
	if err != nil {
		return "", err
	}
	defer func() { _ = tx.Rollback() }()

	q := queries.WithTx(tx)
	at := timestamp()

	var (
		source int64
		reason sql.NullString
	)

	previous, err := q.GetCurrentEventExtraction(ctx, filing.accession)
	switch {
	case errors.Is(err, sql.ErrNoRows):
		source, err = q.UpsertEventSource(ctx, dbgen.UpsertEventSourceParams{
			SourceKey: filing.accession, CIK: filing.company.CIK, Company: filing.company.Name,
			FormType: filing.form, FilingDate: filing.date, RawPath: path, SHA256: result.SHA256,
			SourceURL: sec.DefaultBaseURL + "/" + strings.TrimLeft(filing.path, "/"),
		})
		if err != nil {
			return "", err
		}
	case err != nil:
		return "", err
	default:
		source = previous.SourceID
		if issue == nil && result.SHA256 != previous.SHA256 {
			outcome, issue = "failed", errors.New("retained filing differs from the original submission")
		}

		if issue == nil {
			reason = sql.NullString{
				String: "Calendar parser changed from " + previous.ParserVersion + " to " + calendar.ParserVersion,
				Valid:  true,
			}

			// End the old version before matching dates against current evidence.
			changed, err := q.SupersedeEventExtraction(ctx, dbgen.SupersedeEventExtractionParams{
				ID: previous.ID, SupersededAt: sql.NullString{String: at, Valid: true},
			})
			if err != nil {
				return "", err
			}

			if changed != 1 {
				return "", fmt.Errorf("could not supersede calendar extraction for %s", filing.accession)
			}
		}
	}

	diagnostic := sql.NullString{}
	if issue != nil {
		diagnostic = sql.NullString{String: issue.Error(), Valid: true}
	} else if outcome == "review" {
		diagnostic = sql.NullString{String: "Check undated or ambiguous disclosures", Valid: true}
	}

	id, err := q.CreateEventExtraction(ctx, dbgen.CreateEventExtractionParams{
		SourceID: source, ParserVersion: calendar.ParserVersion, ProcessedAt: at, CorrectionReason: reason,
		Outcome: outcome, Diagnostic: diagnostic,
	})
	if err != nil {
		return "", err
	}

	if issue == nil {
		needsReview, err := saveCalendarObservations(ctx, q, filing, id, result.Observations)
		if err != nil {
			return "", err
		}

		if needsReview {
			outcome = "review"
			diagnostic = sql.NullString{String: "Check revisions without a single matching event", Valid: true}
		}
	}

	if err := q.UpdateEventExtractionResult(ctx, dbgen.UpdateEventExtractionResultParams{
		ID: id, Outcome: outcome, Diagnostic: diagnostic,
	}); err != nil {
		return "", err
	}

	return outcome, tx.Commit()
}

func saveCalendarObservations(ctx context.Context, q *dbgen.Queries, filing calendarFiling, extraction int64,
	observations []calendar.Observation,
) (bool, error) {
	groups := make(map[string][]int)

	var order []string

	for index, obs := range observations {
		anchor := obs.Anchor
		if anchor == "" {
			anchor = filing.accession
		}

		key := obs.Kind + "|" + obs.Subject.CIK + "|" + anchor
		if _, exists := groups[key]; !exists {
			order = append(order, key)
		}

		groups[key] = append(groups[key], index)
	}

	refs := make(map[string]calendarEventRef)
	byKind := make(map[string][]string)
	needsReview := false

	for _, key := range order {
		indices := groups[key]

		group := make([]calendar.Observation, 0, len(indices))
		for _, index := range indices {
			group = append(group, observations[index])
		}

		ref, err := resolveCalendarEvent(ctx, q, filing, key, group)
		if err != nil {
			return false, err
		}

		refs[key] = ref
		needsReview = needsReview || ref.needsReview

		kind := group[0].Kind
		if !slices.Contains(byKind[kind], ref.id) {
			byKind[kind] = append(byKind[kind], ref.id)
		}
	}

	for _, key := range order {
		ref := refs[key]
		for _, index := range groups[key] {
			observation := observations[index]
			if ref.needsReview {
				observation.Status = "review"
			}

			related := sql.NullString{}
			// When the disclosure describes both legs of a separation, link
			// the split or consolidation with the distribution.
			if observation.Kind == calendar.StockSplit && len(byKind[calendar.Spinoff]) == 1 {
				related = sql.NullString{String: byKind[calendar.Spinoff][0], Valid: true}
			}

			if err := saveCalendarObservation(ctx, q, extraction, ref, related, observation, filing.date); err != nil {
				return false, err
			}
		}
	}

	return needsReview, nil
}

func resolveCalendarEvent(ctx context.Context, q *dbgen.Queries, filing calendarFiling, key string,
	group []calendar.Observation,
) (calendarEventRef, error) {
	kind := group[0].Kind

	id, err := q.GetEventIDByReconciliationKey(ctx, dbgen.GetEventIDByReconciliationKeyParams{
		Kind: kind, ReconciliationKey: key,
	})
	if err == nil {
		return calendarEventRef{id: id}, nil
	}

	if !errors.Is(err, sql.ErrNoRows) {
		return calendarEventRef{}, err
	}

	var matches []string

	// A shared milestone date can describe distinct events. Use date matching
	// only when the disclosure says it revises an existing event.
	isRevision := false
	day, _ := time.Parse(time.DateOnly, filing.date)

	for _, obs := range group {
		if !obs.Revision {
			continue
		}

		isRevision = true
		args := dbgen.ListMatchingCalendarEventsParams{
			CIK: filing.company.CIK, Kind: obs.Kind, Milestone: obs.Milestone,
			LocalDate: obs.Date, FilingDate: filing.date,
		}

		ids, err := q.ListMatchingCalendarEvents(ctx, args)
		if err != nil {
			return calendarEventRef{}, err
		}

		if len(ids) == 0 {
			args.WindowStart = day.AddDate(0, -6, 0).Format(time.DateOnly)

			ids, err = q.ListMatchingCalendarEvents(ctx, args)
			if err != nil {
				return calendarEventRef{}, err
			}
		}

		for _, id := range ids {
			if !slices.Contains(matches, id) {
				matches = append(matches, id)
			}
		}
	}

	if len(matches) == 1 {
		return calendarEventRef{id: matches[0]}, nil
	}

	digest := sha256.Sum256([]byte(key))
	ref := calendarEventRef{id: hex.EncodeToString(digest[:16]), needsReview: isRevision}

	return ref, q.CreateEvent(ctx, dbgen.CreateEventParams{
		ID: ref.id, Kind: kind, ReconciliationKey: key,
	})
}

func saveCalendarObservation(ctx context.Context, q *dbgen.Queries, extraction int64, event calendarEventRef,
	related sql.NullString, obs calendar.Observation, on string,
) error {
	terms := obs.Terms
	if terms == nil {
		terms = map[string]string{}
	}

	payload, err := json.Marshal(terms)
	if err != nil {
		return err
	}

	args := dbgen.CreateEventObservationParams{
		ExtractionID: extraction, EventID: event.id, RelatedEventID: related,
		Milestone: obs.Milestone, Status: obs.Status, LocalDate: obs.Date, LocalTime: obs.Time,
		TimeZone: obs.Zone, Exchange: obs.Exchange, Evidence: obs.Evidence, Terms: string(payload),
		DocumentSequence: obs.DocumentSequence, DocumentName: obs.Document,
	}
	if obs.Revision {
		args.IsRevision = 1
	}

	if obs.RequiresContext {
		args.IsContextRequired = 1
	}

	id, err := q.CreateEventObservation(ctx, args)
	if err != nil {
		return err
	}

	for _, participant := range obs.Participants {
		if err := q.CreateEventParticipant(ctx, dbgen.CreateEventParticipantParams{
			ObservationID: id, Role: participant.Role, Name: participant.Name, CIK: participant.CIK,
			SearchName: normalizeSearchName(participant.Name), OnDate: on,
		}); err != nil {
			return fmt.Errorf("save calendar participant: %w", err)
		}
	}

	return nil
}
