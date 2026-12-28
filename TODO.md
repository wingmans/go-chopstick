# Remaining work

## Ingestion and calendar

- **missing** — Prioritize queued interactive downloads while preserving
  serial acquisition and SEC pacing. Finish the active download, serve GUI
  requests in arrival order, then resume automatic downloads. Verify that
  a request during a batch runs next and cached filings open immediately.
  Source [`zDocs/priority-queue.md`][s1]
- **postponed** — Add supplemental issuer and official event sources with
  retained evidence. Compare upcoming earnings for the 19 pilot issuers
  against their published schedules.
  Source [`zDocs/corp-cal.md`][s2]
- **postponed** — Integrate calendar discovery and acquisition into the
  continuous pipeline.
  Source [`zDocs/corp-cal.md`][s2]
- **partial** — Provide a controlled way to correct previously completed
  extractions without recreating Register.
  Source [`zDocs/corp-cal.md`][s2]

## Register and ownership

- **partial** — Resolve the S&P 500 sync conflict for `SYY`. On 2026-12-18
  Wikipedia listed Sysco Corp (`0000096021`) and the SEC ticker directory
  listed Sysco Holdings Corp (`0002134688`). Both CIKs share the 2026-10-06
  8-K (`0001104659-26-114079`) and 8-A12B (`0001104659-26-114102`).
  Verify the issuer transition and effective date before changing the CIK.
  Define how to distinguish succession from ticker reuse, preserve filing
  and price history, and handle a correction when that date already has a
  snapshot. Register currently rejects conflicting same-day snapshots.
  Source `chop constituents sync --index sp500` on 2026-12-18 and
  [Register snapshot rules](docs/register.md#comparing-snapshots)
- **postponed** — Record official index membership effective dates
  separately from observation dates.
  Source [`zDocs/plan-register-indexes.md`][s3]
- **postponed** — Reassess legacy unstructured Schedule 13D/G parsing.
  See [manual backfill and unsupported forms][s4].
- **follow-up** — When the SEC archive covers December 31, refresh the
  indexes and recheck ownership from June 30. Use a direct backfill
  without CIK, form or row limits to record the verified interval.
  Confirm both quarter reports clear the partial warning only when the
  counts and dates qualify. See [post-replay validation][s5].
- **pending** — Finish the remaining [ownership review](ownership-review.md)
  items in order.

  6. Test recovery if a retry succeeds but clearing its failure record fails.
  7. Preserve errors when closing resources.

## Russell constituents

- **postponed** — Check the IWB and SMMD holdings against an authoritative
  dated Russell membership source. Report missing and extra securities
  before treating either ETF as complete index coverage.
  Source [Russell plan][s12]
- **postponed** — Resolve ambiguous or missing CIKs using dated, confirmed
  Register listings or reviewed identifier evidence. Record the evidence
  and retain unresolved rows when a match remains uncertain.
  Source [CIK enrichment note][s13]
- **postponed** — Compare membership separately from weights and market
  values. Report additions, removals, share-class changes and overlap
  between the two funds for matching observation dates.
  Source [Russell plan][s12]
- **postponed** — Define how to select a reviewed revision for each date
  and handle unresolved holdings. Then support offline Register replay
  and publish validated Russell sets.
  Keep proxy provenance visible and exclude unresolved CIKs from EDGAR.
  Source [Russell plan][s12]

## Database and market

- **postponed** — Revisit consistent market chart reads during concurrent
  synchronization.
  Source [`zDocs/audit/zzz-database-follow-ups.md`][s6]
- **postponed** — Revisit snapshot consistency across polling catalog
  pagination.
  Source [`zDocs/audit/zzz-database-follow-ups.md`][s6]
- **missing** — Validate missing sessions against trusted exchange
  calendars. Keep a dated calendar and source for each venue. Queue
  repairs and record verified no-trade exceptions after a second fetch.
  Source [`docs/market-inspection.md`][s7]

## Testing and taxonomy

- **partial** — Replace the `golden/10q-2026` corpus with focused
  fixtures. Move broad regression tests to an opt-in cache with pinned
  accessions and checksum verification.
  Source [`.docs/01-overview/todo.md`][s8]
- **postponed** — Coordinate removal of the large historical fixture corpus
  from Git history after replacement. Document the fresh clone or rebase
  procedure before rewriting shared branches.
  Source [`.docs/01-overview/todo.md`][s8]
- **partial** — Strengthen E2E expected-set validation and update obsolete
  index invocation flags. Check expected accessions instead of accepting
  any nonempty set of filing views.
  Source [`.docs/01-overview/todo.md`][s8]
  and [`scripts/edgar-e2e.sh`][s9]
- **partial** — Align the validation script with the current index CLI.
  Use `index refresh` with automatic stitching, `--latest` when requested,
  and a default start year no earlier than 2016.
  Source [`scripts/taxonomy-validation.sh`][s10]
- **missing** — Build the external evidence-based tuner and human-reviewed
  patch workflow. Use filing HTML for supporting evidence and generate
  deterministic suggestions without changing the registry.
  Source [`.docs/05-taxonomy/taxonomy-tuner.md`][s11]

## IN THE FUTURE

- **postponed** — Review script compatibility before changing exit codes.
  The proposal uses `2` for invalid arguments or configuration, `130` for
  CLI interruption by SIGINT and `143` for SIGTERM. Keep graceful daemon
  shutdown at `0`.
  See the [current CLI exit-code rules][s14].
- **postponed** — Design how price sync should handle stale constituent
  lists, delistings, and missing or invalid prices.
  Source [Market data guide][s7]

[s1]: zDocs/archive/priority-queue.md
[s2]: zDocs/archive/corp-cal.md
[s3]: zDocs/archive/plan-register-indexes.md
[s4]: docs/ownership-scope.md#load-older-history-explicitly
[s5]: ownership-plan.md#post-replay-validation
[s6]: zDocs/archive/audit/zzz-database-follow-ups.md
[s7]: docs/market-inspection.md
[s8]: https://github.com/wingmans/go-chopstick/blob/3040cdd3064ddfa9ee85b77a4a9be141154572f3/.docs/01-overview/todo.md
[s9]: scripts/edgar-e2e.sh
[s10]: scripts/taxonomy-validation.sh
[s11]: zDocs/unverified/taxonomy-tuner.md
[s12]: russel.md
[s13]: zz-Russel.md
[s14]: docs/cli-rules.md#4-io-signals-and-exit-codes
