# Remaining work

Use the [audit handoff][audit] for assigned chunks. The [verified tasks][done]
link to the checks for completed work. Keep SEC wire names intact and limit
lint to `wsl_v5` for now.

- [Code and test reviews](#code-and-test-reviews)
- [Register and ownership](#register-and-ownership)
- [Russell constituents](#russell-constituents)
- [Database and market](#database-and-market)
- [Ingestion and calendar](#ingestion-and-calendar)
- [Testing and taxonomy](#testing-and-taxonomy)
- [Portfolio and CLI decisions](#in-the-future)

## Code and test reviews

Use the [test criteria][tests] and [Go conventions][go] for the remaining
technical reviews. Keep the CLI thin, with Aserto's Topaz as a reference.
Test behavior in the package that owns it. Skip tests that only check
argument forwarding.

### GO-02. Operator workflows

- [ ] Preserve close failures in taxonomy JSON reports and ownership status
      ([GO-02a–b][go39]).
- [x] Use the SEC filter for taxonomy year bounds ([GO-02c][go39]).
- [ ] Review the ownership wrapper and local parsing dispatch
      ([GO-02d–e][go39]).

### GO-03. Command handlers

- [x] Review the unused Kong variables, repeated stage checks and process
      configuration ([GO-03a–c][go40]).
- [x] Review forex reporting and the CLI test capture helper
      ([GO-03d–e][go40]).

### GO-04. Filing packages

- [ ] Preserve output, index and analysis store close errors in filing
      coverage reports ([GO-04a–b][go41]).
- [x] Derive coverage years from the SEC filter ([GO-04c][go41]).
- [ ] Review the order of acquisition requests ([GO-04d][go41]).
- [ ] Remove the redundant statement row assignment ([GO-04e][go41]).

## Register and ownership

### R1. Resolve the SYY issuer conflict (partial)

On 2026-12-18, Wikipedia listed Sysco Corp (`0000096021`) and the SEC
ticker directory listed Sysco Holdings Corp (`0002134688`). Both CIKs
share the 2026-10-06 8-K (`0001104659-26-114079`) and 8-A12B
(`0001104659-26-114102`). Register rejects conflicting same-day snapshots.

During development, every change to an existing ticker's CIK requires
[explicit maintainer approval][cik-approval]. This applies to replay too.

- [ ] Verify the issuer transition and effective date, then obtain approval
      before changing SYY. The filing or official notice must name both
      companies, confirm succession and give the effective date.
- [ ] Resolve the S&P 500 sync conflict and verify that filing and price
      history remain intact.

The operator handles manual archive corrections and Register rebuilds
during development.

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

### M1. Verify missing trading sessions (design needed)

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

### C2. Expand calendar evidence (postponed)

- [ ] Add supplemental issuer and official event sources. Retain evidence.
- [ ] Compare upcoming earnings for the 19 pilot issuers against their
      published schedules. See the [calendar plan][s2].

### C3. Automate calendar acquisition (postponed)

- [ ] Integrate calendar discovery and acquisition into the continuous
      pipeline. See the [calendar plan][s2].

## Testing and taxonomy

### T2. Coordinate Git history cleanup (postponed)

- [ ] After T1, document the fresh clone or rebase procedure.
- [ ] Coordinate removal of the historical corpus before rewriting shared
      branches. See the [original testing backlog][s8].

### X2. Build the external taxonomy tuner (postponed)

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
      SIGTERM. Keep graceful service shutdown at `0`.

### CLI5. Align `chop register map-ownership` with the preview convention

Changing a preview into a write requires explicit approval.

- [ ] Apply verified mappings by default and use `--noop` (`-n`) to
      preview. Retire `--apply`. Check existing callers first because
      the [current command][commands] previews when run without flags.

### CLI6. Review calendar status in `chop register report`

- [ ] Decide whether to include a summary of `chop register calendar status`
      alongside security coverage. Consider which filing dates and issuers
      the summary would cover.

### CLI7. Review CLI consistency and syntax

The [functional review][cli7-review] records F44–F46 and the decisions
awaiting approval.

- [ ] After maintainer sign-off on the [technical CLI cleanup][cli-review],
      review the commands, their help and the [CLI reference][cli-ref]
      from the operator's perspective. Compare command names, argument
      order, flag names, shorthand and defaults across similar operations.
      Include the preview convention in CLI5. Present proposed changes and
      their impact on existing callers for approval before implementation.

[go39]: engineering/audits/go-audit-results.md#operator-workflows
[go40]: engineering/audits/cli-iaudit-findings.md#command-handlers
[go41]: engineering/audits/go-audit-results.md#filing-packages
[cli-review]: engineering/audits/cli-iaudit-findings.md#december-29-recheck
[cli7-review]: engineering/audits/cli-iaudit-findings.md#functional-cli-review
[cli-ref]: docs/cli-reference.md
[done]: engineering/audits/repository-audit-results.md#backlog-reconciliation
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
