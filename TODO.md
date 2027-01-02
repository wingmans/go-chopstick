# Work plan

Assign work by number. The [earlier register][done] covers 01–79.
Give new items the next unused number. Keep numbers when moving work.
Use labels such as F44, GO-02a and CLI5 only to trace the original evidence.

This is the completion register from 80 onward. Follow the [handoff][audit]
for each assigned batch. Check an item here only after recording the
decision or verified result in its review. A proposal needs approval
before it changes behavior. Keep SEC wire names and lint only `wsl_v5`.

- [CLI fixes and decisions](#cli-fixes-and-decisions)
- [Go cleanup and baseline](#code-and-test-reviews)
- [Register and ownership](#register-and-ownership)
- [Russell constituents](#russell-constituents)
- [Database and market](#database-and-market)
- [Ingestion and calendar](#ingestion-and-calendar)
- [Testing and taxonomy](#testing-and-taxonomy)
- [Portfolio and exit codes](#in-the-future)

## CLI fixes and decisions

The [functional review][cli7-review] (CLI7) covers all 50 commands.
Keep [cli.txt](cli.txt), help and the [reference][cli-ref] in sync.
Check callers and present each group of decisions together. Record
the maintainer's choices and verify approved edits in the same items.

### Confirmed defects

- [x] 80 · [F44][dates80] · Reject invalid forex sync dates even when
  no pairs match. Check invalid bounds, reversed dates and a valid empty
  selection. Preserve each pair's default start date.
- [x] 81 · [F45][scope81] · Say when historical ownership discovery is
  off in `backfill` and `rebuild edgar` previews. Check omitted, configured
  and explicit dates and selected counts. Run both only with `--noop`.

### Selection and dates

- [x] 82 · [F46][sets82] · Reject a second `--set` on the 13 commands
  that take one set. Keep repeated sets on all five price commands.
- [x] 83 · [Clarify CIK selection][cik83] in help. `--cik` narrows filing
  results and includes extra issuers in Calendar. Check the four issuers
  from [development setup](setup-dev.sh#L252).
- [x] 84 · [Keep forex selection by currency][pairs84]. Unfiltered
  `forex sync` selects all stored pairs. `forex reprocess` replays cached
  XML offline. Constituent sets remain specific to prices in market data.
- [x] 85 · [Compare date options and environment defaults][dates85].
  Keep separate options for a single year, a range, a price bootstrap
  and ownership discovery. Keep current spellings.

### Command structure and recovery

- [x] 86 · [Keep bare group defaults][groups86]. Require explicit actions
  before their flags. Revisit showing help for all groups if implicit
  index refresh or ownership backfill becomes a problem.
- [x] 87 · [Review EDGAR command placement][edgar87]. Keep the current
  paths for `backfill`, `filings`, `parse`, `coverage` and `index`.
- [x] 88 · [Compare downloads and offline work][verbs88]. Keep sync,
  fetch, import, replay and reprocess. Document when `--reprocess`
  can still download missing files.
- [x] 89 · [Keep failure retry and ownership resume][retry89]. Retry
  covers a whole stage even when the preview stops at 500. Resume
  drains pending historical ownership downloads.

### Arguments and flags

- [ ] 90 · Decide when to use positional inputs and named filters. Check
  `constituents import <snapshot>`, alternative file inputs and required
  selectors against the [CLI rules][flags].
- [ ] 91 · Review [conflicting spellings][spellings] and short flags
  `-n`, `-r`, `-y` and `-o`. Check output paths versus formats, database
  options, `forex export -n USD` and both `--dry-run` aliases. Identify
  affected callers before changing any meaning.

### Register decisions

- [ ] 92 · CLI5 · Decide whether `register map-ownership` should write by
  default, use `--noop` for preview and retire `--apply`. The command
  [previews by default][commands]. This change would turn an existing
  preview into a write and needs explicit approval.
- [ ] 93 · CLI6 · Decide whether `register report` should include calendar
  status. Agree on the issuer selection and filing window before combining
  a calendar interval with an `--as-of` security snapshot.

## Code and test reviews

Keep the CLI thin, with Aserto's Topaz as a reference. Test behavior
in the package that owns it. The [technical cleanup][technical] covered
GO-03, GO-02c and GO-04c.

### Report errors

Reproduce each failure on disposable inputs. Verify that callers see
both the original failure and any close failure. Leave borrowed writers
open.

- [ ] 94 · [GO-02a][go39] · Preserve taxonomy JSON file close errors.
- [ ] 95 · [GO-02b][go39] · Preserve ownership status store close errors.
- [ ] 96 · [GO-04a][go41] · Preserve coverage JSON file close errors.
- [ ] 97 · [GO-04b][go41] · Preserve analysis and master index close
  errors in coverage, including when opening the index fails.

### Simpler workflows

- [ ] 98 · [GO-02d][go39] · Remove the ownership import forwarding call
  after checking its callers. Compare preview and output errors.
- [ ] 99 · [GO-02e][go39] · Choose the local parse source once. Compare
  explicit files, indexed input and index-free replay, including previews.
- [ ] 100 · [GO-04d][go41] · Stabilize coverage requests for one issuer
  across forms and years. Compare repeated runs and preserve counts.
- [ ] 101 · [GO-04e][go41] · Remove the redundant statement row assignment.
  Compare normalized output on the existing filing fixtures.

### Module reviews and baseline

- [ ] 102 · Agree on the first module for a readability review. Trace one
  workflow from entry to result against the [Go conventions][go] and
  [test criteria][tests]. Give independent fixes their own numbers.
- [ ] 103 · After the agreed cleanup, record a baseline at a specific
  revision. Compare help, inventory and scripts, run the offline suite
  and `wsl_v5`, and list outstanding findings and skipped checks.

## Register and ownership

Items 104–121 retain their previous scope and priority. Schedule them
separately from the audit cleanup.

- [ ] 104 · R1 · Resolve the SYY issuer conflict (partial)

  On 2026-12-18, Wikipedia listed Sysco Corp (`0000096021`) and the SEC
  ticker directory listed Sysco Holdings Corp (`0002134688`). Both CIKs
  share the 2026-10-06 8-K (`0001104659-26-114079`) and 8-A12B
  (`0001104659-26-114102`). Register rejects conflicting same-day snapshots.

  During development, every change to an existing ticker's CIK requires
  [explicit maintainer approval][cik-approval]. This applies to replay too.

  - Verify the issuer transition and effective date, then obtain approval
    before changing SYY. The filing or official notice must name both
    companies, confirm succession and give the effective date.
  - Resolve the S&P 500 sync conflict and verify that filing and price
    history remain intact.

  The operator handles manual archive corrections and Register rebuilds
  during development.

  See `chop constituents sync --index sp500` on 2026-12-18 and
  [Register snapshot rules](docs/register.md#comparing-snapshots).

- [ ] 105 · R2 · Record index membership dates (postponed)

  - Store official effective dates separately from observation dates.
    See the [Register index plan][s3].

- [ ] 106 · O1 · Verify June and September 2026 ownership coverage (follow-up)

  - Once the SEC archive covers December 31, 2026, refresh the indexes.
  - Recheck the window from June 30, 2026. Run a direct backfill without
    CIK, form or row limits to record the verified interval.
  - Check both quarter reports. Each partial warning should clear only
    when the counts and dates qualify. No replay is needed.

  See [post-replay validation][s5].

- [ ] 107 · O2 · Review legacy ownership forms (postponed)

  - Reassess parsing unstructured Schedule 13D/G filings against the
    [manual backfill and unsupported forms guidance][s4].

## Russell constituents

- [ ] 108 · RU1 · Measure ETF coverage (postponed)

  - Compare IWB and SMMD holdings with authoritative Russell membership
    lists for the same dates.
  - Report missing and extra securities before treating either ETF as
    complete index coverage. See the [Russell plan][s12].

- [ ] 109 · RU2 · Resolve missing and ambiguous CIKs (postponed)

  - Check dated, confirmed Register listings or reviewed identifier
    evidence and record the basis for each match.
  - Retain uncertain rows as unresolved. See the [CIK enrichment note][s13].

- [ ] 110 · RU3 · Compare membership changes (postponed)

  - Separate membership changes from weight and market value changes.
  - Report additions, removals, share-class changes and overlap between
    funds for matching observation dates. See the [Russell plan][s12].

- [ ] 111 · RU4 · Publish validated Russell sets (postponed)

  - Define which reviewed revision to use per date and how to handle
    unresolved holdings.
  - Support offline Register replay using those revisions.
  - Publish validated sets with visible ETF provenance. Exclude unresolved
    CIKs from EDGAR. See the [Russell plan][s12].

## Database and market

- [ ] 112 · M1 · Verify missing trading sessions (design needed)

  - Keep a dated exchange calendar and trusted source for each venue.
  - Check apparent gaps against the calendar and queue repairs.
  - Record verified no-trade exceptions after a second fetch.
    See the [market data guide][s7].

- [ ] 113 · M2 · Define price sync policy (postponed)

  - Decide how sync should handle stale constituent lists and delistings.
  - Decide how to handle missing or invalid prices.
    See the [market data guide][s7].

- [ ] 114 · D1 · Review chart consistency (postponed)

  - Review consistent chart reads during concurrent market sync.
    See the [chart read finding][s6].

- [ ] 115 · D2 · Review catalog consistency (postponed)

  - Check snapshot consistency across polling catalog pages.
    See the [calendar follow-up][catalog].

## Ingestion and calendar

- [ ] 116 · C2 · Expand calendar evidence (postponed)

  - Add supplemental issuer and official event sources. Retain evidence.
  - Compare upcoming earnings for the 19 pilot issuers against their
    published schedules. See the [calendar plan][s2].

- [ ] 117 · C3 · Automate calendar acquisition (postponed)

  - Integrate calendar discovery and acquisition into the continuous
    pipeline. See the [calendar plan][s2].

## Testing and taxonomy

- [ ] 118 · T2 · Coordinate Git history cleanup (postponed)

  - After T1, document the fresh clone or rebase procedure.
  - Coordinate removal of the historical corpus before rewriting shared
    branches. See the [original testing backlog][s8].

- [ ] 119 · X2 · Build the external taxonomy tuner (postponed)

  - Use filing HTML as evidence for deterministic suggestions. Leave the
    registry unchanged.
  - Add a human review step for proposed patches.
    See the [taxonomy tuner plan][s11].

## In the future

- [ ] 120 · PF1 · Design historical portfolio simulation after the audit

  - After the repository audit, review the [portfolio proposal][portfolio]
    and agree on the scope and treatment of later corrections before
    implementing historical simulation.

- [ ] 121 · CLI1 · Review exit code compatibility (postponed)

  - Review script compatibility against the [current CLI rules][s14]
    before changing exit codes.
  - Evaluate the proposed codes of `2` for invalid arguments or
    configuration, `130` for CLI interruption by SIGINT and `143` for
    SIGTERM. Keep graceful service shutdown at `0`.

[go39]: engineering/audits/go-audit-results.md#operator-workflows
[go41]: engineering/audits/go-audit-results.md#filing-packages
[technical]: engineering/audits/repository-audit-results.md#cli-follow-up
[sets82]: engineering/audits/cli-iaudit-findings.md#repeated-sets
[cik83]: engineering/audits/cli-iaudit-findings.md#cik-selection
[pairs84]: engineering/audits/cli-iaudit-findings.md#forex-pair-selection
[dates85]: engineering/audits/cli-iaudit-findings.md#date-selection
[groups86]: engineering/audits/cli-iaudit-findings.md#bare-groups-and-explicit-actions
[edgar87]: engineering/audits/cli-iaudit-findings.md#edgar-command-placement
[verbs88]: engineering/audits/cli-iaudit-findings.md#downloads-and-offline-work
[retry89]: engineering/audits/cli-iaudit-findings.md#failure-retry-and-ownership-resume
[dates80]: engineering/audits/cli-iaudit-findings.md#forex-sync-dates
[scope81]: engineering/audits/cli-iaudit-findings.md#historical-ownership-previews
[spellings]: docs/cli-reference.md#naming-differences
[cli7-review]: engineering/audits/cli-iaudit-findings.md#functional-cli-review
[cli-ref]: docs/cli-reference.md
[done]: engineering/audits/repository-audit-results.md#completion-register
[tests]: engineering/audits/test-audit.md
[go]: engineering/go-rules.md
[commands]: docs/cli-reference.md#previews-and-counts
[cik-approval]: engineering/design-goals.md#conflicting-ticker-assignments
[audit]: engineering/audits/repository-audit-results.md#agent-handoff
[portfolio]: roadmap/portfolio.md
[s2]: roadmap/calendar.md
[s3]: roadmap/register.md
[s4]: docs/ownership-scope.md#load-older-history-explicitly
[s5]: engineering/audits/ownership/ownership-plan.md#post-replay-validation
[s6]: engineering/audits/database-follow-ups.md#new-findings
[catalog]: engineering/audits/database-follow-ups.md#corporate-calendar-follow-up
[s7]: docs/market-inspection.md
[s8]: https://github.com/wingmans/go-chopstick/blob/3040cdd3064ddfa9ee85b77a4a9be141154572f3/.docs/01-overview/todo.md
[s11]: roadmap/taxonomy-tuner.md
[s12]: docs/russel.md
[s13]: zz-Russel.md
[s14]: engineering/cli-rules.md#4-io-signals-and-exit-codes
[flags]: engineering/cli-rules.md#3-kong-and-command-compatibility
