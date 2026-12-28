# Remaining work

Each numbered item is one task. Use the checkboxes to track its steps.

- [Engineering documentation cleanup](cleanup-plan.md)
- [Prices CLI](#prices-cli) and [market data](#database-and-market)
- [Register and ownership](#register-and-ownership)
- [Russell constituents](#russell-constituents)
- [Ingestion and calendar](#ingestion-and-calendar)
- [Testing and taxonomy](#testing-and-taxonomy)
- [CLI exit codes](#in-the-future)

## Prices CLI

### P1. Make price sets discoverable (follow-up)

- [ ] Show the repeatable `--set` flag in `chop prices --help`.
- [ ] List `sp500`, `nasdaq100`, `russell1000` and `russell2500`.
- [ ] Include `chop prices sync --set sp500 --set russell1000` as an example.

### P2. Keep price sync running through CIK conflicts (follow-up)

- [ ] For combined sets, warn about each conflicting ticker, skip it and
      continue syncing the remaining symbols.
- [ ] List skipped tickers in the final summary.
- [ ] For separate runs, guard against silently replacing a stored CIK
      when a later set supplies a different one.
- [ ] Test `sp500` and `russell1000` together and separately in both orders
      using [SYY](#register-and-ownership). Verify issuer metadata survives.

## Register and ownership

### R1. Resolve the SYY issuer conflict (partial)

On 2026-12-18, Wikipedia listed Sysco Corp (`0000096021`) and the SEC
ticker directory listed Sysco Holdings Corp (`0002134688`). Both CIKs
share the 2026-10-06 8-K (`0001104659-26-114079`) and 8-A12B
(`0001104659-26-114102`). Register rejects conflicting same-day snapshots.

- [ ] Verify the issuer transition and effective date before changing SYY.
- [ ] Define how to distinguish issuer succession from ticker reuse.
- [ ] Decide how to correct a date that already has a snapshot.
- [ ] Resolve the S&P 500 sync conflict and verify that filing and price
      history remain intact.

See `chop constituents sync --index sp500` on 2026-12-18 and
[Register snapshot rules](docs/register.md#comparing-snapshots).

### R2. Record index membership dates (postponed)

- [ ] Store official effective dates separately from observation dates.
      See the [Register index plan][s3].

### O1. Verify June and September 2026 ownership coverage (follow-up)

- [ ] Once the SEC archive covers December 31, 2026, refresh the indexes.
- [ ] Recheck the window from June 30, 2026. Run a direct backfill without
      CIK, form or row limits to record the verified interval.
- [ ] Check both quarter reports. Each partial warning should clear only
      when the counts and dates qualify. No replay is needed.

See [post-replay validation][s5].

### O2. Review legacy ownership forms (postponed)

- [ ] Reassess parsing unstructured Schedule 13D/G filings against the
      [manual backfill and unsupported forms guidance][s4].

## Russell constituents

### RU1. Measure ETF coverage (postponed)

- [ ] Compare IWB and SMMD holdings with authoritative Russell membership
      lists for the same dates.
- [ ] Report missing and extra securities before treating either ETF as
      complete index coverage. See the [Russell plan][s12].

### RU2. Resolve missing and ambiguous CIKs (postponed)

- [ ] Check dated, confirmed Register listings or reviewed identifier
      evidence and record the basis for each match.
- [ ] Retain uncertain rows as unresolved. See the [CIK enrichment note][s13].

### RU3. Compare membership changes (postponed)

- [ ] Separate membership changes from weight and market value changes.
- [ ] Report additions, removals, share-class changes and overlap between
      funds for matching observation dates. See the [Russell plan][s12].

### RU4. Publish validated Russell sets (postponed)

- [ ] Define which reviewed revision to use per date and how to handle
      unresolved holdings.
- [ ] Support offline Register replay using those revisions.
- [ ] Publish validated sets with visible ETF provenance. Exclude unresolved
      CIKs from EDGAR. See the [Russell plan][s12].

## Database and market

### M1. Verify missing trading sessions (missing)

- [ ] Keep a dated exchange calendar and trusted source for each venue.
- [ ] Check apparent gaps against the calendar and queue repairs.
- [ ] Record verified no-trade exceptions after a second fetch.
      See the [market data guide][s7].

### M2. Define price sync policy (postponed)

- [ ] Decide how sync should handle stale constituent lists and delistings.
- [ ] Decide how to handle missing or invalid prices.
      See the [market data guide][s7].

### D1. Review chart consistency (postponed)

- [ ] Review consistent chart reads during concurrent market sync.
      See the [chart read finding][s6].

### D2. Review catalog consistency (postponed)

- [ ] Check snapshot consistency across polling catalog pages.
      See the [calendar follow-up][catalog].

## Ingestion and calendar

### I1. Prioritize interactive downloads (missing)

- [ ] Finish the active download, then serve queued GUI requests in arrival
      order before resuming automatic downloads. Keep acquisition serial
      and preserve SEC pacing.
- [ ] Verify a request during a batch runs next and cached filings open
      immediately. See the [queue plan][s1].

### C1. Correct completed calendar extractions (partial)

- [ ] Provide a controlled correction path that preserves Register.
      See the [calendar plan][s2].

### C2. Expand calendar evidence (postponed)

- [ ] Add supplemental issuer and official event sources. Retain evidence.
- [ ] Compare upcoming earnings for the 19 pilot issuers against their
      published schedules. See the [calendar plan][s2].

### C3. Automate calendar acquisition (postponed)

- [ ] Integrate calendar discovery and acquisition into the continuous
      pipeline. See the [calendar plan][s2].

## Testing and taxonomy

### T1. Replace the large fixture corpus (partial)

- [ ] Replace `golden/10q-2026` with focused fixtures.
- [ ] Move broad regression tests to an opt-in cache with pinned accessions
      and checksum verification. See the [original testing backlog][s8].

### T2. Coordinate Git history cleanup (postponed)

- [ ] After T1, document the fresh clone or rebase procedure.
- [ ] Coordinate removal of the historical corpus before rewriting shared
      branches. See the [original testing backlog][s8].

### T3. Strengthen EDGAR end-to-end tests (partial)

- [ ] Update obsolete index invocation flags in [the E2E script][s9].
- [ ] Check filing views against expected accessions. A nonempty result
      alone is insufficient. See the [original testing backlog][s8].

### T4. Review EDGAR workflow tests (follow-up)

- [ ] Apply the [test audit](engineering/audits/test-audit.md) to filing
      selection, processing, persistence and reuse. Leave parser internals
      out of this first pass.
- [ ] Check whether a missing expected accession escapes detection when
      unrelated rows already exist. Use a small fixture with independently
      chosen accessions and a known filing value. Feed the result into T3.
- [ ] Record keep, rewrite and delete recommendations with evidence. Identify
      which failures need a workflow test before proposing any removals.

### X1. Update taxonomy validation (partial)

- [ ] Use `index refresh` with automatic stitching in the
      [validation script][s10]. Pass `--latest` when requested.
- [ ] Set the default start year no earlier than 2016.

### X2. Build the external taxonomy tuner (missing)

- [ ] Use filing HTML as evidence for deterministic suggestions. Leave the
      registry unchanged.
- [ ] Add a human review step for proposed patches.
      See the [taxonomy tuner plan][s11].

## In the future

### CLI1. Review exit code compatibility (postponed)

- [ ] Review script compatibility against the [current CLI rules][s14]
      before changing exit codes.
- [ ] Evaluate the proposed codes of `2` for invalid arguments or
      configuration, `130` for CLI interruption by SIGINT and `143` for
      SIGTERM. Keep graceful daemon shutdown at `0`.

[s1]: zDocs/archive/priority-queue.md
[s2]: zDocs/archive/corp-cal.md
[s3]: zDocs/archive/plan-register-indexes.md
[s4]: docs/ownership-scope.md#load-older-history-explicitly
[s5]: docs/ownership-plan.md#post-replay-validation
[s6]: engineering/audits/database-follow-ups.md#new-findings
[catalog]: engineering/audits/database-follow-ups.md#corporate-calendar-follow-up
[s7]: docs/market-inspection.md
[s8]: https://github.com/wingmans/go-chopstick/blob/3040cdd3064ddfa9ee85b77a4a9be141154572f3/.docs/01-overview/todo.md
[s9]: scripts/edgar-e2e.sh
[s10]: scripts/taxonomy-validation.sh
[s11]: zDocs/unverified/taxonomy-tuner.md
[s12]: docs/russel.md
[s13]: zz-Russel.md
[s14]: engineering/cli-rules.md#4-io-signals-and-exit-codes
