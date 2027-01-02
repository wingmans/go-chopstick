# CLI audit results

## January 2 command structure and recovery

The [work plan][syntax-task] continues the [functional review][review82]
under the [CLI procedure][syntax-procedure]. Verification used a local
clone with application data, settings, credentials and external network
access blocked.

### Bare groups and explicit actions

**86 · CLI7 · 2027-01-02 · Verified.** Kept the 14 bare groups as they
were at `277d7ef`. Two [show help][help86], eight require an action and
four select a default. Revisit help for all groups if implicit
[index refresh][index86] or [ownership backfill][ownership86] risks
starting work when the caller expects help.

The [compatibility rule][syntax-flags] now requires an explicit action
before its flags. Use `index refresh --latest`,
`ownership backfill --from-year 2025`, [`doctor check --set sp500`][doctor86]
and [`failures list --limit 10`][list86]. Place shared doctor flags after
`check` or `repair`. Updated [setup][syntax-doctor], [hints][hints86]
and examples. Make, Air and scripts had no other affected calls.
External callers using shortcuts must add the action.

Before dispatch, all 31 flag cases selected a default at baseline.
All 31 now fail without an action and pass with one. All 72 checks
passed. Compared 119 invocations including global flags, invalid input
and worker help (F28). All 65 help pages matched the inventory. Only
the three doctor pages changed.

The binary rejected the old shortcuts. Doctor check and both repair
previews kept the selected set and database path, reported missing
stores and left fixtures unchanged. Six startup and doctor tests,
`bash -n setup-dev.sh` and `wsl_v5` passed. No live setup or repair ran.

[help86]: ../../cmd/chop/main.go#L150
[index86]: ../../cmd/chop/index.go#L17
[ownership86]: ../../cmd/chop/ownership.go#L15
[doctor86]: ../../cmd/chop/doctor.go#L11
[list86]: ../../cmd/chop/status.go#L17
[hints86]: ../../internal/operator/maintenance/setup.go#L356

### EDGAR command placement

**87 · CLI7 · 2027-01-02 · Reviewed at `6e2f050`.** No findings.
Keep the current paths. [Setup][syntax-backfill] uses the full
[backfill pipeline][pipeline87] across ingest and processing.
The [EDGAR][syntax-e2e] and [taxonomy][syntax-tax] scripts run individual
steps. [Index maintenance][index87] already groups refresh, import and
status. Each filing command has a distinct input or result.

Three synthetic filings were indexed. The cache held one of them and
one additional filing. [Filings][filings87] selected three, [parse][parse87]
selected one and `parse --reprocess` selected two. An explicit file
selected one. [Coverage][coverage87] reported three expected, zero parsed
and two missing. Backfill selected one issuer and index refresh listed
the requested quarter.

All seven previews matched before and after documentation changes.
Checked 12 invocations before dispatch, 10 focused tests, 65 help pages
and Bash syntax for all three scripts. No scripts, live pipeline or
index import ran.

[pipeline87]: ../../internal/operator/maintenance/backfill.go#L20
[index87]: ../../cmd/chop/index.go#L42
[filings87]: ../../internal/edgar/filing/workflow/workflow.go#L21
[parse87]: ../../internal/edgar/filing/workflow/local.go#L65
[coverage87]: ../../internal/edgar/filing/report/report.go#L90

### Downloads and offline work

**88 · CLI7 · 2027-01-02 · Reviewed at `d9a91ad`.** No findings.
Compared the [inputs and outputs][verbs88] of 14 commands and the
three `--reprocess` flags. Keep the current verbs.

- [Price fetch][batch88] handles one batch. Sync can repeat it. Both
  can recover CSVs before requesting prices. [Forex sync][rates88]
  restores retained observations before requesting missing dates.
- [Constituent import][snapshot88] applies one reviewed snapshot locally.
  [Index import][import88] submits a request to ingest.
  [Russell sync][funds88] archives holdings outside Register.
- [Register reprocess][register88] selected five sources or one with
  `--source=sic-codes`. [Calendar][calendar88] had three pending filings,
  one available offline. Calendar reprocess and [ownership replay][replay88]
  reuse completed results for the current parser. The `--reprocess` flag
  forces another parse. Of the three commands with that flag, only
  `parse` always stays offline.

All 18 previews matched before and after the documentation update.
Checked index import before dispatch. Fifteen focused tests passed,
including price batch limits, calendar corrections, snapshot import
and ownership replay. All 65 help pages matched. No live requests,
imports or command changes.

[verbs88]: ../../docs/cli-reference.md#downloads-and-offline-work
[batch88]: ../../internal/ingest/prices/run.go#L210
[rates88]: ../../internal/ingest/forex/forex.go#L155
[snapshot88]: ../../internal/register/index_replay.go#L16
[import88]: ../../cmd/chop/index.go#L86
[funds88]: ../../internal/ingest/membership/russell.go#L27
[register88]: ../../internal/register/sic.go#L94
[calendar88]: ../../internal/register/calendar_sync.go#L171
[replay88]: ../../internal/edgar/ownership/importer/replay.go#L57

### Failure retry and ownership resume

**89 · CLI7 · 2027-01-02 · Reviewed at `8e63a01`.** No findings.
Keep both commands. [Retry][syntax-retry] resets attempts and republishes
unresolved work for one [stage][stage89]. [Resume][resume89] drains the
pending ownership history queue. Historical downloads use the
[`download` stage][download89]. The `ownership` filter also includes
`ownership-process`.

With 501 unresolved process failures, [list][list89] returned 50 by
default and honored limits of 1 and 500. The [preview][syntax-cap]
reported exact counts at 0 and 499 and `at least 500` at 500 and 501.
It sent only list requests. The [retry path][retry89] has no list limit.
An in-memory publisher received all 501 distinct items. One resolved
item and three other failures were excluded. The selected failures
remained visible with their attempts reset.

Repeated the scope check before and after documentation changes. A
temporary loopback listener served responses from the ingest handler
on disposable SQLite data. Checked list bounds (F19), stage validation,
resume options (F15), four existing recovery tests and all 65 help
pages. No live failures, JetStream or ownership downloads were used.

[stage89]: ../../internal/ingest/edgar/polling/store/sql/queries/failures.sql#L50
[resume89]: ../../internal/ingest/backfill.go#L70
[download89]: ../../internal/ingest/edgar/submission.go#L53
[list89]: ../../internal/ingest/commands.go#L327
[retry89]: ../../internal/ingest/commands.go#L363

## January 2 selection and date decisions

The [work plan][syntax-task] continues the [functional review][review82].
Checks use a local clone with disposable fixtures. The sandbox denies
access to application data, local settings, credentials and the network.

### Repeated sets

**82 · F46 · 2027-01-02 · Resolved.** At `3c7bef6`, reversing two disjoint
sets changed both `filings` and `backfill` previews from two issuers to
one. Both now exit 1 in either order. A single `--set` still overrides
the environment. Price sync selected all three symbols in both orders
before and after the change.

The [CLI check][validate82] uses Kong's parsed flags and the
[repeatable price option][prices82]. A temporary build stopped before
dispatch to check all 13 single-set commands, the `doctor` shortcut and
all five price commands. Before the fix, 51 duplicate cases succeeded
unexpectedly. All 90 checks now pass, including mixed `-s` and `--set`.
The price selection and issuer tests and `wsl_v5` passed. All 65 help
pages were unchanged.

No changes were needed in Make, Air, setup or scripts. External callers
using repeated sets outside prices must select one set per invocation.

[review82]: #functional-cli-review
[validate82]: ../../cmd/chop/cli.go#L38
[prices82]: ../../cmd/chop/prices.go#L38

### CIK selection

**83 · CLI7 · 2027-01-02 · Verified.** Kept the [filing filter][filter83]
and [calendar selection][syntax-calendar]. With a
one-member set and an outside CIK, the filing preview selected zero.
Calendar selected two, including with the default set. The four extra
CIKs from [setup][syntax-dev] brought the calendar count to five.

All 15 results matched `1434fec` byte for byte. Checked filing previews,
calendar status and both calendar previews on synthetic index entries.
Only the eight relevant `--cik` lines changed across 65 help pages.
The Register and SEC selection tests and `wsl_v5` passed. No setup
script, live sync or replay ran.

[filter83]: ../../internal/edgar/sec/index_reader.go#L170

### Forex pair selection

**84 · CLI7 · 2027-01-02 · Verified.** Kept currency filters and the
existing defaults at `a31509f`. [Sync][sync84] selected the two stored
pairs (GBP/EUR and USD/EUR) or zero on an empty store. Explicit BRL
selected BRL/EUR on the empty store. [Replay][replay84] selected both
cached pairs (BRL/EUR and JPY/EUR) on either store.
[Development setup][setup84] uses this offline replay.

Eight previews matched before and after the documentation update.
Fixture contents and all 65 help pages stayed unchanged. The forex
selection, default start, status and XML replay tests passed. No live
requests or Go changes.

[sync84]: ../../internal/ingest/forex/workflow.go#L96
[replay84]: ../../internal/ingest/forex/workflow.go#L180
[setup84]: ../../setup-dev.sh#L246

### Date selection

**85 · CLI7 · 2027-01-02 · Verified.** Compared [date options][dates85]
on 27 commands at `e8ad586`. Kept the existing names and defaults.
Calendar `--from` and ownership `--from-date` both select the first
[filing date][filing85] to include. A [price bootstrap][prices85] can
start earlier than an incremental update. Use long year flags in
examples. The [index refresh][syntax-index] shorthand `-y` selects a
start year. On [filings][syntax-filings] it selects one year. Review
short flags together in [91][short85].

All 48 checks passed before and after updating the reference. They
covered inclusive bounds, conflicting flags, aliases and overrides for
[EDGAR][year85], [ownership][date85] and [forex][forex85]. Backfill
accepted both starts for separate histories. [Ownership backfill][own85]
rejected both together. All 65 help pages and fixtures stayed unchanged.
Fourteen focused tests passed across seven packages. Checked ingest
settings in source and an invalid index selection before dispatch.
No worker, live import or rebuild ran.

[dates85]: ../../docs/cli-reference.md#date-selection
[filing85]: ../../internal/edgar/sec/index_reader.go#L190
[prices85]: ../../internal/ingest/prices/work.go#L74
[short85]: ../../TODO.md#arguments-and-flags
[year85]: ../../cmd/chop/run.go#L58
[date85]: ../../cmd/chop/run.go#L105
[forex85]: ../../cmd/chop/forex.go#L66
[own85]: ../../cmd/chop/ownership.go#L29

## January 2 preview checks

