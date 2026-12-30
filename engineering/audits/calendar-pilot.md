# Calendar evidence

## Parser corrections on December 30

**24 · C1 · 2026-12-30.** At `89e5bc9`, the [replay regression][replay24]
kept August 11 from an older parser although the original 8-K said
August 10. The [pending check][pending24] now includes earlier calendar
parser versions. A changed submission failed without replacing the old
result. Retrying with the original restored August 10. A `known_at`
cutoff before the correction still returned August 11.

The [transaction][write24] closes the prior extraction and stores the
new evidence at one timestamp. A forced observation insert failure left
the old rows intact. The [report query][read24] selects the evidence
valid at the cutoff. Current revision matching excludes superseded dates.

In a temporary set of 1,000 filings, replay selected all 500 earlier
versions, including 100 empty and 200 review outcomes. The next replay
selected zero. A separate full Register replay restored SEC snapshots,
filing profiles, calendar evidence and 101 Nasdaq-100 index members.
Repeating it preserved the history and unrelated records. Status and
both scoped previews agreed on the pending work.

The build, sqlc regeneration and compile, `wsl_v5` and 495 tests in 54
packages passed. Five opt-in or local-data tests skipped. Calendar help
matched the original. All checks used disposable stores and fixtures.
No live acquisition, service changes or application database reset.

[replay24]: ../../internal/register/calendar_test.go#L146
[pending24]: ../../internal/register/calendar_sync.go#L171
[write24]: ../../internal/register/calendar_write.go#L24
[read24]: ../../internal/register/sql/queries/calendar.sql#L92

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

The [proposals](../../roadmap/calendar.md) describe issuer calendars,
press releases and exchange or regulator notices as possible sources for
gaps in upcoming dates. The proposed comparison uses [Bank of America][bac-ir]
and [JPMorgan Chase][jpm-ir] schedules, retaining source URLs, retrieval
times and raw responses for reproducible reconciliation. This work is
[postponed](../../TODO.md#ingestion-and-calendar).

[bac-plan-filing]: https://www.sec.gov/Archives/edgar/data/70858/0000070858-25-000195.txt
[bac-dividend]: https://www.sec.gov/Archives/edgar/data/70858/0000070858-26-000548.txt
[bac-ir]: https://investor.bankofamerica.com/
[jpm-ir]: https://www.jpmorganchase.com/ir/news/2026/jpmc-updates-2027-earnings-release-date-info

## Storage in Register

| Table | Contents |
| --- | --- |
| `event_sources` | SEC accession, source URL, retained submission path and hash, and filing and disclosure dates. |
| `event_extractions` | Parser version, processing time, supersession time, correction reason, outcome and diagnostic for a source. |
| `events` | Stable identity for a corporate event and its reconciliation key. |
| `event_observations` | Dated milestones, status, local time and exchange, terms, related events, and document-level evidence. |
| `event_participants` | Reported companies and roles with optional links to Register entities, securities, and listings. |
