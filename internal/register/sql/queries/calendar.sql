-- name: UpsertEventSource :one
INSERT INTO event_sources
    (source, source_key, cik, company, form_type, source_url, raw_path, sha256,
     filing_date, disclosed_on, disclosure_precision)
VALUES
    ('edgar', sqlc.arg(source_key), sqlc.arg(cik), sqlc.arg(company),
     sqlc.arg(form_type), sqlc.arg(source_url), sqlc.arg(raw_path), sqlc.arg(sha256),
     sqlc.arg(filing_date), sqlc.arg(filing_date), 'filing_date')
ON CONFLICT (source, source_key) DO UPDATE
SET cik = excluded.cik, company = excluded.company, form_type = excluded.form_type,
    source_url = excluded.source_url, raw_path = excluded.raw_path, sha256 = excluded.sha256,
    filing_date = excluded.filing_date, disclosed_on = excluded.disclosed_on,
    disclosure_precision = excluded.disclosure_precision
RETURNING id;

-- name: GetCurrentEventExtraction :one
SELECT x.id, x.source_id, x.parser_version, s.sha256
FROM event_sources s
JOIN event_extractions x ON x.source_id = s.id
WHERE s.source = 'edgar' AND s.source_key = sqlc.arg(source_key)
  AND x.outcome != 'failed' AND x.superseded_at IS NULL;

-- name: SupersedeEventExtraction :execrows
UPDATE event_extractions SET superseded_at = sqlc.arg(superseded_at)
WHERE id = sqlc.arg(id) AND superseded_at IS NULL AND outcome != 'failed';

-- name: CreateEventExtraction :one
INSERT INTO event_extractions (source_id, parser_version, processed_at, outcome, diagnostic, correction_reason)
VALUES (sqlc.arg(source_id), sqlc.arg(parser_version), sqlc.arg(processed_at),
    sqlc.arg(outcome), sqlc.narg(diagnostic), sqlc.narg(correction_reason))
RETURNING id;

-- name: UpdateEventExtractionResult :exec
UPDATE event_extractions
SET outcome = sqlc.arg(outcome), diagnostic = sqlc.narg(diagnostic)
WHERE id = sqlc.arg(id);

-- name: ListEventSourceStates :many
SELECT s.source_key, e.outcome, e.diagnostic, e.parser_version
FROM event_sources s
JOIN event_extractions e ON e.id = (
    SELECT MAX(x.id) FROM event_extractions x WHERE x.source_id = s.id
)
WHERE s.source = 'edgar';

-- name: GetEventIDByReconciliationKey :one
SELECT id FROM events WHERE kind = sqlc.arg(kind) AND reconciliation_key = sqlc.arg(reconciliation_key);

-- name: CreateEvent :exec
INSERT INTO events (id, kind, reconciliation_key)
VALUES (sqlc.arg(id), sqlc.arg(kind), sqlc.arg(reconciliation_key))
ON CONFLICT (id) DO NOTHING;

-- name: CreateEventObservation :one
INSERT INTO event_observations
    (extraction_id, event_id, related_event_id, milestone, status, local_date,
     local_time, time_zone, exchange, document_sequence, document_name,
     evidence, terms, is_revision, is_context_required)
VALUES
    (sqlc.arg(extraction_id), sqlc.arg(event_id), sqlc.narg(related_event_id),
     sqlc.arg(milestone), sqlc.arg(status), sqlc.arg(local_date),
     sqlc.arg(local_time), sqlc.arg(time_zone), sqlc.arg(exchange),
     sqlc.arg(document_sequence), sqlc.arg(document_name), sqlc.arg(evidence),
     sqlc.arg(terms), sqlc.arg(is_revision), sqlc.arg(is_context_required))
RETURNING id;

-- name: CreateEventParticipant :exec
INSERT INTO event_participants
    (observation_id, role, name, search_name, cik, entity_id)
VALUES
    (sqlc.arg(observation_id), sqlc.arg(role), sqlc.arg(name),
     sqlc.arg(search_name), sqlc.arg(cik),
     (SELECT CASE WHEN COUNT(DISTINCT a.entity_id) = 1 THEN MIN(a.entity_id) END
      FROM associations a
      WHERE a.cik = sqlc.arg(cik) AND a.status = 'confirmed'
        AND a.valid_from <= sqlc.arg(on_date)
        AND (a.valid_to = '' OR a.valid_to > sqlc.arg(on_date))));

-- name: ListEventObservations :many
SELECT o.*, e.kind, s.source_key, s.company, s.cik, s.form_type, s.source_url,
       s.disclosed_on, s.disclosure_precision, x.processed_at,
       CAST((SELECT json_group_array(json_object('name', p.name, 'cik', p.cik, 'role', p.role))
             FROM event_participants p WHERE p.observation_id = o.id) AS TEXT) AS participants
FROM event_observations o
JOIN events e ON o.event_id = e.id
JOIN event_extractions x ON o.extraction_id = x.id
JOIN event_sources s ON x.source_id = s.id
WHERE (sqlc.arg(event_id) = '' OR o.event_id = sqlc.arg(event_id))
  AND (sqlc.arg(kind) = '' OR e.kind = sqlc.arg(kind))
  AND (sqlc.arg(as_of) = '' OR s.disclosed_on <= sqlc.arg(as_of))
  AND (sqlc.arg(known_at) = '' OR x.processed_at <= sqlc.arg(known_at))
  AND (x.superseded_at IS NULL
       OR (sqlc.arg(known_at) != '' AND x.superseded_at > sqlc.arg(known_at)))
ORDER BY s.disclosed_on, s.source_key, o.id;

-- name: HasCalendarData :one
SELECT EXISTS (SELECT 1 FROM event_extractions WHERE outcome != 'failed');

-- name: ListMatchingCalendarEvents :many
SELECT DISTINCT o.event_id FROM event_observations o
JOIN events e ON e.id = o.event_id
JOIN event_extractions x ON x.id = o.extraction_id
JOIN event_sources s ON s.id = x.source_id
WHERE x.superseded_at IS NULL AND e.kind = sqlc.arg(kind)
  AND s.cik = sqlc.arg(cik)
  AND o.milestone = sqlc.arg(milestone)
  AND o.status IN ('scheduled', 'occurred')
  AND s.disclosed_on <= sqlc.arg(filing_date)
  AND ((CAST(sqlc.arg(local_date) AS TEXT) != '' AND o.local_date = sqlc.arg(local_date))
    OR (CAST(sqlc.arg(window_start) AS TEXT) != '' AND s.disclosed_on >= sqlc.arg(window_start)))
LIMIT 2;
