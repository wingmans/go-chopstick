# Remaining work

Each numbered item is one task. Use the checkboxes to track its steps.
See the [audit handoff][audit] for dependencies and verification.

- [Audit completion register][register] and [recovery checks][recovery]
- [Engineering checks][checks] record the remaining diagnostics.
  Keep the SEC wire names and limit lint runs to `wsl_v5` for now.
- [Prices CLI](#prices-cli) and [market data](#database-and-market)
- [Register and ownership](#register-and-ownership)
- [Russell constituents](#russell-constituents)
- [Ingestion and calendar](#ingestion-and-calendar)
- [Testing and taxonomy](#testing-and-taxonomy)
- [CLI exit codes, previews, result counts and replay speed](#in-the-future)

## Prices CLI

### P1. Make price sets discoverable (verified)

See the [Sprint 1 checks][sprint1] and [CLI recheck][decisions].

- [x] Show the repeatable `--set` flag in `chop prices --help`.
- [x] List `sp500`, `nasdaq100`, `russell1000` and `russell2500`.
- [x] Include `chop prices sync --set sp500 --set russell1000` as an example.

### P2. Keep price sync running through CIK conflicts (partial)

- [x] For combined sets, warn about each conflicting ticker, skip it and
      continue syncing the remaining symbols.
- [ ] List skipped tickers in the final summary. They currently appear
      in diagnostics before the summary.
- [x] Check each incoming CIK against the stored mapping, even on separate
      runs. Warn and skip the ticker until the maintainer approves the
      change under [R1](#register-and-ownership).
- [x] Test `sp500` and `russell1000` together and separately in both orders
      using [SYY](#register-and-ownership). Verify issuer metadata survives.
      Follow [M05][registration] before [M04][selection].

## Register and ownership

### R1. Resolve the SYY issuer conflict (partial)

On 2026-12-18, Wikipedia listed Sysco Corp (`0000096021`) and the SEC
ticker directory listed Sysco Holdings Corp (`0002134688`). Both CIKs
share the 2026-10-06 8-K (`0001104659-26-114079`) and 8-A12B
(`0001104659-26-114102`). Register rejects conflicting same-day snapshots.

During development, every change to an existing ticker's CIK requires
[explicit maintainer approval][cik-approval]. This applies to replay too.

- [ ] Verify the issuer transition and effective date, then obtain approval
      before changing SYY.
- [x] Require a filing or official notice naming both companies, confirming
      succession and giving the effective date before treating a CIK change
      as issuer succession.
- [x] Keep rejecting same-day conflicts. Correct the dated archive file
      manually and rebuild Register from the cache during development.
- [ ] Resolve the S&P 500 sync conflict and verify that filing and price
      history remain intact.

See `chop constituents sync --index sp500` on 2026-12-18 and
[Register snapshot rules](docs/register.md#comparing-snapshots).

[cik-approval]: engineering/design-goals.md#conflicting-ticker-assignments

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
      immediately. Verify the automatic batch then resumes.

### I2. Revisit processing retries (verified)

- [x] The [December 29 check][recovery] found a fixed one-minute delay
      in both financial and ownership processing.
- [x] Apply the [A2 retry rule][retry] to remaining temporary failures.
      Verify that delays grow up to a cap and repeatable input defects
      go to the operator for review.

### I3. Keep filing defects open for review

- [x] Apply the [filing review rule][filing-review] to malformed XBRL and
      [broken references][recovery]. Verify that saving and acknowledging
      a message leave the review open until a clean replay or dismissal.
- [x] Verify that dismissal preserves the diagnostic and keeps dependent
      calculations withheld while independently supported figures remain
      visible.

See [Review filings](docs/edgar/index.md#filing-review-and-recovery) for
dismissal, replay and the lifetime of the decision in `analysis.db`.

### I4. Show the source of each annual figure

- [x] Show the [source accession][history] for annual figures. Label
      comparatives and flag catalogued 10-Ks without a local view.
- [x] Test [conflicting figures][conflicts] for the same period. Keep the
      older verified value visible with a warning and both accessions.
- [ ] Exercise the [comparative figures rule][comparatives] with a missing
      2024 10-K and verified 2024 and 2025 revenue in the 2025 10-K. Show
      growth and keep the risk comparison pending until both texts exist.
- [ ] Verify that a dispute about either input withholds dependent growth.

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

- [ ] Replace `golden/10q-2026` with [focused fixtures][corpus].
- [ ] Move broad regression tests to an opt-in cache with pinned accessions
      and checksum verification. See the [original testing backlog][s8].

### T2. Coordinate Git history cleanup (postponed)

- [ ] After T1, document the fresh clone or rebase procedure.
- [ ] Coordinate removal of the historical corpus before rewriting shared
      branches. See the [original testing backlog][s8].

### T3. Strengthen EDGAR end-to-end tests (verified)

[Sprint 1][sprint1] fixed both index callers (M01 and M02). Chunk 05
verified [M03 and TEST-05][validation] with local fixtures. Live
acquisition was outside those checks.

- [x] Update obsolete index invocation flags in [the E2E script][s9].
- [x] Check filing views against [expected accessions][validation]. A count
      alone is insufficient. See the [original testing backlog][s8].

### T4. Review EDGAR workflow tests (verified)

- [x] Apply the [test audit](engineering/audits/test-audit.md) to filing
      selection, processing, persistence and reuse. Leave parser internals
      out of this first pass.
- [x] Check whether a missing expected accession escapes detection when
      unrelated rows already exist. Use a small fixture with independently
      chosen accessions and a known filing value. Feed the result into T3.
- [x] Record [case verdicts][cases] with evidence for each decision. Identify
      which failures need a workflow test before proposing any removals.

### X1. Update taxonomy validation (verified)

- [x] Use `index refresh` with automatic stitching in the
      [validation script][s10]. Pass `--latest` when requested.
- [x] Set the default start year no earlier than 2016.

### X2. Build the external taxonomy tuner (missing)

- [ ] Use filing HTML as evidence for deterministic suggestions. Leave the
      registry unchanged.
- [ ] Add a human review step for proposed patches.
      See the [taxonomy tuner plan][s11].

## In the future

### PF1. Design historical portfolio simulation after the audit

- [ ] After the repository audit, review the [portfolio proposal][portfolio]
      and agree on the scope and treatment of later corrections before
      implementing historical simulation.

### CLI1. Review exit code compatibility (postponed)

- [ ] Review script compatibility against the [current CLI rules][s14]
      before changing exit codes.
- [ ] Evaluate the proposed codes of `2` for invalid arguments or
      configuration, `130` for CLI interruption by SIGINT and `143` for
      SIGTERM. Keep graceful daemon shutdown at `0`.

### CLI2. Standardize preview flags during CLI cleanup

- [ ] Give every command that can preview its work without applying changes
      a `--noop` flag. Account for commands that already use `--dry-run`
      and check existing callers before changing those flags.

### CLI3. End CLI commands with a result count

- [ ] Print a final line with the number of results and what was counted.
- [ ] With `--noop`, show the planned count on the final line whenever it
      can be determined without applying changes.

### CLI4. Investigate ways to speed up `chop parse --reprocess`

Agent handoff for CLI4 only. Read [AGENTS.md](AGENTS.md) and the
[parser guide](docs/edgar/parser-xbrl-reader.md#usage). Start from a
revision containing [the cache scan][replay-scan]. If the code still
requires a master index for replay, report the revision mismatch.

- [ ] Use an isolated temporary `CHOP_DATA_DIR` and local fixtures. Include
      financial filings absent from the master index, repeat filings for
      one issuer and unrelated ownership forms. Initialize the temporary
      analysis database with `chop setup --analysis`.
- [ ] Measure the full replay and separate time spent scanning headers,
      parsing submissions and saving results. Report the fixture size,
      commands, timings and measurement limits.
- [ ] Check which accessions were processed, dividend results and any
      failures. Recommend the smallest change supported by the timings
      and explain how to verify it preserves those results.

Return findings only. Leave the checkout, live data, running services and
active replay untouched. Do not implement optimizations or commit changes.

[replay-scan]: internal/edgar/filing/workflow/reprocess.go

[sprint1]: engineering/audits/repository-audit-results.md#sprint-1--2026-12-28
[decisions]: engineering/audits/cli-iaudit-findings.md#previous-findings-checked
[audit]: engineering/audits/repository-audit-results.md#agent-handoff
[register]: engineering/audits/repository-audit-results.md#completion-register
[checks]: engineering/audits/repository-audit-results.md#engineering-checks
[registration]: engineering/audits/database-follow-ups.md#issuer-identity
[selection]: engineering/audits/repository-audit-results.md#price-selection
[recovery]: engineering/audits/repository-audit-results.md#processing-and-recovery
[history]: engineering/audits/handler-audit-results.md#financial-evidence
[corpus]: engineering/audits/test-audit-results.md#quarterly-corpus
[validation]: engineering/audits/test-audit-results.md#selection-and-persistence
[cases]: engineering/audits/test-audit-results.md#case-verdicts
[portfolio]: roadmap/portfolio.md
[s2]: roadmap/calendar.md
[s3]: roadmap/register.md
[s4]: docs/ownership-scope.md#load-older-history-explicitly
[s5]: engineering/audits/ownership/ownership-plan.md#post-replay-validation
[s6]: engineering/audits/database-follow-ups.md#new-findings
[retry]: engineering/architecture-rules.md#retry-and-recovery
[filing-review]: engineering/architecture-rules.md#filing-review
[comparatives]: engineering/design-goals.md#comparative-figures-in-later-filings
[conflicts]: engineering/design-goals.md#conflicting-figures
[catalog]: engineering/audits/database-follow-ups.md#corporate-calendar-follow-up
[s7]: docs/market-inspection.md
[s8]: https://github.com/wingmans/go-chopstick/blob/3040cdd3064ddfa9ee85b77a4a9be141154572f3/.docs/01-overview/todo.md
[s9]: scripts/edgar-e2e.sh
[s10]: scripts/taxonomy-validation.sh
[s11]: roadmap/taxonomy-tuner.md
[s12]: docs/russel.md
[s13]: zz-Russel.md
[s14]: engineering/cli-rules.md#4-io-signals-and-exit-codes
