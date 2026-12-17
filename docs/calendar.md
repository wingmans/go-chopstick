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
submissions through the outbound gateway. Both skip completed accessions
before opening or downloading the submission, even after a parser update.
Empty and review outcomes count as complete. Failures can be retried and
their source metadata refreshed. There is no targeted force option.

Full `chop register reprocess` scans retained submissions across issuers
without the scoped filing-date or set filters. Recreating Register and
replaying retained sources starts a new local processing history.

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

| Table | Contents |
| --- | --- |
| `event_sources` | SEC accession, source URL, retained submission path and hash, and filing and disclosure dates. |
| `event_extractions` | Parser version, processing time, outcome, and any diagnostic for a source. |
| `events` | Stable identity for a corporate event and its reconciliation key. |
| `event_observations` | Dated milestones, status, local time and exchange, terms, related events, and document-level evidence. |
| `event_participants` | Reported companies and roles with optional links to Register entities, securities, and listings. |

Each extraction and its evidence commit together in `register.db`.
[News](news.md) uses a separate candidate filter. Yahoo corporate actions
and [financial dividend observations](edgar/dividends.md) also have
independent sources and processing rules.

## December 2026 pilot

The parser was checked by replaying the 19 `us-gaap` issuers in a temporary
Register from January 2025 through December 14, 2026. Of 701 indexed filings,
700 were cached and replayed with zero failures. The missing filing was
Costco's 2025 proxy `0000909832-25-000159`. The number of 8-K filings flagged
for review fell from 303 to 249. These fixes use the existing calendar forms.

- Chevron's earnings exhibits supplied eight quarterly release dates and
  analyst calls across the two years, including their Central Time clocks.
- Bank of America's 2035 plan expiry yielded no meeting. Its October 2026
  `10-Q` supplied a scheduled December 24 dividend payment and a separate
  October 21 declaration. [Plan filing][bac-plan-filing] ·
  [Dividend filing][bac-dividend]
- Linde's July 28, 2026 meeting reconciled to `Occurred` with the 13:00 time
  from the proxy. The April 28 voting record date carried no time.
- After December 14, 2026, the replay surfaced one dated calendar row, the
  Bank of America dividend payment. The Bank of America and JPMorgan Chase
  earnings dates were examples for supplemental research.

The [pilot notes](../zDocs/archive/corp-cal.md) describe issuer calendars,
press releases and exchange or regulator notices as possible sources for
gaps in upcoming dates. The proposed comparison uses [Bank of America][bac-ir]
and [JPMorgan Chase][jpm-ir] schedules, retaining source URLs, retrieval
times and raw responses for reproducible reconciliation. This work is
[postponed](../TODO.md#ingestion-and-calendar).

[unilever-timetable]: https://www.sec.gov/Archives/edgar/data/217410/000021741025000064/demergerupdate.htm
[magnum-admission]: https://www.sec.gov/Archives/edgar/data/2071668/000117184325007787/f6k_120825.htm
[bac-plan-filing]: https://www.sec.gov/Archives/edgar/data/70858/0000070858-25-000195.txt
[bac-dividend]: https://www.sec.gov/Archives/edgar/data/70858/0000070858-26-000548.txt
[bac-ir]: https://investor.bankofamerica.com/
[jpm-ir]: https://www.jpmorganchase.com/ir/news/2026/jpmc-updates-2027-earnings-release-date-info
