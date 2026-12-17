# EDGAR corporate calendar

## Summary

The first release covers earnings releases and calls, shareholder meetings,
cash dividends, IPOs, spin-offs, splits, and mergers. Use deterministic Go
parsers and retain the original SEC submissions before extraction. Manage
acquisition and replay through `chop register calendar`. Browse and filter
the event calendar in `chop-web`. Document the calendar tables in
[the Register discussion](register.md).

## Phase 1 · EDGAR acquisition and parser

1. **Inventory.** Scan the retained master index and polling catalog. Start
   with the 19-member `us-gaap` set, plus Unilever (`0000217410`), Magnum
   (`0002071668`), and the repo’s domestic IPO and spin-off examples
   (`0002058707` and `0002132873`). Report indexed, cached, and missing
   submissions by form.
2. **Routine calendar.** Extract earnings releases and calls, shareholder
   meetings, and cash dividend milestones from the current reports, proxy
   notices, and periodic reports already in the calendar pipeline. Replay the
   retained filings for the 19 `us-gaap` issuers to find missed disclosures and
   false positives. Add a form when an identified disclosure requires it.
3. **Corporate actions.** Add the registration and transaction filings in
   the event filter table. Link disclosures from the issuer, its parent,
   and other transaction participants. Ship both event groups together.

The current financial parser accepts `8-K`, `10-K`, and `10-Q` and their
amendments. News already finds registration candidates by form. Give the
calendar its own eligibility rules. Magnum’s registration appears in the
local index as `20FR12B`, and its later `424B4` covers a resale. Both are
fixtures for distinguishing a filing type from the event it describes.
[SEC filing guide][sec-filings] · [Magnum resale prospectus][magnum-resale]

Deduplicate discoveries by accession. Use the existing downloader, request
gate, and raw `.txt` cache. Finalize the complete submission before parsing,
then reuse the envelope reader’s document inventory and byte ranges. Parse
the primary HTML and relevant exhibits with the existing Go HTML dependency.
Use item headings, labeled text, and table rows to extract dates, roles, and
terms. Keep an evidence excerpt and document locator for every claim. Send
ambiguous matches to review. A later LLM layer can diagnose misses and propose
rules for fixture review while production extraction stays deterministic.

## First-release event filters

The website’s **Event type** filter uses these eight categories. Existing
forms include `8-K/A`, `10-K/A`, and `10-Q/A`. Add `6-K/A` and the `/A`
variants of `S-1`, `F-1`, `10-12B`, `20FR12B`, `S-4`, and `F-4` alongside
their base forms.

| Event type | Existing filing pipeline | Add to calendar extraction | Calendar milestones and terms |
| --- | --- | --- | --- |
| Earnings release | `8-K` Item 2.02 and earnings exhibits | `6-K` results disclosures | Announced or actual release date and time when stated, with the fiscal period as context. |
| Earnings call | Call or webcast notices in `8-K` and its exhibits | `6-K` event notices or earnings exhibits | Scheduled call date, time, and zone, plus rescheduling or cancellation when disclosed. |
| Shareholder meeting | `8-K` Item 5.07 for meeting confirmation | `DEF 14A` meeting notices and relevant `6-K` disclosures | Meeting date and time, voting record date, and any disclosed change. |
| Cash dividend | `8-K` declarations and exhibits, with `10-K` and `10-Q` corroboration | `6-K` dividend announcements | Declaration, ex-dividend, record, and payment dates, with amount per share and currency where stated. |
| IPO | `8-K` where it discloses a relevant milestone | `S-1`, `F-1`, and `424B4` for offering terms and pricing | Announced offering, pricing, and first trading when explicitly supported. Verify that the offering is an IPO. |
| Spin-off | Parent `8-K` and its exhibits | `10-12B`, `20FR12B`, and `6-K` | Announcement, record date, distribution, effective date, and first trading by exchange, with the distribution ratio where stated. |
| Stock split | `8-K` and its exhibits, with `10-K` and `10-Q` corroboration | `6-K` for foreign issuer splits and consolidations | Split or consolidation ratio, record and effective dates, and first split-adjusted trading. |
| Merger | `8-K` Items 1.01 and 2.01 and related exhibits | `S-4`, `F-4`, `DEFM14A`, and `6-K` | Announcement or signing, disclosed shareholder approval, closing, and effective date. |

Only create dated milestones when the text or an exhibit supports the date.
Keep scheduled and completed milestones distinct. Registration filings can
serve as leads pending evidence of the transaction and its dates.
[SEC filing guide][sec-filings] · [Form 8-K][sec-form-8k] ·
[Unilever timetable][unilever-timetable]

## Register tables and historical queries

- `event_sources` stores the source and native key, using the accession for
  EDGAR. Keep the source URL, raw cache path, SHA-256, form, filing date, and
  disclosure date with its precision.
- `event_extractions` stores the source ID, parser version, processing time,
  outcome, and diagnostic. A successful outcome marks the accession complete,
  including filings that yield no events or only claims for review.
- `events` stores a stable `id`, event kind, and reconciliation key. Use
  stable anchors such as issuer and fiscal period or a transaction reference
  so rescheduling preserves identity.
- `event_observations` stores the extraction ID, event ID, milestone, status,
  local date, optional time and zone, document locator, quoted evidence, and
  terms such as decimal amounts, currency, or share ratios. Allow a link to a
  related event.
- `event_participants` stores roles attached to observations, reported
  company names and identifiers, and optional foreign keys to Register
  entities, securities, and listings. Keep unresolved parties and
  exchange-level details.