**2027-01-02 · `aa9ab85` · [Work plan][syntax-task].** Rechecked
[F44 and F45](#actionable-findings) before editing Go code. Used a
clean local clone with external network and application data blocked.
The plan, CLI rules and inventory were pending in the main checkout.

- **80 · F44.** On an empty forex store, `forex sync --noop` returned 0
  for February 30 in either bound, a reversed range and a malformed
  `CHOP_FOREX_START_PERIOD`. With `--currency=USD` all four returned 1.
  Defaults and an explicit valid range overriding the bad setting
  succeeded with the expected zero or one selected pair.
- **81 · F45.** Both `backfill` and `rebuild edgar` with
  `--set=one --from-year=2020 --noop` printed `ownership from 0001-01-01`
  with no start date. Both printed the configured date and honored an
  explicit override. All six previews reported one selected CIK.

Six of 18 expectations failed. The fixture database and set contents
stayed unchanged on repeat and the SQLite write-ahead log was empty.
The existing focused forex, operator and EDGAR discovery tests passed.
The sandbox blocked the macOS debug tool, so the local build and tests
used `-ldflags=-w`.
All 65 help checks matched the updated [inventory][syntax-inventory]
and [reference][syntax-ref] after accounting for documented aliases.
No live sync, backfill or rebuild ran. F46 remains a separate decision.

### Forex sync dates

**80 · F44 · 2027-01-02 · Resolved.** On `34e77dc` the four invalid ranges
above still returned 0 on an empty store. [SyncPairs][sync80] now checks
the range before reading the inventory. All four returned 1 with or
without a currency. Valid empty selections returned 0. GBP and USD
resumed on their separate stored dates. An explicit start overrode both.

All 14 disposable preview checks passed. Database contents stayed
unchanged. The forex packages, operator forex tests, 65 help checks and
`wsl_v5` passed. No live ECB requests ran.

[sync80]: ../../internal/ingest/forex/workflow.go#L92

### Historical ownership previews

**81 · F45 · 2027-01-02 · Resolved.** On `d355039`, both previews still
showed `0001-01-01` when the start date was absent. The [preview][ownership81]
now says `historical ownership discovery off`.
Configured and explicit dates kept their original output. All six
checks preserved the financial year, selected count and fixture contents.

The focused EDGAR discovery and operator tests and `wsl_v5` passed.
The final binary passed all 20 preview checks for 80 and 81 and all 65
help checks. Both EDGAR commands ran only with `--noop`. No live services
or application data were used. The full Go suite was outside this check.

[ownership81]: ../../cmd/chop/maintenance.go#L113

## Functional CLI review

**2027-01-01 · [CLI7][syntax-task] · `b83a480` · Draft for review.**
Compared the local [inventory][syntax-inventory], all 50 commands, 14
groups and root help with the [reference][syntax-ref]. The inventory
was uncommitted at the start and joined the commit during the review.
The tested Go sources stayed unchanged. See the [procedure][syntax-procedure]
and [earlier review](#cli-follow-up). This pass covers `chop` syntax and
operator choices. It changes no behavior.

### Actionable findings

The review found two defects and one selection risk. The table tracks
their current status. Naming and default choices below need approval.

| ID | Priority | Status | Rule and source lines | Evidence and impact | Action | Safeguard, verification and follow-up |
| --- | --- | --- | --- | --- | --- | --- |
| F44 | Medium | Resolved | [Settings][syntax-settings] · [sync][sync80] · [window](../../internal/ingest/forex/workflow.go#L129) | Invalid dates succeeded when no pairs matched. Only the pair loop checked the range. | Validate supplied bounds before selection. Keep per-pair defaults in the loop. | [80](#forex-sync-dates) verified invalid ranges and valid empty selections. |
| F45 | Medium | Resolved | [Results][syntax-results] · [backfill](../../cmd/chop/maintenance.go#L60) · [rebuild](../../cmd/chop/maintenance.go#L92) · [scope](../../internal/ingest/edgar/ownership_scope.go#L18) | Both previews printed `ownership from 0001-01-01` when historical ownership discovery was disabled. That suggested the entire history was in scope. | Say that historical ownership discovery is off when the date is unset. | [81](#historical-ownership-previews) verified omitted, configured and explicit dates with `--noop` only. |
| F46 | Medium | Resolved | [Selection][syntax-flags] · [filings](../../cmd/chop/filings.go#L20) · [backfill](../../cmd/chop/maintenance.go#L24) · [prices][prices82] | Repeated `--set` silently discarded the earlier selection in filings and backfill. A copied invocation could omit issuers. | Reject a second value on single-set commands. Preserve combined price selection. | [82](#repeated-sets) checked disjoint sets in both orders and reviewed callers. |

### Reproduction and scope

- **F44.** With an empty disposable forex database,
  `chop forex sync --noop --from=2025-02-30` exited 0 with zero pairs. Adding
  `--currency=USD` gave exit 1. An invalid end date and a reversed
  range behaved the same way. Status and replay rejected all three
  without a currency. [Replay validates before selection][syntax-range].
- **F45.** With a one-issuer set, `backfill --set=one --noop` and
  `rebuild edgar --set=one --noop` printed the year-one date. A configured
  start or explicit `--from-date` printed the requested date. The
  [financial filter][syntax-scope] uses the set. Historical ownership
  discovery uses a separate date window.
- **F46.** One synthetic set contained issuer 1 and another contained
  issuers 2 and 3. Each had a single indexed filing per issuer.
  `filings --set=one --set=two --noop` selected two. Reversing the flags
  selected one. Backfill gave the same counts. Prices sync selected
  three in either order. No new overlap policy is proposed.
- With the first set and `--cik=2`, filings selected zero. Calendar sync
  selected two, including issuer 1. The [calendar][syntax-calendar]
  adds issuers, even to the default set. [Development setup][syntax-dev]
  uses that behavior. Preserve it and describe it in help.

### Subcommand cleanup proposals

| Current command | Action | Target command or flag | Reason and caller impact |
| --- | --- | --- | --- |
| Bare groups | Change defaults | Show group help when no action is given | Two show help, eight return errors and four dispatch. `index` can refresh files and `ownership` can start backfill. [Setup][syntax-doctor] uses `doctor --set`. Decide separately whether to retire shortcuts with arguments. |
| `backfill`, `filings`, `parse`, `coverage` | Keep | Existing paths | They run the historical pipeline, download and process matches, process local files and measure coverage respectively. [EDGAR][syntax-e2e], [taxonomy][syntax-tax] and [setup][syntax-backfill] depend on them. |
| `index refresh`, `index import`, `index status` | Keep | Existing explicit verbs | Refresh obtains the SEC index. Import submits work to ingest. Status reports progress. Both scripts already spell out `index refresh`. |
| `failures retry` | Keep | Require `--stage` and clarify scope in help | [Retry][syntax-retry] resets attempts and republishes unresolved work for the stage. [Resume][syntax-resume] drains pending ownership downloads. A list limit never limits retry. [Preview][syntax-cap] reports a lower bound at 500. Removing retry would remove a documented recovery action. |
| `register map-ownership` | Defer to [CLI5][syntax-apply] | Preserve the current preview default pending approval | [Current behavior][syntax-map] requires `--apply` to write. Switching the default turns an existing [preview example][syntax-example] into a write. No in-tree script uses it. |
| `register report` | Keep separate for now | [CLI6][syntax-report] | A security snapshot uses `--as-of`. Calendar status needs a start date and issuer selection. There is no agreed window for combining them. |
| `forex sync`, `forex reprocess` | Keep | Currency filters | Sync on an empty store selected zero pairs. Explicit BRL selected one. Replay uses retained XML. Syncing stored pairs and replaying retained data are different operations. |

### Flags and arguments

- Retain the sole positional input, the [snapshot][syntax-snapshot] for
  `constituents import`. Use named filters and keep alternative file
  inputs explicit. A required flag can still identify a filter.
- Of 32 commands with `--noop`, 31 accept `-n` for preview. On
  [forex export][syntax-export] it takes a denomination. Preserve
  `-n USD` until callers can migrate. Keep the existing `--dry-run`
  aliases for [index import][syntax-import] and [doctor repair][syntax-repair].
- Prefer long options in examples. On [index refresh][syntax-index],
  `-y` is a starting year and `-r` refreshes the latest quarter.
  On [filings][syntax-filings], they mean one year and reprocessing.
  The same `-o` chooses a format for forex export and a path for coverage.
  Avoid silently assigning new meanings to existing shortcuts.

### Verification and limits

All 65 help invocations succeeded. Paths and option names matched after
accounting for aliases. A temporary build stopped after parsing to verify
bare groups, aliases and conflicting mapping flags without dispatch.
The ordinary binary ran local previews on disposable data with an invalid
gateway. Reviewed the Makefile, Air configuration, setup and scripts.
External callers are unknown. No live imports, resets or retries ran.

Rechecked F3, F6, F19, F20, F23, F28, F29 and F40 for diagnostics,
offline previews, invalid limits, index selection, service help and
constituent defaults. Traced F13 and F42 in source. F30's syntax choices
remain under review. Other historical findings were outside this pass.

### Hardcoded values missing overrides

No findings. The observed issues require no new configuration options.

[syntax-task]: ../../TODO.md#cli-fixes-and-decisions
[syntax-apply]: ../../TODO.md#register-decisions
[syntax-report]: ../../TODO.md#register-decisions
[syntax-procedure]: cli-iaudit.md
[syntax-inventory]: ../../cli.txt
[syntax-ref]: ../../docs/cli-reference.md#commands-and-parameters
[syntax-flags]: ../cli-rules.md#3-kong-and-command-compatibility
[syntax-settings]: ../cli-rules.md#5-settings-and-defaults
[syntax-results]: ../cli-rules.md#4-io-signals-and-exit-codes
[syntax-range]: ../../internal/ingest/forex/workflow.go#L176
[syntax-scope]: ../../internal/ingest/edgar/ownership_scope.go#L9
[syntax-calendar]: ../../internal/register/calendar_sync.go#L44
[syntax-dev]: ../../setup-dev.sh#L252
[syntax-doctor]: ../../setup-dev.sh#L243
[syntax-e2e]: ../../scripts/edgar-e2e.sh#L45
[syntax-tax]: ../../scripts/taxonomy-validation.sh#L531
[syntax-backfill]: ../../setup-dev.sh#L48
[syntax-retry]: ../../internal/ingest/edgar/polling/failures.go#L13
[syntax-resume]: ../../cmd/chop/workers.go#L81
[syntax-cap]: ../../internal/ingest/admin/commands.go#L178
[syntax-map]: ../../cmd/chop/register.go#L110
[syntax-example]: ../../docs/cheat-sheet.md#L127
[syntax-snapshot]: ../../cmd/chop/constituents.go#L31
[syntax-export]: ../../cmd/chop/forex.go#L47
[syntax-index]: ../../cmd/chop/index.go#L23
[syntax-import]: ../../cmd/chop/index.go#L35
[syntax-repair]: ../../cmd/chop/doctor.go#L31
[syntax-filings]: ../../cmd/chop/filings.go#L22

## CLI follow-up

**2027-01-01 · Worker startup.** The [CLI rules][worker-rule] now give
[ingest][worker-ingest] and [processing][worker-process] responsibility
for their locks, existing stores, JetStream checks and cleanup. This
supersedes the earlier recommendation to keep `worker_startup.go` in
`cmd/chop`. The [commands][worker-commands] pass resolved settings to
the services. The [missing database test][worker-test] moved to processing.

Before and after the move, all five missing database checks exited 1
with the path and setup command. Neither service created the missing
file. Both rejected an unprovisioned stream and a second instance.
Both released their locks on SIGTERM. Ingest accepted local connections
while the gateway check was waiting. All help output matched. The Go
suite and focused `wsl_v5` passed with disposable data, local JetStream
and a loopback gateway. No live data or services were used.

[worker-rule]: ../cli-rules.md#application-packages
[worker-ingest]: ../../internal/ingest/run.go#L29
[worker-process]: ../../internal/process/run.go#L51
[worker-commands]: ../../cmd/chop/workers.go#L92
[worker-test]: ../../internal/process/run_test.go

The [completion register](repository-audit-results.md#cli-follow-up)
lists the commits, full test run and exclusions. The historical reviews
below describe the code at review time. Links to moved or removed code
preserve the reviewed source. See the current [command tree][tree79],
[setup][setup79], [ingest status][status79] and [defaults][defaults79].

[tree79]: ../../cmd/chop/cli.go
[setup79]: ../../cmd/chop/maintenance.go#L143
[status79]: ../../internal/operator/ingest.go#L15
[defaults79]: ../../cmd/chop/run.go#L53

**42 · 2026-12-31 · `6ed7cc2`.** The maintainer approved the
[command responsibilities](../cli-rules.md#1-thin-cli-boundary-cmdname),
the [production review](#production-responsibilities-in-cmdchop) and
[TEST-09](test-audit-results.md#cli-test-ownership). The selected command
validates its resolved settings before preview or execution. The approved
F37 decision treats a blank database path as invalid. Omission keeps the
existing default. Checked local links, widths and all 63 test references.

Verification uses a disposable checkout, temporary data, offline modules
and loopback fixtures. Parent and child processes were denied all 28
marker opens. A local listener and SQLite worked. The sandbox rejected
a nonlocal socket. Live data, credentials and external services are out
of scope. The register tracks each subsequent change.

**43 · F37 · 2026-12-31.** All five targeted previews accepted blanks. Empty
market and forex paths created the default files. With the fix, empty and
whitespace-only paths exited 1 in both modes without creating files. Each
omitted and custom path matched the preview and created its selected database.
The existing setup test and wsl_v5 passed.

**44 · F38 · 2026-12-31.** Removed the separate target list and fixed totals in
the CLI. Old and new previews listed the same six stores with an unreachable
broker and wrote nothing. On a temporary broker, full setup created precisely
those six files and reported six ready. Setup tests and wsl_v5 passed.

**45 · F16 · 2026-12-31.** The CLI mixed market and EDGAR queries with report
assembly. Moved the workflow and local coverage fixture to operator. The
previous and new binaries returned identical output, diagnostics and status for
a missing market store, absent index and malformed EDGAR year. Ingest and forex
status tests and wsl_v5 passed.

**46 · F39 · 2026-12-31.** Moved the extra source names from the CLI into the
full replay branch. Full, single-source and invalid previews matched the
baseline with no writes. Register replay and index import tests and wsl_v5
passed.

**47 · F40 · 2026-12-31.** The default appeared only in the CLI label while
sync received an empty slice. Membership now resolves the indexes used for
both. Moved its direct validation case there. Six previews matched the
baseline. Publication, Russell sync, invalid input and wsl_v5 checks passed.

**48 · F41 · 2026-12-31.** Replaced separate CLI file and preview paths with
Register.ImportIndexFile. The existing replay case now checks the 101 restored
members and catches a preview that imports. Missing and valid file previews
matched the baseline. Register and constituent tests and wsl_v5 passed.

**49 · F42 · 2026-12-31.** The CLI inspected the capped rows. A loopback
receiver saw only failures.list on preview. Both binaries reported 0, 499 and
at least 500 and sent failures.retry only on execution. Wire names and output
matched. Retry and limit tests and wsl_v5 passed.

**50 · F43 · 2026-12-31.** Resume used a second JetStream lookup without the
command context. Both status and resume now call ingest.ConsumerStatus. A
temporary broker showed two pending and zero in flight before and after preview
with invalid gateway settings. An already canceled lookup returned
cancellation. The workflow, status checks and wsl_v5 passed. Mid-request timing
was not measured.

**51 · F31 · 2026-12-31.** Removed the duplicate CLI defaults and comparison
test. The ingest report now counts a 10-K/A with default settings. It failed on
a temporary omission. All 52 help and version checks, four explicit and omitted
form cases, worker, startup, form and report tests and wsl_v5 passed. Preserved
the original 1m help spelling.

**52 · GO-03a · 2026-12-31.** Only the Kong map referenced http_address,
market_manifest and index_zips. Removed these entries. Help and version matched
for all 52 invocations. Defaults, flags, preview tests and wsl_v5 passed.

**53 · GO-03b · 2026-12-31.** Kong rejected malformed retries before the
duplicate validator. Retained the optional list check and ingest validation.
Six invalid cases matched the baseline, as did valid loopback requests and
counts. Retry and list tests and wsl_v5 passed.

**54 · GO-03c · 2026-12-31.** Only Run called the process configuration helper.
Inlined the literal. A missing analysis database still rejected startup and
reported its path and setup command without creating a file. Worker flags, help
and wsl_v5 passed.

**55 · GO-03d · 2026-12-31.** Removed the status forwarding method. The
operator tests still check the two currency pairs, gap counts, filtered dates,
broken output and offline replay. Forex CLI filter and gateway checks passed.
No ECB request.

**56 · GO-03e · 2026-12-31.** Moved temporary stream creation to a standalone
test helper. Capture still restores both process streams on return. Worker
startup, help, quiet previews and filtered diagnostic checks passed together.

**59 · CLI · 2026-12-31.** Grouped index, filings, ownership, artifacts and
taxonomy with their flags. Placed maintenance, doctor and daemon options with
their handlers. The command tree and shared settings stay together. All 50 help
pages, root help, version, focused CLI tests and offline comparison cases
passed.

## Production responsibilities in cmd/chop

**2026-12-31 · Review at `6ed7cc2`.** Applied the approved
[CLI rules][cli-prod] to all 18 production files and 50 commands using the
[CLI procedure](cli-iaudit.md#scope-and-passes). The rules and the separate
[TEST-09 review](test-audit-results.md#cli-test-ownership) were uncommitted.
The review preceded the [approved changes](#cli-follow-up).

**Start with setup.** An empty path can select an unintended database.
F37 is the only confirmed behavior defect. F38–F43 are new cleanup items.
Reopened two [earlier findings](#1-actionable-findings) for report
assembly (F16) and defaults (F31). Their previous fixes still hold.

### Setup targets

| ID | Priority | Status | Rule and source lines | Evidence and impact | Action | Safeguard, verification and follow-up |
| --- | --- | --- | --- | --- | --- | --- |
| F37 | Medium | Resolved | [Settings][settings-prod] · [flags](https://github.com/wingmans/go-chopstick/blob/8a3665d4e738e8d6c2a5a89eb261f58546c25ac5/cmd/chop/cli.go#L262) · [preview](https://github.com/wingmans/go-chopstick/blob/8a3665d4e738e8d6c2a5a89eb261f58546c25ac5/cmd/chop/maintenance.go#L114) · [setup](https://github.com/wingmans/go-chopstick/blob/8a3665d4e738e8d6c2a5a89eb261f58546c25ac5/internal/operator/setup.go#L30) · [path check](../../internal/platform/sqlite/existing.go#L87) | An empty path can produce a successful preview of an operation that fails or create a database at the default path. See the reproduction below. | Reject a supplied blank path before preview or execution. Default only omitted paths. Resolve the target once for both paths. | Repeat the five cases with temporary storage. Require exit 1, a path diagnostic and no new files. Check omitted and valid custom paths against [targeted setup](https://github.com/wingmans/go-chopstick/blob/8a3665d4e738e8d6c2a5a89eb261f58546c25ac5/cmd/chop/setup_test.go#L10). |
| F38 | Low | Resolved | [Reports][cli-prod] · [handler](https://github.com/wingmans/go-chopstick/blob/8a3665d4e738e8d6c2a5a89eb261f58546c25ac5/cmd/chop/maintenance.go#L147) · [EDGAR stores](https://github.com/wingmans/go-chopstick/blob/8a3665d4e738e8d6c2a5a89eb261f58546c25ac5/internal/operator/maintenance/setup.go#L265) · [other stores](https://github.com/wingmans/go-chopstick/blob/8a3665d4e738e8d6c2a5a89eb261f58546c25ac5/internal/operator/setup.go#L20) | Full setup hardcodes six twice and lists the stores separately from the two loops that provision them. A future store can disappear from the preview. | Derive the list and count from the existing setup targets. Keep the multi-line result in operator. | Compare all six names and the final count. A preview must open no stores or broker. |

With a fresh `CHOP_DATA_DIR`, `chop setup --analysis --analysis-db= --noop`
printed the default path and exited 0. Without `--noop` it exited 1 with
`database path is required`. Polling and ownership behaved the same way.
Full setup preview rejected all three empty settings.

For `chop setup --market --database=` and its forex equivalent, both modes
exited 0. Execution created `market.db` and `forex.db` under the temporary
root. Whitespace-only values passed preview and failed execution for all
five targets. The maintainer approved rejecting explicit empty values for market
and forex. Omitted flags keep their defaults. See F37 above.

### Reports, selection and previews

| ID | Priority | Status | Rule and source lines | Evidence and impact | Action | Safeguard, verification and follow-up |
| --- | --- | --- | --- | --- | --- | --- |
| F16 | Low | Resolved | [Reports][cli-prod] · [ingest status](https://github.com/wingmans/go-chopstick/blob/8a3665d4e738e8d6c2a5a89eb261f58546c25ac5/cmd/chop/ingest.go#L45) · [formatters](https://github.com/wingmans/go-chopstick/blob/8a3665d4e738e8d6c2a5a89eb261f58546c25ac5/internal/operator/ingest.go#L13) | The CLI queries both sources, decides whether to load individual filings and coordinates two reports. The [write error fix](#operator-results-and-diagnostics) still works. | Move the queries and report sequence into operator. Resolve settings in the CLI and preserve the timing of EDGAR errors. | [Existing fixture](https://github.com/wingmans/go-chopstick/blob/8a3665d4e738e8d6c2a5a89eb261f58546c25ac5/cmd/chop/ingest_test.go#L165). Missing market storage leaves stdout empty. Missing EDGAR input leaves the price summary visible. Both exit 1. Keep broken writer and filing filters. |
| F39 | Low | Resolved | [Selection][cli-prod] · [replay labels](../../cmd/chop/register.go#L79) · [replay](https://github.com/wingmans/go-chopstick/blob/8a3665d4e738e8d6c2a5a89eb261f58546c25ac5/internal/register/sic.go#L89) | The CLI appends profiles, calendar and indexes independently of the full replay branch in Register. A new source could run uncounted. | Let Register supply the replay scope for preview and execution. Keep the final line in the CLI. | `register reprocess --noop` showed five sources. Each explicit SEC source showed one. Preserve the offline path. |
| F40 | Low | Resolved | [Selection][cli-prod] · [sync](https://github.com/wingmans/go-chopstick/blob/8a3665d4e738e8d6c2a5a89eb261f58546c25ac5/cmd/chop/constituents.go#L45) · [membership](../../internal/ingest/membership/sources.go#L15) · [execution](../../internal/operator/constituents.go#L41) | With no index, the CLI reports sp500 but passes an empty list to the workflow, which separately chooses S&P 500. | Resolve the indexes once in membership. Pass that selection to both the summary and sync. | Preview showed one default or two explicit Russell funds. Reject invalid selections before gateway setup (F29). |
| F41 | Low | Resolved | [Imports][cli-prod] · [snapshot](https://github.com/wingmans/go-chopstick/blob/8a3665d4e738e8d6c2a5a89eb261f58546c25ac5/cmd/chop/constituents.go#L77) · [Register](https://github.com/wingmans/go-chopstick/blob/8a3665d4e738e8d6c2a5a89eb261f58546c25ac5/internal/register/index_replay.go#L16) | The CLI loads the file, chooses validation or import and counts input members. Only the write path goes through ImportIndex. | Put reviewed file handling and preview beside ImportIndex. Keep the existing in-memory import for sync. | The Nasdaq fixture preview counted 101 members. Invalid input failed. Check no writes on preview and [publication on import](https://github.com/wingmans/go-chopstick/blob/8a3665d4e738e8d6c2a5a89eb261f58546c25ac5/cmd/chop/constituents_test.go#L55). |
| F42 | Low | Resolved | [Counts][cli-prod] · [retry](https://github.com/wingmans/go-chopstick/blob/8a3665d4e738e8d6c2a5a89eb261f58546c25ac5/cmd/chop/daemon.go#L40) · [list](../../internal/ingest/admin/commands.go#L171) · [limit](https://github.com/wingmans/go-chopstick/blob/8a3665d4e738e8d6c2a5a89eb261f58546c25ac5/internal/ingest/commands.go#L320) | The CLI infers a lower bound from a capped listing. A second client would have to know why 500 rows cannot prove an exact total. | Keep the read-only count and limit interpretation with the daemon client. Leave the one-line result in the CLI. | A local receiver should see only a list request for preview. Compare 499 with “at least 500”. Preserve the retry request and wire names. |
| F43 | Low | Resolved | [Queries][cli-prod] · [resume](https://github.com/wingmans/go-chopstick/blob/8a3665d4e738e8d6c2a5a89eb261f58546c25ac5/cmd/chop/workers.go#L49) · [queue checks](../../internal/edgar/events/resources.go#L105) · [status](https://github.com/wingmans/go-chopstick/blob/8a3665d4e738e8d6c2a5a89eb261f58546c25ac5/internal/ingest/commands.go#L155) | After checking resources the CLI reads JetStream fields directly. That second query omits the command context. Cancellation during the query was not timed. | Let ingest read the history queue through events using the caller context. Return pending and in-flight counts. Keep connection cleanup in startup. | With a temporary broker, compare both counts, verify no consumption or gateway access and cancel a pending lookup. |

### Shared defaults

| ID | Priority | Status | Rule and source lines | Evidence and impact | Action | Safeguard, verification and follow-up |
| --- | --- | --- | --- | --- | --- | --- |
| F31 | Low | Resolved | [Defaults][settings-prod] · [forms](https://github.com/wingmans/go-chopstick/blob/8a3665d4e738e8d6c2a5a89eb261f58546c25ac5/cmd/chop/config.go#L41) · [user agent](https://github.com/wingmans/go-chopstick/blob/8a3665d4e738e8d6c2a5a89eb261f58546c25ac5/cmd/chop/run.go#L27) · [worker flags](https://github.com/wingmans/go-chopstick/blob/8a3665d4e738e8d6c2a5a89eb261f58546c25ac5/cmd/chop/workers.go#L20) · [typed defaults](../../internal/config/config.go#L49) | Service settings still repeat the form list, SEC identity, interval and attempt limit. A new supported form can be left out of ingest. The [price and path checks](#safety-and-settings) still pass. | Reuse the existing typed values for omitted settings. Preserve explicit values and the current help. | [Form check](https://github.com/wingmans/go-chopstick/blob/6ed7cc28ce03723dfa2f12a65f8122c4715028b5/cmd/chop/config_test.go#L136) passed. Setup preview accepted `10-Q/A,8-K` and rejected empty or invalid `CHOP_EDGAR_FORM_TYPES`. Recheck worker overrides and zero attempts. |

### What stays in the executable

Keep the command tree in [cli.go](../../cmd/chop/cli.go#L9) and shared
options together. The 13 handlers in [run.go][src-run-140]
are the main navigation problem. As each family changes, put its flags
beside its handlers, as in [prices](../../cmd/chop/prices.go#L53).

Keep short-lived stores in the CLI when the handler opens a store,
calls the feature and closes the store. An operator function that only
forwards that call would give the reviewer another file to open.

| Production file | Commands | Keep or change |
| --- | ---: | --- |
| [main.go](../../cmd/chop/main.go#L29) | 0 | Keep process settings, parsing, signals, streams, dispatch and exit codes. |
| [cli.go](../../cmd/chop/cli.go#L9) | 0 | Keep the root, global flags and shared options. Group leaf declarations by family. |
| [config.go](../../cmd/chop/config.go#L16) | 0 | Keep precedence and diagnostics for the winning settings. Reuse defaults (F31). |
| [run.go](https://github.com/wingmans/go-chopstick/blob/8a3665d4e738e8d6c2a5a89eb261f58546c25ac5/cmd/chop/run.go#L140) | 13 | Keep flag conflicts, accession file input, confirmation and client selection. Group index, filing, ownership, artifact and taxonomy handlers by area. See GO-03a, GO-02c and GO-04c. |
| [maintenance.go](https://github.com/wingmans/go-chopstick/blob/8a3665d4e738e8d6c2a5a89eb261f58546c25ac5/cmd/chop/maintenance.go#L14) | 3 | Keep explicit rebuild confirmation, historical settings and setup flag combinations. Address F37–F38. |
| [doctor.go](https://github.com/wingmans/go-chopstick/blob/8a3665d4e738e8d6c2a5a89eb261f58546c25ac5/cmd/chop/doctor.go#L10) | 1 | Keep settings and gateway inputs. Maintenance diagnoses and operator prints. |
| [doctor_repair.go](../../cmd/chop/doctor_repair.go#L9) | 1 | Keep overrides and preview flags. [Operator](../../internal/operator/doctor_repair.go#L17) handles the plan and settings errors. |
| [worker_startup.go][old-worker] | 0 | Superseded. [Ingest][worker-ingest] and [processing][worker-process] now own service startup and cleanup. |
| [workers.go](https://github.com/wingmans/go-chopstick/blob/8a3665d4e738e8d6c2a5a89eb261f58546c25ac5/cmd/chop/workers.go#L38) | 3 | Keep client and bus lifetimes and worker options. Address F31, F43 and GO-03c. |
| [ingest.go](https://github.com/wingmans/go-chopstick/blob/8a3665d4e738e8d6c2a5a89eb261f58546c25ac5/cmd/chop/ingest.go#L29) | 1 | Keep set or manifest selection, clock and output destination. Move report assembly (F16). |
| [daemon.go](https://github.com/wingmans/go-chopstick/blob/8a3665d4e738e8d6c2a5a89eb261f58546c25ac5/cmd/chop/daemon.go#L14) | 5 | Keep absolute file paths, typed requests and acknowledgments. Address F42 and GO-03b. |
| [holders.go](../../cmd/chop/holders.go#L20) | 1 | Keep required ownership and optional analysis handles. [Register](../../internal/register/ownership.go#L246) already handles splits and share counts. |
| [quality.go](../../cmd/chop/quality.go#L21) | 1 | Keep the read-only store and CSV choice. Operator queries and renders. |
| [register.go](../../cmd/chop/register.go#L45) | 5 | Keep client selection and one-line results. [Coverage](../../internal/register/load.go#L196) already calculates totals. Address F39. |
| [register_calendar.go](../../cmd/chop/register_calendar.go#L34) | 3 | Keep downloader creation exclusive to live sync. Register owns scope, status and import. |
| [constituents.go](https://github.com/wingmans/go-chopstick/blob/8a3665d4e738e8d6c2a5a89eb261f58546c25ac5/cmd/chop/constituents.go#L41) | 4 | Keep flag mapping, validation before gateway access and client lifetime. Address F40–F41. |
| [prices.go](../../cmd/chop/prices.go#L89) | 5 | Keep date parsing and lazy gateway setup. [Prices](../../internal/ingest/prices/selection.go#L33) owns security selection. |
| [forex.go](https://github.com/wingmans/go-chopstick/blob/8a3665d4e738e8d6c2a5a89eb261f58546c25ac5/cmd/chop/forex.go#L61) | 4 | Keep explicit empty overrides, output choice and client setup. Drop the status forwarding method (GO-03d). |

### Checks and limits

- Matched all Kong paths and four default subcommands to the
  [reference][cmdref]. Built the reviewed revision in a temporary
  directory. All 50 `--help` calls and `--version` succeeded.
- Ten focused `go test -mod=readonly -count=1` cases in `./cmd/chop`
  passed. They covered targeted setup, missing worker storage, worker
  flags, service help, resume attempts, forms, price and viewer defaults,
  sync validation, snapshot replay and local ingest status. The test build
  used the checkout's generated web templates. All data was disposable.
- Traced [ingest requests](../../internal/ingest/admin/commands.go#L135)
  through [TCP](../../internal/platform/transport/transport.go#L78) to
  [dispatch](../../internal/ingest/commands.go#L34). Invalid stages and
  conflicting index choices failed before dialing. Checked that
  [ingest](../../internal/ingest/run.go#L99) waits for imports, workers
  and the [gateway check](../../internal/ingest/run.go#L71).
  [Processing](../../internal/process/run.go#L98) waits for both workers.
- [GO-03a–d](#command-handlers) were open at review time. The three unused
  Kong entries, retry stage check, process config copy and forex forwarding
  method were still present. The duplicate year bounds were tracked under
  [GO-02c](go-audit-results.md#selection-and-dispatch) and
  [GO-04c](go-audit-results.md#coverage-selection-and-ordering).
  GO-03e and test changes stay with [TEST-09][tests-prod].
- Rechecked confirmation (F1), doctor and holder delegation (F11–F12),
  source and calendar selection (F13), typed daemon calls (F14, F20),
  resume validation (F15) and service flags and selection (F28–F30).
  Those fixes stand. Other past findings remain unverified here.
  Broker and daemon behavior was traced in source. No live data or
  services were used. The full suite and web binary were outside this
  review.

### Subcommand cleanup proposals for cmd/chop

Keep all 50 invocations. Preserve the [launcher](../../setup-dev.sh#L196)
and [EDGAR script](../../scripts/edgar-e2e.sh#L45). Syntax and naming stay
with [CLI7](../../TODO.md#cli-fixes-and-decisions).

### Hardcoded values missing overrides in this review

None. F31 uses existing settings.

[cli-prod]: ../cli-rules.md#1-thin-cli-boundary-cmdname
[settings-prod]: ../cli-rules.md#5-settings-and-defaults
[tests-prod]: test-audit-results.md#cli-test-ownership

## Command handlers

**40 · GO-03 · 2026-12-31 · `bfe8eea`.** Five new low-priority findings.
Reviewed all 18 production Go files in `cmd/chop` (94 functions) using
the [CLI procedure](cli-iaudit.md#scope-and-passes). Scanned function
bodies, compared Kong variables with tagged fields and traced forwarding
calls into the application and relevant tests. Compared the
[prior review](#december-29-recheck). No production defect reproduced.
The [proposals][todo40] were implemented in items 52–56.

### Command binding and dispatch

| ID | Priority | Status | Rule and source lines | Evidence and impact | Action | Safeguard, verification and follow-up |
| --- | --- | --- | --- | --- | --- | --- |
| GO-03a | Low | Resolved | [Defaults][defaults40] · [variables](https://github.com/wingmans/go-chopstick/blob/8a3665d4e738e8d6c2a5a89eb261f58546c25ac5/cmd/chop/run.go#L76) · [binding](../../cmd/chop/main.go#L162) | Of 25 entries, http_address, market_manifest and index_zips have no consumers. The HTTP address, price manifest and ZIP directory are set elsewhere. | Remove only the three unused map entries. Preserve the actual settings and the version lookup. | Repeat the help and defaults comparison below. |
| GO-03b | Low | Resolved | [Kong validation][kong40] · [stage tags](https://github.com/wingmans/go-chopstick/blob/8a3665d4e738e8d6c2a5a89eb261f58546c25ac5/cmd/chop/cli.go#L284) · [second check](https://github.com/wingmans/go-chopstick/blob/8a3665d4e738e8d6c2a5a89eb261f58546c25ac5/cmd/chop/daemon.go#L36) | Retry requires a stage and enumerates the choices. The parser rejects invalid inputs before the handler can repeat those rules. List has an optional stage and still needs its check. | Remove the retry check and simplify the [list validator](https://github.com/wingmans/go-chopstick/blob/8a3665d4e738e8d6c2a5a89eb261f58546c25ac5/cmd/chop/daemon.go#L110) to accept empty or valid stages. Keep [daemon validation](https://github.com/wingmans/go-chopstick/blob/8a3665d4e738e8d6c2a5a89eb261f58546c25ac5/internal/ingest/commands.go#L339). | Repeat the invalid cases below. Preserve valid requests, list limits and the retry preview. |
| GO-03c | Low | Resolved | [Single use][simple40] · [process configuration](https://github.com/wingmans/go-chopstick/blob/8a3665d4e738e8d6c2a5a89eb261f58546c25ac5/cmd/chop/workers.go#L144) | After TEST-06a only Run calls processRunCLI.config. The method copies fields into a literal and sends the reader to a separate function for the sole call. | Build the existing process.Config in Run. Keep [startup][worker-process] responsible for stores and cleanup. | Run [missing storage](https://github.com/wingmans/go-chopstick/blob/bfe8eea660dd62d0234cae36e8e80ded54c73784/cmd/chop/workers_test.go#L14) and [worker flags](https://github.com/wingmans/go-chopstick/blob/bfe8eea660dd62d0234cae36e8e80ded54c73784/cmd/chop/workers_test.go#L90). |

### Report and test ownership

| ID | Priority | Status | Rule and source lines | Evidence and impact | Action | Safeguard, verification and follow-up |
| --- | --- | --- | --- | --- | --- | --- |
| GO-03d | Low | Resolved | [Thin handlers][thin40] · [forex status](https://github.com/wingmans/go-chopstick/blob/8a3665d4e738e8d6c2a5a89eb261f58546c25ac5/cmd/chop/forex.go#L61) · [test](https://github.com/wingmans/go-chopstick/blob/8a3665d4e738e8d6c2a5a89eb261f58546c25ac5/cmd/chop/forex_test.go#L45) | Run calls printStatus only to pass a writer and time to [ForexStatus](../../internal/operator/forex.go#L14). Only the test supplies alternatives. It checks stored rates, formatting and broken output. | Call ForexStatus from Run and exercise the report directly in the operator package. Keep the filter conversion at dispatch. | Preserve the two-pair summary, USD date gaps, invalid writer and explicit date selection. |
| GO-03e | Low | Resolved | [Standalone helpers](../go-rules.md#tests) · [captureCommand](https://github.com/wingmans/go-chopstick/blob/bfe8eea660dd62d0234cae36e8e80ded54c73784/cmd/chop/main_test.go#L670) | The local capture helper creates two temporary files and registers cleanup. It captures only the test handle. That setup obscures when process streams are replaced and restored. | Move the file creation and cleanup to a standalone test helper. Keep stream restoration in captureCommand. | Recheck worker startup, quiet previews and filtered error output in the same run. |

### Command checks and limits

- A temporary Go overlay omitted only the three entries in GO-03a.
  Both binaries returned identical stdout, stderr and exit codes for
  all 50 [documented commands][cmdref] with `--help`, top-level help
  and version. Six defaults, selection and preview tests passed with
  the overlay. The map is the only occurrence of each key in `cmd/chop`.
- With an invalid command address, retry previews rejected omitted,
  empty, unknown, uppercase and repeated invalid stages before dialing.
  List rejected an unknown stage. Forex status on an empty temporary
  store reported zero pairs. A USD/EUR preview selected one without
  gateway access.
- All 53 offline command and 13 forex tests passed. Rechecked F1, F6,
  F18, F28, F29, F31 and TEST-06a–c. F30 still shares historical flags.
  F14 still uses typed daemon calls. Skipped 18 listener or JetStream
  cases, including live request verification. Other past findings and
  `cmd/chop-web` internals were outside this review.

### Subcommand cleanup and overrides

No command or override changes proposed. The [functional review][later40]
remains separate. Keep the [launch flags](../../setup-dev.sh#L196),
independent startup for [ingest][worker-ingest] and
[processing][worker-process] and the CLI's existing exit status contract.

[old-worker]: https://github.com/wingmans/go-chopstick/blob/6ed7cc28ce03723dfa2f12a65f8122c4715028b5/cmd/chop/worker_startup.go#L24
[defaults40]: ../cli-rules.md#5-settings-and-defaults
[kong40]: ../cli-rules.md#3-kong-and-command-compatibility
[thin40]: ../cli-rules.md#1-thin-cli-boundary-cmdname
[simple40]: ../go-rules.md#readable-workflows
[todo40]: repository-audit-results.md#cli-follow-up
[later40]: ../../TODO.md#cli-fixes-and-decisions

## December 30 recheck · chunk 19

**CLI2, CLI3, P2.** On the [CLI contract][contract], `--noop` was rejected
by setup, price sync and doctor repair. A successful local parse was
silent with `--log=off`. The [combined price check][combined] failed in
both set orders because stdout omitted the skipped ticker.

Compared help with the [command table][cmdref] for all 50 Chop commands
and Chop Web. The 32 previewable commands accept `--noop` and 31 accept
`-n`. Forex export retains `-n` for denomination. Checked the Makefile,
Air, development script and scripts directory for callers. Existing
`--dry-run` aliases and the ingest `dry_run` field remain available.
JSON, CSV and TSV keep their existing formats. Text results identify
the unit counted. Async imports report accepted requests and expose
completed counts through index status.

Temporary CLI checks used explicit database setup, a disabled gateway,
two conflicting sets and a conflicting stored issuer. Local previews
left input and output hashes unchanged. Price sync listed both skipped
symbols, made zero Yahoo requests and preserved the stored issuer.
The [bundle test][clean-test] checks preview with confirmation. An
overlay on the existing loopback and JetStream tests checked both alias
forms, the list request for retry preview, and two ownership downloads
still pending after preview. The operator [completion register][ops]
records suite coverage and limits.

[contract]: ../cli-rules.md#3-kong-and-command-compatibility
[combined]: ../../internal/ingest/prices/selection_test.go
[ops]: repository-audit-results.md#operator-improvements

## December 29 recheck

Working tree on `7ac9ae6`, including pending decisions. See the
[run record](repository-audit-results.md#verification-on-december-29)
for scope, exclusions and test limits.

[Procedure](cli-iaudit.md) · [Contract](../cli-rules.md) ·
[Previous findings](#1-actionable-findings) ·
[Handoff](repository-audit-results.md#agent-handoff)

Compared the 64 Kong command declarations and 50 leaf handlers under
[cmd/chop](../../cmd/chop/) with the [command table][cmdref]. All 50
paths match. The extra documented price and forex names are aliases at
[prices.go:30](../../cmd/chop/prices.go#L30) and
[forex.go:48][src-forex-48]. Also reviewed
[chop-web](../../cmd/chop-web/main.go), [startup](../../cmd/internal/startup/),
[service launch](../../setup-dev.sh#L196), [Air](../../.air.toml#L5),
[Make](../../Makefile#L57) and the two validation scripts. This is a static
dispatch and failure-path review. The initial listener restriction was
cleared for the December 29 rerun documented in the run record above.

[cmdref]: ../../docs/cli-reference.md#commands-and-parameters

### Actionable findings

The 14 items below carry forward existing IDs. Each row gives the
smallest useful acceptance check. Test commands with a temporary data
root and explicit settings. Preserve aliases, exit codes and readiness.

#### Safety and settings

| ID | Priority | Status | Rule and source lines | Evidence and impact | Action | Safeguard, verification and follow-up |
| --- | --- | --- | --- | --- | --- | --- |
| F1 / M06 | High | Resolved | [CLI §3](../cli-rules.md#3-kong-and-command-compatibility) · [cmd/chop/cli.go:185](https://github.com/wingmans/go-chopstick/blob/7ac9ae61d00c1a69b4bbb2242133f3a460a10bb8/cmd/chop/cli.go#L185) → [cmd/chop/run.go:355](https://github.com/wingmans/go-chopstick/blob/7ac9ae61d00c1a69b4bbb2242133f3a460a10bb8/cmd/chop/run.go#L355) → [internal/operator/artifacts.go:25](../../internal/operator/artifacts.go#L25) | With a matching manifest and no confirmation the command returned success and removed the temporary bundle. | Require explicit confirmation before removal as in [cmd/chop/maintenance.go:30](https://github.com/wingmans/go-chopstick/blob/7ac9ae61d00c1a69b4bbb2242133f3a460a10bb8/cmd/chop/maintenance.go#L30). Update [docs/edgar/index.md:120](../../docs/edgar/index.md#L120) and [docs/cli-reference.md:31](../../docs/cli-reference.md#previews-and-counts). | [Cleanup regression][clean-test] passed on 2026-12-29. See results below. |
| F18 / M09 | Medium | Resolved | [CLI §5](../cli-rules.md) · [cmd/chop/cli.go:198](https://github.com/wingmans/go-chopstick/blob/7ac9ae61d00c1a69b4bbb2242133f3a460a10bb8/cmd/chop/cli.go#L198), [internal/platform/outbound/client.go:18](../../internal/platform/outbound/client.go#L18) | Both defaults bind loopback port 8090. The default standalone viewer cannot start beside the gateway. | Use a separate viewer default, e.g. the existing 8091 example at [docs/edgar/index.md:116](../../docs/edgar/index.md#L116). Update [docs/cli-reference.md:87](../../docs/cli-reference.md#choices-and-defaults). | Compare defaults, preserve explicit address and loopback validation. Test simultaneous local listeners where permitted. |
| F28 | Low | Resolved | [CLI §3](../cli-rules.md) · [cmd/chop/main.go:131](../../cmd/chop/main.go#L131), [cmd/internal/startup/startup.go:30](../../cmd/internal/startup/startup.go#L30) | A global option before `ingest run -help` bypasses the legacy service argument conversion. | Find the worker command after global flags, respecting values and the option terminator. | Compare help with and without leading verbosity and log flags for both workers. Ordinary leaf and positional arguments must stay unchanged. |
| F29 | Low | Resolved | [CLI §3](../cli-rules.md) · [cmd/chop/register.go:45](../../cmd/chop/register.go#L45), [cmd/chop/constituents.go:39](https://github.com/wingmans/go-chopstick/blob/7ac9ae61d00c1a69b4bbb2242133f3a460a10bb8/cmd/chop/constituents.go#L39), [cmd/chop/daemon.go:88](https://github.com/wingmans/go-chopstick/blob/7ac9ae61d00c1a69b4bbb2242133f3a460a10bb8/cmd/chop/daemon.go#L88) | Invalid source or index can reach client setup first. List and retry now share stage validation. | Limit remaining work to checking source and supported index choices before client setup. Keep domain validation. | With a bad gateway, unknown choices must report the option error first. Keep supported sets, omitted defaults and stage behavior. |
| F30 | Low | Resolved | [CLI §3](../cli-rules.md) · [cmd/chop/cli.go:42](https://github.com/wingmans/go-chopstick/blob/7ac9ae61d00c1a69b4bbb2242133f3a460a10bb8/cmd/chop/cli.go#L42), [cmd/chop/cli.go:54](https://github.com/wingmans/go-chopstick/blob/7ac9ae61d00c1a69b4bbb2242133f3a460a10bb8/cmd/chop/cli.go#L54), [cmd/chop/cli.go:90](https://github.com/wingmans/go-chopstick/blob/7ac9ae61d00c1a69b4bbb2242133f3a460a10bb8/cmd/chop/cli.go#L90), [cmd/chop/cli.go:116](https://github.com/wingmans/go-chopstick/blob/7ac9ae61d00c1a69b4bbb2242133f3a460a10bb8/cmd/chop/cli.go#L116) | History flags still repeat. Selection and coverage have distinct options and short names. | Share only identical historical settings. Leave command-specific confirmation, year and shorthands local. | Compare help, repeated flags and defaults for backfill, rebuild and coverage before and after. |
| F31 | Low | Resolved | [CLI §5](../cli-rules.md) · [cmd/chop/prices.go:47](../../cmd/chop/prices.go#L47), [cmd/chop/prices.go:61](../../cmd/chop/prices.go#L61), [internal/ingest/prices/run.go:27](../../internal/ingest/prices/run.go#L27), [cmd/chop/run.go:85](https://github.com/wingmans/go-chopstick/blob/7ac9ae61d00c1a69b4bbb2242133f3a460a10bb8/cmd/chop/run.go#L85) | Kong repeats 25 and 2h. CLI paths repeat typed defaults. They can drift, and zero has separate meaning. | Source omitted defaults from existing values. Preserve explicit zero, current paths and direct-call semantics. | Check omitted, zero and positive limits and a custom data root. |

**F31 · 2026-12-29.** Kong repeated price limits and storage paths.
TestViewerAndPriceDefaults passed for omitted, zero and positive settings and a
custom root. Typed defaults now supply shared paths and limits. Direct price
calls are unchanged.

**F30 · 2026-12-29.** Backfill and rebuild duplicated identical settings. A
temporary Go overlay checked both old and shared definitions for help flags,
defaults, rebuild-only confirmation and repeated coverage forms. Both passed.
CLI tests also passed without the overlay.

**F29 · 2026-12-29.** TestInvalidSyncChoicesBeforeGateway first reported
gateway errors for unknown sources and indexes. Both now report selection
errors first. Supported sets and stage checks passed locally.

**F28 · 2026-12-29.** TestServiceFlagsAfterGlobalOptions reproduced both
workers rejecting -help after logging flags. Worker help and unchanged
positional, terminator and ordinary arguments passed the CLI suite.

**F18 · 2026-12-29.** TestViewerAndPriceDefaults first found port 8090. The
viewer now defaults to 8091 and honors overrides. A test listener bound 8091
while 8090 was occupied. The existing process was left alone. No live service
startup.

**F1 reproduction.** In a test-owned temporary root, create a manifest
with `generated_by` equal to `chopstick-edgar-artifacts`, CIK
`0000000123` and accession `0000000123-24-000001` under those two
directories. Parse [the clean command][clean-args] with those identifiers
and the explicit temporary root. Invoke its Run method without a
confirmation flag. It returned nil and the manifest was gone.

**F1 / M06 resolved on 2026-12-29.** Before the fix, the
[CLI regression][clean-test] reproduced the deletion above. Kong rejected
`--confirm` as unknown. The command now requires affirmative confirmation
before calling the operator. [RemoveBundle][cleanup-target] still checks
target identity.

All five cases passed. Omission and `--confirm=false` preserved both
bundles. `--confirm` and `--confirm=true` removed only the requested bundle.
A mismatched accession failed even with confirmation and preserved both.
The command hierarchy and artifact extraction and cleanup tests also passed,
as did `git diff --check`. Verification used only disposable bundles under
`t.TempDir()`. No live data or full suite run.

[clean-args]: https://github.com/wingmans/go-chopstick/blob/7ac9ae61d00c1a69b4bbb2242133f3a460a10bb8/cmd/chop/main_test.go#L163
[clean-test]: https://github.com/wingmans/go-chopstick/blob/7ac9ae61d00c1a69b4bbb2242133f3a460a10bb8/cmd/chop/main_test.go#L254
[cleanup-target]: ../../internal/edgar/artifacts/artifacts.go#L159

#### Operator results and diagnostics

| ID | Priority | Status | Rule and source lines | Evidence and impact | Action | Safeguard, verification and follow-up |
| --- | --- | --- | --- | --- | --- | --- |
| F16 | Medium | Resolved | [CLI sections 1 and 4](../cli-rules.md) · [cmd/chop/ingest.go:56](https://github.com/wingmans/go-chopstick/blob/7ac9ae61d00c1a69b4bbb2242133f3a460a10bb8/cmd/chop/ingest.go#L56), [internal/operator/forex.go:81](../../internal/operator/forex.go#L81), [cmd/chop/register.go:51](../../cmd/chop/register.go#L51), [cmd/chop/daemon.go:64](https://github.com/wingmans/go-chopstick/blob/7ac9ae61d00c1a69b4bbb2242133f3a460a10bb8/cmd/chop/daemon.go#L64) | The ingest report returns the coverage error alone. Failed writes can look successful even on a one-line retry confirmation. | Send multi-line formatting to operator. Propagate write and flush failures for tables and confirmations. | A failing writer must fail each operation. Preserve ordinary totals and show that the underlying retry is not repeated on print failure. |
| F6 | Medium | Resolved | [CLI §4](../cli-rules.md) · [internal/edgar/sec/edgar.go:120](../../internal/edgar/sec/edgar.go#L120), [internal/operator/workflows.go:43](../../internal/operator/workflows.go#L43), [internal/operator/workflows.go:130](../../internal/operator/workflows.go#L130), [internal/edgar/filing/workflow/summary.go:104](../../internal/edgar/filing/workflow/summary.go#L104) | Index plans are logged and filing summaries discarded. `--log=off` can hide requested preview results. | Pass typed results or a writer to the existing operator boundary for index refresh, filings and parse previews. | Capture separate streams with logging off. Check planned files or counts, no requests and unchanged files. |
| F7 | Medium | Resolved | [CLI sections 1 and 4](../cli-rules.md) · [cmd/chop/daemon.go:98](https://github.com/wingmans/go-chopstick/blob/7ac9ae61d00c1a69b4bbb2242133f3a460a10bb8/cmd/chop/daemon.go#L98), [internal/ingest/commands.go:85](../../internal/ingest/commands.go#L85), [internal/ingest/commands.go:236](../../internal/ingest/commands.go#L236), [internal/ingest/edgar/index.go:147](../../internal/ingest/edgar/index.go#L147) | Import returns acceptance. Completion clears active progress. A quick dry run leaves no terminal counts or error in status. | Preserve the most recent preview outcome separately from the last committed import in daemon status. | Finish a short preview and a failing preview before polling. Verify both outcomes in turn and unchanged committed counts. |
| F8 | Medium | Resolved | [CLI §4](../cli-rules.md) · [cmd/chop/ingest.go:79](https://github.com/wingmans/go-chopstick/blob/7ac9ae61d00c1a69b4bbb2242133f3a460a10bb8/cmd/chop/ingest.go#L79), [internal/ingest/prices/selection.go:113](../../internal/ingest/prices/selection.go#L113), [internal/ingest/prices/reprocess.go:40](../../internal/ingest/prices/reprocess.go#L40) | Status warnings and per-symbol progress share the result writer. Consumers get mixed streams. | Send warnings, errors and progress to diagnostics. Keep requested rows and final counts on stdout. | Split captured writers in [internal/ingest/prices/selection_test.go:78](../../internal/ingest/prices/selection_test.go#L78). Verify a conflict once, the remaining row and totals, including quiet logs. |
| F35 | Medium | Resolved | [CLI §2](../cli-rules.md) · [cmd/chop/main.go:76](../../cmd/chop/main.go#L76), [internal/operator/commands.go:180](../../internal/operator/commands.go#L180), [internal/platform/ctxlog/ctxlog.go:51](../../internal/platform/ctxlog/ctxlog.go#L51) | Direct callers with ordinary contexts fall back to the default logger. | Pass the selected logger explicitly through the affected entrypoints. Keep cancellation in context. | With a plain context verify diagnostics reach the supplied writer only, including web and daemon destinations. |

**F35 · 2026-12-29.** TestIndexPreviewUsesCallerLoggerAndReportsWriteFailure,
daemon preview and web listen failure verify selected logging with ordinary
contexts. CLI, operator, SEC, ingest, price and web site packages passed
locally. No live services.

**F7 · 2026-12-29.** TestFinishedPreviewVisibleAfterImportStops first lost both
results. Short success and failure are now visible without changing the
committed 73 examined and 42 queued. Preview status lasts until daemon restart.

**F8 · 2026-12-29.** TestCombinedPriceSelection reproduced warnings on stdout.
Price selection and retained batch tests pass with diagnostics separate from
results even with a discarded logger. Ingest returns partial results with a
separate error.

**F6 · 2026-12-29.** TestIndexAndFilingPreviewsSkipGateway first captured empty
results. All three previews now report counts or plans with logging off and an
invalid gateway. Local fixtures only.

**F16 · 2026-12-29.** Ingest and forex returned nil on a broken writer. Those
tests, Register output failure and TestRetryReportsBrokenOutputAfterOneRequest
now pass. The local listener accepted one retry before the confirmation failed.

#### Command ownership

| ID | Priority | Status | Rule and source lines | Evidence and impact | Action | Safeguard, verification and follow-up |
| --- | --- | --- | --- | --- | --- | --- |
| F11 | Medium | Resolved | [CLI sections 1 and 4](../cli-rules.md) · [internal/operator/maintenance/doctor.go:40](../../internal/operator/maintenance/doctor.go#L40), [internal/operator/maintenance/doctor.go:167](../../internal/operator/maintenance/doctor.go#L167), [internal/operator/maintenance/repair.go:87](../../internal/operator/maintenance/repair.go#L87) | Doctor owns storage walks, result counting and repair policy. A long walk has no cancellation check. | Move the scan and repair decisions to maintenance and terminal output to operator. Check cancellation during the walk. | Cancel a temporary-tree scan. Check prompt return, unchanged files in preview and failure totals. |
| F13 | Medium | Resolved | [CLI §1](../cli-rules.md) · [internal/ingest/membership/sources.go:40](../../internal/ingest/membership/sources.go#L40), [internal/operator/constituents.go:28](../../internal/operator/constituents.go#L28), [cmd/chop/register_calendar.go:33](../../cmd/chop/register_calendar.go#L33) | CLI-specific choices determine which sources and issuers are processed. Direct callers can disagree. | Put source capabilities and enrichment in membership and shared calendar scope in Register. Retain CLI syntax validation. | Compare direct and command results for Nasdaq import-only, S&P, Russell and filtered calendar scope using fixtures. |
| F14 | Medium | Resolved | [CLI §1](../cli-rules.md) · [cmd/chop/daemon.go:15](https://github.com/wingmans/go-chopstick/blob/7ac9ae61d00c1a69b4bbb2242133f3a460a10bb8/cmd/chop/daemon.go#L15), [cmd/chop/daemon.go:28](https://github.com/wingmans/go-chopstick/blob/7ac9ae61d00c1a69b4bbb2242133f3a460a10bb8/cmd/chop/daemon.go#L28), [internal/operator/index_status.go:12](../../internal/operator/index_status.go#L12), [cmd/internal/viewer/viewer.go:46](../../cmd/internal/viewer/viewer.go#L46) | Status delegates already. Failure tables, index reporting and request payloads remain in adapters. | Move message construction beside daemon operations and table formatting into operator. Keep one-line confirmations local. | Compare typed requests and failure tables including empty results, quarter gaps and write failures. Retain the viewer timeout. |

**F14 · 2026-12-29.** Adapters built requests and printed failure and index
tables. Daemon helpers now own payloads. Local command tests and
TestIndexGapsAndFailureTables passed for empty results, gaps and failed writes.
The viewer keeps its 12-second timeout.

**F13 · 2026-12-29.** Source choices and calendar filters lived in command
handlers. Direct selection checks and command tests passed for Nasdaq
import-only, S&P publication, Russell fixtures, set members and extra CIKs.
Register supplies confirmed rows for membership enrichment. No live sources.

**F11 · 2026-12-29.** The canceled temporary scan initially succeeded. Doctor
now checks cancellation during the walk. Doctor tests passed for storage, two
failures and two warnings, and a blocked preview with no database created. No
real repairs.

### Previous findings checked

The dated [sprint results](repository-audit-results.md#sprint-4--2026-12-28)
and [F12 decision](repository-audit-results.md#f12-decision--2026-12-29)
supersede the original findings below. No new CLI ID or reopening.

| IDs | Recheck and disposition |
| --- | --- |
| F2, F3, F32 | Retain previous fixes. [Web exit](../../cmd/chop-web/main.go), [operator output](../../cmd/chop/main.go#L63) and [levels](../../cmd/internal/startup/startup.go#L12) preserve separate errors and precedence. |
| F9, F10, F25, F27 | [Shutdown](../../internal/operator/artifacts_test.go#L12), [connection cancellation](../../internal/platform/transport/transport_test.go#L25), [rebuild](../../internal/operator/maintenance/rebuild_test.go#L131) and [delivery](../../internal/edgar/events/consumer_test.go#L67) regression tests passed in the [December 29 rerun](repository-audit-results.md#verification-on-december-29). |
| F12, F33 | [Shared URL](../cli-rules.md#1-thin-cli-boundary-cmdname) approved. Command help cleanup recorded in [Sprint 1](repository-audit-results.md#sprint-1--2026-12-28). |
| F15, F19, F20, F22, F23 | Retain resume validation, failure bounds, index selection, forex code checks and offline previews. See [Sprint 2](repository-audit-results.md#sprint-2--2026-12-28) and [daemon validation](https://github.com/wingmans/go-chopstick/blob/7ac9ae61d00c1a69b4bbb2242133f3a460a10bb8/cmd/chop/daemon.go#L19). |
| F21, F24, F36 | Batch cap, preserved error causes and cleanup fixes stand. Check [sync loop](../../internal/ingest/prices/sync.go#L106) and [maintenance](../../internal/operator/maintenance/backfill.go). |

### Subcommand cleanup proposals

| Current command | Action | Target | Reason |
| --- | --- | --- | --- |
| All 50 leaves and chop-web | Keep | Existing invocations | No merge justified. Preserve launcher flags, 0/1 exits and the readiness message. |

### Hardcoded values missing overrides

No findings. The
[five storage proposals](repository-audit-results.md#storage-path-decision)
remain declined until two commands need a shared custom location.
F18 already has an override.

## Original CLI review

#### 1. Actionable Findings

| ID | Severity | Rule Ref | Location (`file:line` / symbol) | Issue | Exact Action / Fix |
|----|----------|----------|---------------------------------|-------|--------------------|
| F1 | High | `engineering/cli-rules.md §3` | `cmd/chop/cli.go:163` (`artifactCleanCLI`), `cmd/chop/run.go:295`, `internal/operator/artifacts.go:25` | `artifacts clean` deletes the entire matching bundle without confirmation. The manifest check verifies the target only. | Require an affirmative `--yes` before calling `operator.Artifacts`. Test that omission and `--yes=false` leave the bundle intact. |
| F2 | High | `engineering/cli-rules.md §4` | `cmd/chop/main.go:91`, `cmd/chop-web/main.go:72`, `internal/ingest/prices/reprocess.go:21`, `cmd/internal/viewer/viewer.go:33` | Both entrypoints treat an error containing cancellation as success even when it also contains a work or cleanup failure. Price replay joins earlier failures with cancellation, and the viewer joins its close error with the serving error. | Preserve the existing handling of cancellation alone. Report an independent failure and return 1 when it accompanies cancellation. Test both cases without introducing new signal exit codes. |
| F3 | High | `engineering/cli-rules.md §4` | `cmd/chop/main.go:97` (`Run`), `internal/platform/ctxlog/ctxlog.go:99` | `chop --log=off parse --file=x.sql` exits 1 with both streams empty. `--log=critical` also suppresses the only diagnostic. | Print the final operator error once to stderr independently of the log threshold. Test both quiet levels and preserve service log destinations. |
| F6 | Medium | `engineering/cli-rules.md §4` | `internal/edgar/sec/edgar.go:120`, `internal/operator/ownership.go:39`, `internal/operator/workflows.go:45` | Dry-run plans and counts depend on info logging. `chop --log=off index refresh --noop` succeeds with no output. The local parsing workflow discards its returned summary. | Write the requested plan or counts to the command output writer even with logging disabled. Send only progress to the logger. |
| F7 | Medium | `engineering/cli-rules.md §4` | `cmd/chop/cli.go:74`, `cmd/chop/daemon.go:129`, `internal/ingest/commands.go:215`, `internal/ingest/commands.go:244` | `index import --dry-run` promises a report but prints only acceptance. The daemon logs completion or failure and clears the active state, so a later status check can miss the result. | Keep asynchronous acceptance. Make the last dry-run counts or error available through status after completion and explain where to find them in the acceptance message. Test a run that ends before the first status query. |
| F8 | Medium | `engineering/cli-rules.md §4` | `cmd/chop/ingest.go:79`, `internal/ingest/prices/selection.go:113`, `internal/ingest/prices/reprocess.go:40`, `internal/ingest/membership/russell.go:45`, `internal/register/websites.go:109`, `internal/register/calendar_sync.go:183` | EDGAR lookup errors, conflicting CIK warnings, per-symbol progress and Register replay failures share the report stream. | Send warnings, progress and individual errors to stderr. Preserve stdout report rows and totals. Check callers and add separate stream assertions before changing output. |
| F9 | Medium | `engineering/cli-rules.md §§1,4` | `internal/operator/artifacts.go:136` (`serveArtifacts`) | The shutdown goroutine discards the shutdown error. Closing the listener lets `Serve` return while requests are still draining, so the CLI can exit early. | Wait for shutdown to finish, return its error and force close on timeout. Follow `internal/web/webserver.go:43` and test cancellation during an active request. |
| F10 | Medium | `engineering/cli-rules.md §§1,4` | `internal/platform/transport/transport.go:82` (`Exchange`), `internal/platform/transport/transport.go:61` | After dialing, cancellation leaves a blocked read waiting for the socket deadline. The server also waits for idle connections during shutdown. | Close each active connection on context cancellation, unregister the callback on return and propagate the context error. Test cancellation against a peer that sends no response. |
| F11 | Medium | `engineering/cli-rules.md §§1,4` | `cmd/chop/doctor.go:56` (`runDoctor`), `cmd/chop/doctor.go:222` (`pathSize`), `cmd/chop/doctor_repair.go:29` | The CLI counts failures, walks directory trees, formats storage reports and decides whether to apply repairs. A verbose scan ignores cancellation until the walks finish. | Keep startup settings and client construction in `cmd/`. Move scan, reporting and repair decisions to `internal/operator/maintenance`. Check cancellation during each walk. |
| F12 | Medium | `engineering/cli-rules.md §§1,2` | `cmd/chop/holders.go:24` (`ownershipHoldersCLI.Run`), `cmd/chop/holders.go:53` | The handler queries two stores and Register, enriches the report, suppresses analysis open errors and formats rows using a web component. | Pass the open stores and a writer to an operator workflow for queries, enrichment and rendering. Preserve optional financial data, surface unexpected open errors and keep URL construction independent of the web UI. |
| F13 | Medium | `engineering/cli-rules.md §1` | `cmd/chop/constituents.go:45`, `cmd/chop/constituents.go:102`, `cmd/chop/register_calendar.go:39` | The CLI defines source capabilities, reads index history, combines fetched data with Register identifiers, imports snapshots and assembles calendar membership. | Move the S&P workflow and source listing into the application layer using the existing membership and Register calls. Resolve the calendar set and extra CIKs there once for all three calendar commands. |
| F14 | Medium | `engineering/cli-rules.md §1` | `cmd/chop/daemon.go:13`, `cmd/chop/daemon.go:62`, `cmd/chop/daemon.go:91`, `cmd/chop/daemon.go:114`, `cmd/chop/daemon.go:136`, `cmd/chop/index_status.go:10`, `cmd/internal/viewer/viewer.go:46` | Command and viewer adapters construct daemon payloads. The CLI also interprets responses, totals work and computes contiguous quarter ranges. | Put typed request and response handling beside `daemon.Send`, including the viewer download request. Move status and failure rendering into operator functions that accept a writer. |
| F15 | Medium | `engineering/cli-rules.md §§3,4,5` | `cmd/chop/workers.go:35`, `cmd/chop/workers.go:46`, `cmd/chop/workers.go:62`, `internal/ingest/backfill.go:120`, `internal/edgar/events/consumer.go:51` | `ownership resume` passes nonpositive `--max-attempts` to a consumer that silently substitutes 5. Both workers reject the same input. Resume also discards errors closing the acquisition and broker. | Validate the shared attempt limit before client creation. Keep the JetStream check at startup. Join close errors with the operation error and test explicit zero, negative and omitted limits. |
| F16 | Medium | `engineering/cli-rules.md §§1,4` | `cmd/chop/ingest.go:45`, `cmd/chop/forex.go:63`, `cmd/chop/forex.go:106`, `cmd/chop/register.go:40`, `cmd/chop/register.go:90` | Handlers combine reports, derive counts, filter rows and format tables. Unchecked writes can produce truncated reports with a successful exit. | Move report assembly and rendering into the corresponding application packages. Return write or flush errors and test each renderer with a failing writer. |
| F18 | Medium | `engineering/cli-rules.md §5` | `cmd/chop/cli.go:176`, `internal/platform/outbound/client.go:18` | `artifacts serve` and the default outbound gateway both use `127.0.0.1:8090`. The viewer cannot bind when the gateway is listening there. | Give the viewer a distinct loopback default, such as `127.0.0.1:8091`, and retain its explicit address override. |
| F19 | Medium | `engineering/cli-rules.md §§3,5` | `cmd/chop/daemon.go:54`, `internal/ingest/commands.go:281` | `failures list --limit=501` passes local validation and the daemon silently replaces 501 with 50. | Share the maximum between the command and daemon. Reject explicit values outside 1–500 and reserve 50 for an omitted limit. Show the range in help. |
| F20 | Medium | `engineering/cli-rules.md §3` | `cmd/chop/cli.go:67`, `cmd/chop/daemon.go:103`, `internal/ingest/edgar/index.go:52`, `cmd/chop/daemon_test.go:56` | An empty selection or conflicting `index import` selectors reach the daemon. With `--file=f --latest --command-address=invalid`, the connection error masks the usage error. | Use Kong constraints for competing selectors and validate the optional range bounds before sending. Keep server checks. Replace the transport test’s conflicting file and year with a valid selection and add rejection tests. |
| F21 | Medium | `engineering/cli-rules.md §§3,5` | `cmd/chop/prices.go:42`, `internal/ingest/prices/sync.go:106`, `internal/ingest/prices/sync.go:141` | `prices sync` describes `--max-symbols` and `--max-duration` as stop conditions. The count and timer restart each pass, so the command can exceed the advertised bounds. | State that these limits apply per batch and that `--sync-timeout` bounds the whole sync. Cover a two-pass run and the single-batch behavior in tests. |
| F22 | Medium | `engineering/cli-rules.md §§3,5` | `cmd/chop/forex.go:45`, `cmd/chop/forex.go:155`, `internal/ingest/forex/config.go:26`, `internal/ingest/forex/workflow.go:225` | Export accepts any nonempty currency, so `--currency=USA123` reaches gateway setup. Other forex commands require three letters. Kong help lists the output choices but the field lacks an enum. | Validate both resolved codes with `IsCurrencyCode` before constructing a client. Declare the format enum while preserving current case normalization and explicit flag precedence. |
| F23 | Medium | `engineering/cli-rules.md §§1,5` | `cmd/chop/run.go:119`, `cmd/chop/run.go:255`, `internal/edgar/sec/edgar.go:120`, `internal/edgar/ownership/importer/workflow.go:119` | An invalid gateway setting blocks both `index refresh --noop` and `ownership backfill --noop` before either offline plan starts. | Resolve the HTTP client only for paths that fetch data. Verify both previews with an invalid gateway and local inputs. |
| F24 | Medium | `engineering/cli-rules.md §4` | `cmd/chop/prices.go:139`, `internal/operator/maintenance/setup.go:110`, `internal/operator/maintenance/setup.go:153`, `internal/operator/maintenance/setup.go:225`, `internal/ingest/prices/run.go:257` | Several preflight reports stringify the underlying failure without setting `Cause`. A timed-out price sync wraps only `ErrSyncIncomplete`, losing the deadline for classification. | Set `PreflightError.Cause` to the original or joined failures. Wrap both the incomplete-sync sentinel and the deadline and assert both with `errors.Is`. |
| F25 | Medium | `engineering/cli-rules.md §§1,4` | `internal/operator/maintenance/backfill.go:145` (`Rebuild`), `internal/operator/maintenance/backfill.go:189`, `internal/edgar/events/nats.go:136` | After confirmation, even a canceled context can reach local file removal. The reset loop never checks cancellation and the stream deletion omits the request context. | Check `ctx.Err()` before starting a reset and between destructive steps. Pass `nats.Context(ctx)` to stream deletion. Test a pre-canceled call against temporary fixtures and verify that no deletion starts. |
| F27 | Medium | `engineering/cli-rules.md §§1,4` | `internal/edgar/events/consumer.go:63` (`Consume`), `internal/edgar/events/consumer.go:98`, `internal/edgar/events/consumer.go:118` | A busy queue of malformed or out-of-scope events can keep a canceled worker fetching, terminating or acknowledging messages. These branches continue before checking cancellation. | Check the context before each fetch and before processing a delivery. Use a context-bound fetch with the existing idle timeout and leave interrupted work available for redelivery. |
| F35 | Medium | `engineering/cli-rules.md §2` | `cmd/chop/main.go:70`, `cmd/chop-web/main.go:69`, `internal/operator/commands.go:177`, `internal/ingest/prices/run.go:189` | Application operations retrieve the logger from the context. Direct callers that omit this hidden dependency get the process default logger. | Pass the logger explicitly to the operations that log and forward it to their callees. Verify the supplied writer receives diagnostics without installing a logger in the context. |
| F28 | Low | `engineering/cli-rules.md §3` | `cmd/chop/main.go:121`, `cmd/internal/startup/startup.go:23` | The manual list of single-dash service options depends on argument position. `chop ingest run -help` works, but `chop --verbose ingest run -help` fails on `-e`. | Honor the supported worker aliases with leading global flags. Add tests for both argument orders, flag values and the `--` terminator. |
| F29 | Low | `engineering/cli-rules.md §3` | `cmd/chop/cli.go:254`, `cmd/chop/daemon.go:150`, `cmd/chop/register.go:24`, `cmd/chop/constituents.go:27` | The list command hand-checks the retry stage enum. Register sources and constituent index choices live in help or downstream checks, so a bad gateway can mask an invalid choice. | Bind the stage choices once for list and retry, with retry required. Declare source and operation-specific index enums before client creation. Retain domain checks for non-CLI callers. |
| F30 | Low | `engineering/cli-rules.md §3` | `cmd/chop/cli.go:38`, `cmd/chop/cli.go:48`, `cmd/chop/cli.go:81`, `cmd/chop/cli.go:108`, `cmd/chop/cli.go:179`, `cmd/chop/cli.go:244` | Historical scope, filing filters and daemon addresses are repeated across leaves. The set shorthand and help already differ. | Embed common historical, selection and connection fields in the applicable commands. Keep `--year` off coverage and `--confirm` local to rebuild. |
| F31 | Low | `engineering/cli-rules.md §§3,5` | `cmd/chop/run.go:26`, `cmd/chop/run.go:85`, `cmd/chop/config.go:42`, `internal/config/config.go:49`, `internal/ingest/prices/run.go:27`, `cmd/chop/prices.go:42` | Service paths, SEC identity, forms and price bounds have parallel definitions. Direct price configs with zero limits have no symbol cap or sync timeout while Kong supplies 25 symbols and 2h. | Populate Kong variables from the existing config defaults and price constants. Document the explicit zero behavior and test omitted versus zero limits. |
| F32 | Low | `engineering/cli-rules.md §5` | `cmd/internal/startup/startup.go:10`, `internal/platform/ctxlog/ctxlog.go:103`, `cmd/chop/cli.go:35` | An invalid `CHOP_LOG_LEVEL` silently falls back to info, while Kong rejects the same value supplied via `--log`. | Validate the winning value at startup. Preserve the service verbose shortcut and ensure a valid flag still overrides a malformed environment setting. |
| F33 | Low | `engineering/cli-rules.md §3` | `cmd/chop/cli.go:8`, `cmd/chop/cli.go:68`, `cmd/chop/constituents.go:27`, `cmd/chop-web/main.go:21` | All 229 production `help` tags end in a period. Five command-address descriptions begin with lowercase “ingest” and the sync index description starts with an identifier. | Remove terminal periods, capitalize “Ingest” and start the index help with “Select an index”. Check the tags across both binaries. |

#### 2. Subcommand Remerge / Cleanup Plan

No findings.

#### 3. Hardcoded Values Missing Overrides

| Location (`file:line`) | Current Hardcoded Value | Proposed Flag & Env Var | Proposed Default |
|------------------------|-------------------------|-------------------------|------------------|
| `internal/web/site/routes.go:29`, `internal/web/handlers/ownership/handlers.go:37` | Charts and ownership use `market.db` at the data root even when price setup and sync select another database. | `chop-web --market-db` / `CHOP_MARKET_DB` | `<data>/market.db` |
| `internal/web/site/routes.go:29` | Charts cannot read a custom database created with `setup --forex --database`. | `chop-web --forex-db` / `CHOP_FOREX_DB` | `<data>/forex.db` |
| `internal/web/site/routes.go:26`, `internal/operator/workflows.go:38`, `internal/operator/workflows.go:57` | Raw documents, News and local parsing assume the default cache even when ingest uses `--filings-dir`. | Reuse `--filings-dir` / `CHOP_FILINGS_DIR` for web and local parsing | `<data>/cache/filings` |
| `internal/operator/workflows.go:37`, `internal/operator/workflows.go:138` | Local parse and filing downloads always write to `parsed` even when process and web share a custom directory. | Reuse `--parsed-dir` / `CHOP_PARSED_DIR` on `parse` and `filings` | `<data>/parsed` |
| `internal/config/config.go:54`, `internal/config/config.go:57`, `internal/config/config.go:58`, `cmd/chop/maintenance.go:48` | Historical backfill cannot select the database paths provisioned with setup flags. | Reuse `--polling-db` / `CHOP_POLLING_DB`, `--analysis-db` / `CHOP_ANALYSIS_DB` and `--ownership-db` / `CHOP_OWNERSHIP_DB` on `backfill` | `<data>/polling.db`, `<data>/analysis.db`, `<data>/ownership.db` |

[src-run-140]: https://github.com/wingmans/go-chopstick/blob/8a3665d4e738e8d6c2a5a89eb261f58546c25ac5/cmd/chop/run.go#L140
[src-forex-48]: https://github.com/wingmans/go-chopstick/blob/7ac9ae61d00c1a69b4bbb2242133f3a460a10bb8/cmd/chop/forex.go#L48
