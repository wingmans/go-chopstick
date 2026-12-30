# EDGAR corporate calendar

## Inventory, replay, and sync

Provision `register.db` through [Register setup](register.md). The scoped
commands require `--from YYYY-MM-DD` and a named constituent file under
`data/sets/`. The default set is `us-gaap`. Repeat `--cik` to include
additional issuers. The date is the first **filing date** to consider.

```sh
./bin/chop register calendar status --from 2026-01-01
./bin/chop register calendar reprocess --from 2026-01-01 --set us-gaap
./bin/chop register calendar sync --from 2026-01-01 \
  --cik 0000217410 --cik 0002071668
```

The scoped commands merge available records from the retained master
index and polling catalog by accession, preferring index metadata. At
least one source must be available. Status checks file presence and
reports indexed, cached, missing, processed, empty, review, and failed
counts by form, with available diagnostics.

`reprocess` uses local files only. `sync` downloads missing pending
submissions through the outbound gateway. Full `chop register reprocess`
scans retained submissions across issuers without the scoped filing-date
or set filters.

## Parser corrections

Calendar replay and sync skip completed extractions made by the current
calendar parser. A parser version change makes earlier results pending
again, including empty and review outcomes. Calendar status and scoped
previews include them in the pending counts.

Register checks the submission against its original SHA-256. A successful
extraction replaces the previous result in the same transaction that
stores the new evidence. Register retains both versions and records the
parser change and time. If the file differs or extraction fails, the
earlier report stays available and the filing remains pending for retry.

Use `known_at` to see what Register reported before a correction. The
filing's disclosure date stays the same.

Older Register databases need a one-time [recreation and replay][reset].
Recreation starts a fresh processing history. Later parser changes use
ordinary replay.

[reset]: register.md#securities-register

## Reading the report

Open **Register → Calendar** at `/register/calendar`. Filter by displayed
company name prefix or exact CIK, event type, and earliest **local event
date**. Results show dated milestones newest first. Open an event for its
filing evidence and earlier disclosures.

Two optional URL parameters let you reconstruct a report. Both apply before
resolving revisions and filtering milestone dates.

- `as_of=2026-12-14` includes disclosures through that day, including those
  imported later. A filing date may supply day-level evidence.
- `known_at=2026-12-14T23:59:59Z` limits extractions by processing time in
  this database. Supply an RFC 3339 instant with a zone. Register converts
  it to UTC. Combine both parameters to restrict both timelines.

## Extraction and evidence

The [calendar parser](../internal/edgar/calendar/calendar.go) reads selected
documents and exhibits from raw submissions. Form eligibility covers 8-K,
10-K, 10-Q, 6-K, 20-F, 40-F, S-1, F-1, 10-12B, 20FR12B, S-4, F-4 and their
amendments, plus DEF 14A, DEFM14A and 424B4. A form match alone establishes
no milestone. For example, a resale prospectus can mention an earlier IPO.

| Event | Examples of evidence sought |
| --- | --- |
| Earnings release | Announced or actual release date and fiscal period |
| Earnings call | Call or webcast date, clock time and zone |
| Shareholder meeting | Meeting date and voting record date |
| Cash dividend | Declaration, ex-dividend, record and payment dates |
| IPO | Announcement, pricing and first trading |
| Spin-off | Announcement, record, distribution, effectiveness and venue-specific trading |
| Stock split | Record, effective and split-adjusted trading dates |
| Merger | Signing, approval, closing and effectiveness |

The [rules](../internal/edgar/calendar/rules.go) distinguish scheduled,
occurred, postponed, cancelled, and review observations. Register matches
the reconciliation key first. For revisions, a date match must resolve
unambiguously or the observation needs review. A parent consolidation and
a spin-off distribution can be linked while retaining distinct milestones.
See the [Unilever timetable][unilever-timetable] and
[Magnum admission notice][magnum-admission].

Each extraction and its evidence commit together in `register.db`.
[News](news.md) uses a separate candidate filter. Yahoo corporate actions
and [financial dividend observations](edgar/dividends.md) also have
independent sources and processing rules.

See the [December 2026 pilot](../engineering/audits/calendar-pilot.md)
for examples of reconciled dates and outstanding evidence gaps.

[unilever-timetable]: https://www.sec.gov/Archives/edgar/data/217410/000021741025000064/demergerupdate.htm
[magnum-admission]: https://www.sec.gov/Archives/edgar/data/2071668/000117184325007787/f6k_120825.htm