Use `register.db`, the current SQLite schema, named sqlc queries, generated
`dbgen` code, and one transaction per successful extraction. Both sync and
offline replay check completion by accession before opening a raw file or
making a download request. Completed accessions stay complete across parser
updates. Retry failed accessions using the raw cache when available. Preserve
distinct disclosures, apply evidenced amendments and cancellations to the
matching milestone, and surface conflicts for review.

- **SEC disclosure cutoff** (`as_of` URL parameter) reconstructs history
  from currently extracted evidence, including filings imported later. Use
  the SEC filing date as a labeled day-level fallback when a better
  disclosure date is unavailable. [SEC index guidance][sec-index]
- **Local processing cutoff** (`known_at` URL parameter) selects each
  source’s latest successful extraction by that UTC instant. Apply both
  cutoffs when supplied, before resolving revisions and filtering milestone
  dates. Local processing history starts fresh after full database
  recreation and survives ordinary offline reprocessing.

## CLI and web report

- `chop register calendar sync --from DATE [--set NAME] [--cik CIK]` considers
  filings from that date through the latest available filing. Move `--from`
  earlier to extend backfill. Default to `us-gaap` and allow repeatable
  `--cik` to add issuers. Reuse cached files and fetch missing ones for
  accessions that still need processing. `reprocess` uses the same scope
  offline. `status` reports missing, processed, review, and failed filings.
- Add a **Calendar** link on the Register page that opens
  `/register/calendar` in `chop-web`. Keep Register active in the shared
  sidebar. Reuse the app shell, Register’s filter panel, shared table,
  and pagination styles.
- Add optional **Company**, **Event type**, and **From** filters. Company
  matches the displayed company by case-insensitive name prefix or exact
  CIK. Event type uses a select with the supported event kinds. From
  includes milestones on or after the selected local date. Apply filters
  together. Match News’s HTMX pattern so the results update in place,
  filter state stays in the URL, and the form also works with a plain GET.
- Show one row per dated milestone, newest date first with stable pagination.
  Show the company, event type, milestone, status, and local time and zone
  when known. Link the event to its evidence and revisions page. Preserve
  filters when returning to the report. Both views use the latest
  successful extraction by default and accept the two historical cutoffs.

## Acceptance

- Test duplicate discovery, interrupted extraction, offline replay, revised
  dates, cancellations, and a filing imported after its disclosure date.
  Confirm the two cutoffs return different results in that case.
- Test report filters individually and together, including a company matched
  by its reported name and a revised milestone whose date crosses **From**
  when a historical cutoff is applied. Verify full-page and HTMX responses,
  navigation from Register, and filter state across pagination and details.
- Move `--from` earlier and confirm sync and offline replay process only
  incomplete accessions. Verify zero raw file reads, parser calls, and
  download requests for completed accessions, including after a parser
  update.
- Verify the Unilever demerger and consolidation as linked actions with
  separate dates, Magnum’s three exchange-local trading times, and the
  resale exclusion. [Unilever timetable][unilever-timetable] ·
  [Magnum admission notice][magnum-admission]
- Test setup, replay, generated SQL, and the CLI in a temporary data root.

## Step 2 verification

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
  earnings dates cited below are supplemental-source examples for Phase 2.

Ordinary sync and offline replay skip completed accessions, including after
a parser update. Correcting the previously stored observations remains a
separate operation.

## Phase 2 · Supplemental sources and automation

Add investor-relations and other official sources as planned in the
[calendar discussion](../unverified/zzz-corporate-calendar.md). Start with
issuer event
calendars, press releases, and relevant exchange or local regulator notices.
Prefer structured feeds or authorized APIs where available. Use targeted Go
scrapers for issuer pages that publish the needed dates only as HTML.

Prioritize upcoming earnings dates and call times, then meeting and
corporate-action milestones where the EDGAR pilot shows gaps. Retain raw
responses with their source URL and retrieval time. Extract into the same
calendar model and reconcile supplemental disclosures with SEC evidence.
Use Bank of America’s next-quarter date and JPMorgan Chase’s 2027 earnings
schedule and subsequent update as pilot cases. Compare upcoming earnings
coverage across the 19 `us-gaap` issuers against their published schedules.
[Bank of America investor relations][bac-ir] · [JPMorgan Chase update][jpm-ir]

Automate EDGAR discovery and download through the existing pipeline after
the CLI-led release. Use pilot coverage to prioritize additional EDGAR
forms such as `8-A12B`, `EFFECT`, and `25-NSE` for listing and delisting.

[sec-filings]: https://www.sec.gov/search-filings/edgar-search-assistance/using-edgar-research-investments
[sec-form-8k]: https://www.sec.gov/forms/form8-k.pdf
[sec-index]: https://www.sec.gov/search-filings/edgar-search-assistance/accessing-edgar-data
[magnum-resale]: https://www.sec.gov/Archives/edgar/data/2071668/000110465926042683/tm269912-3_424b4.htm
[unilever-timetable]: https://www.sec.gov/Archives/edgar/data/217410/000021741025000064/demergerupdate.htm
[magnum-admission]: https://www.sec.gov/Archives/edgar/data/2071668/000117184325007787/f6k_120825.htm
[bac-plan-filing]: https://www.sec.gov/Archives/edgar/data/70858/0000070858-25-000195.txt
[bac-dividend]: https://www.sec.gov/Archives/edgar/data/70858/0000070858-26-000548.txt
[bac-ir]: https://investor.bankofamerica.com/
[jpm-ir]: https://www.jpmorganchase.com/ir/news/2026/jpmc-updates-2027-earnings-release-date-info
