# Go code review

## CLI follow-up verification

The [register](repository-audit-results.md#cli-follow-up) records the
commits for the [taxonomy scans](../../internal/operator/taxonomy.go)
and [coverage report](../../internal/edgar/filing/report/report_test.go).

**57 · GO-02c · 2026-12-31.** Removed the second pair of bounds and the
repeated checks in both taxonomy scans. Compared JSON against 6ed7cc2 apart
from generation time. Lint and coverage each selected both local fixtures for
2025. Neither fixture matched ranges ending in 2024 or starting in 2026.
All eight selections, counts and metadata matched.

**58 · GO-04c · 2026-12-31.** Reproduced zero selection bounds with a 2024
filter and filings in two years. The existing report test now checks one
filing, both year fields and the four missing quarters together. Report,
workflow and operator tests passed. CLI preview, totals and JSON excluding
generation time matched 6ed7cc2 with disposable analysis storage.

## Filing packages

**41 · GO-04 · 2026-12-31 · Review complete.** At `e61494c`, five
findings opened. Two concern lost errors in coverage reports. Three
cover year selection, request order and a redundant assignment.
[Implementation][todo41] awaits review.

Applied the [review strategy](README.md#review-strategy) to the 30
handwritten production Go files in `internal/edgar/filing` and its
subpackages. Scanned 159 functions for forwarding, extra arguments and
discarded results. Traced report selection, resource ownership and fact
selection through their callers and tests. Excluded four generated files.

### Coverage report completion

| ID | Priority | Status | Rule and source lines | Evidence and impact | Action | Safeguard, verification and follow-up |
| --- | --- | --- | --- | --- | --- | --- |
| GO-04a | Medium | Open | [Cleanup][io41] · [WriteJSON](../../internal/edgar/filing/report/json.go#L25) · [caller](../../internal/operator/workflows.go#L124) | A temporary Go overlay returned os.ErrClosed after closing the output file. WriteJSON returned nil, so Coverage can announce success after a late output failure. | Join the file close error with the encoding result. | Repeat with a temporary destination. Require errors.Is to find the close error and preserve any earlier write error. |
| GO-04b | Medium | Open | [Cleanup][io41] · [Build](../../internal/edgar/filing/report/report.go#L113) · [master index](../../internal/edgar/filing/report/report.go#L119) | Build discarded simulated close failures from both the read-only analysis store and master file. With an absent master only the open error survived. | Preserve both cleanup errors alongside the build result. | Repeat with a disposable store, first with the master present and then missing. Check each applicable cause with errors.Is. |

### Coverage selection and ordering

| ID | Priority | Status | Rule and source lines | Evidence and impact | Action | Safeguard, verification and follow-up |
| --- | --- | --- | --- | --- | --- | --- |
| GO-04c | Low | Resolved | [Coverage][coverage41] · [Filter](../../internal/edgar/sec/index_reader.go#L198) · [copied bounds](https://github.com/wingmans/go-chopstick/blob/8a3665d4e738e8d6c2a5a89eb261f58546c25ac5/internal/edgar/filing/report/report.go#L125) · [quarters](https://github.com/wingmans/go-chopstick/blob/8a3665d4e738e8d6c2a5a89eb261f58546c25ac5/internal/edgar/filing/report/inventory.go#L105) | With one filing each in 2024 and 2025, setting 2025 only in Filter selected one filing but omitted both year bounds from selection and all four missing quarters. Copying the range into Config restored them. The [CLI](https://github.com/wingmans/go-chopstick/blob/8a3665d4e738e8d6c2a5a89eb261f58546c25ac5/cmd/chop/run.go#L283) supplies both copies today. | Use Filter for validation, selection and index requests. Remove the extra bounds in [CoverageConfig](https://github.com/wingmans/go-chopstick/blob/8a3665d4e738e8d6c2a5a89eb261f58546c25ac5/internal/operator/workflows.go#L89) and Config and the [second filter](https://github.com/wingmans/go-chopstick/blob/8a3665d4e738e8d6c2a5a89eb261f58546c25ac5/internal/edgar/filing/report/report.go#L160). Preserve JSON field names. | Update the [existing case](https://github.com/wingmans/go-chopstick/blob/8a3665d4e738e8d6c2a5a89eb261f58546c25ac5/internal/edgar/filing/report/report_test.go#L40) to check the selected year and missing quarters together. Compare CLI counts and JSON. |
| GO-04d | Low | Open | [Coverage][coverage41] · [grouping](../../internal/edgar/filing/report/inventory.go#L141) · [sort](../../internal/edgar/filing/report/report.go#L225) | Three missing filings for CIK 123 produced three request orders in 24 identical CLI runs. Map iteration varies. The sort compares Year, which is zero for all filing requests. Counts and contents were stable. | Break ties for the same CIK using the requested form and year. Keep index requests ordered by year. | Repeat coverage for a 2024 10-K and 10-Q plus a 2025 10-Q. Compare the acquisition arrays. Exact ordering is a reproducibility improvement. |

### Statement rows

| ID | Priority | Status | Rule and source lines | Evidence and impact | Action | Safeguard, verification and follow-up |
| --- | --- | --- | --- | --- | --- | --- |
| GO-04e | Low | Open | [Simplicity][simple41] · [row creation](../../internal/edgar/filing/normalize/statements.go#L69) · [selection](../../internal/edgar/filing/normalize/facts.go#L31) | The map already holds the row pointer. Selection changes the row in place. Writing the pointer back after each fact suggests it could have changed. | Remove only the [second assignment](../../internal/edgar/filing/normalize/statements.go#L83). | A temporary overlay omitted that line. All 13 available normalization tests passed. Normalized JSON was byte-identical for the 10-K, 10-Q, 8-K and both quarterly excerpts. Repeat on implementation. |

### Filing verification

- Rechecked [GO-01a–b](#analysis-store-lifetime). The four processing
  paths preserved close errors and left borrowed stores usable. GO-04b
  concerns a separate reader in the coverage report.
- Rechecked [GO-01c–d](#filing-download-and-cache-paths) and
  [GO-01e](#period-keys). Offline replay stored both quarterly USD totals
  and relative paths. Explicit and indexed parsing reused one filing each.
  Preview left files unchanged. Both period tests passed.
- The checks for [EDGAR-10][liabilities41] and [EDGAR-11][ratios41] passed.
  [TEST-07a–b][quarter41] and [TEST-08a–b][recovery41] rejected all eleven
  earlier faulty inputs and code variants. Other prior findings outside
  these paths remain unverified.
- The combined run passed 133 parser, filing, handler, operator, processing
  and polling tests and 53 command tests. The optional quarterly corpus
  was unavailable. Excluded real-data, listener and broker cases. Close
  failures were simulated. No production files changed.

[io41]: ../cli-rules.md#4-io-signals-and-exit-codes
[coverage41]: ../../docs/edgar/validation.md#expected-set-coverage
[simple41]: ../go-rules.md#readable-workflows
[todo41]: ../../TODO.md#go-04-filing-packages
[liabilities41]: test-audit-results.md#liabilities-across-instances
[ratios41]: test-audit-results.md#ratios-across-issuers
[quarter41]: test-audit-results.md#quarterly-evidence-and-duplicate-facts
[recovery41]: test-audit-results.md#recovery-across-failed-writes-and-restarts

## Command handlers

**40 · GO-03 · 2026-12-31 · Review complete.** At `bfe8eea`, the
[technical CLI review](cli-iaudit-findings.md#command-handlers) found
five local simplifications. The temporary comparison of 50 command help
pages found no change from omitting three unused Kong variables. The
[follow-up](cli-iaudit-findings.md#cli-follow-up) resolved all five.
The [functional review](../../TODO.md#cli7-review-cli-consistency-and-syntax)
still awaits maintainer sign-off.

## Operator workflows

**39 · GO-02 · 2026-12-31 · Review complete.** At `397412d`, five
findings opened. Two report paths hide close failures. The other three
are simplifications. No implementation changes.

Used the [review strategy](README.md#review-strategy) and
[Go conventions](../go-rules.md). Scanned all 21 production Go files
(104 functions) under `internal/operator`, including maintenance, for
forwarding calls, large argument lists and ignored results. Traced the
callers below and checked the relevant tests. This was a technical review.
[Follow-up][todo39] awaits approval.

### Report completion

| ID | Priority | Status | Rule and source lines | Evidence and impact | Action | Safeguard, verification and follow-up |
| --- | --- | --- | --- | --- | --- | --- |
| GO-02a | Medium | Open | [Cleanup][io39] · [JSON file](../../internal/operator/taxonomy.go#L300) | A temporary Go overlay wrapped the file returned by Create. Close released the file and returned io.ErrClosedPipe. Taxonomy returned nil. A late report failure can go unnoticed. | Join the owned file's close error with the encoding result. Leave the supplied writer open. | Repeat with a file destination. Require the close error. Retain [writer and destination checks](../../internal/operator/reports_test.go#L126). |
| GO-02b | Medium | Open | [Cleanup][io39] · [ownership status](../../internal/operator/ownership.go#L120) · [store](../../internal/edgar/ownership/store/store.go#L120) | Injecting a sentinel after closing a temporary read-only store left Ownership returning nil. With a failed writer only the write error survived. | Join the close error with the status result on every return. | Repeat [status](../../internal/operator/reports_test.go#L102) with both writers. Check both causes with errors.Is. |

### Selection and dispatch

| ID | Priority | Status | Rule and source lines | Evidence and impact | Action | Safeguard, verification and follow-up |
| --- | --- | --- | --- | --- | --- | --- |
| GO-02c | Low | Resolved | [Existing types][simple39] · [caller](https://github.com/wingmans/go-chopstick/blob/8a3665d4e738e8d6c2a5a89eb261f58546c25ac5/cmd/chop/run.go#L399) · [lint](https://github.com/wingmans/go-chopstick/blob/8a3665d4e738e8d6c2a5a89eb261f58546c25ac5/internal/operator/taxonomy.go#L216) · [coverage](https://github.com/wingmans/go-chopstick/blob/8a3665d4e738e8d6c2a5a89eb261f58546c25ac5/internal/operator/taxonomy.go#L265) | The CLI passes both validated year bounds in Filter and copies of them in TaxonomyConfig. Both scans repeat the [SEC year check](../../internal/edgar/sec/index_reader.go#L198). The JSON selection uses the copies. | Use Filter for selection and JSON metadata. Remove the duplicate bounds, arguments and inYearRange in this package. Preserve JSON field names. | Repeat the eight selections below and compare both counts and metadata. |
| GO-02d | Low | Open | [Forwarding][simple39] · [caller](../../internal/operator/ownership.go#L21) · [ImportOwnership](../../internal/operator/workflows.go#L146) | The only caller already imports the importer. This exported function forwards all three arguments and both results unchanged. | Call ownershipimporter.Run directly in runOwnership and remove the wrapper. | Search tracked Go files for ImportOwnership. Rerun importer, preview and writer checks. |
| GO-02e | Low | Open | [Single use][simple39] · [ProcessSubmissions](../../internal/operator/commands.go#L273) · [parse](../../internal/operator/workflows.go#L34) | One file selects the source to log. Another repeats that choice to dispatch the same config. Only ProcessSubmissions calls parse. | Keep the local processing config and the explicit file or index call together in ProcessSubmissions. Retain the shared processingResult. | Compare explicit, indexed and index-free replay, previews, logging and output errors. |

### Operator verification

- Rechecked [GO-01c and GO-01d](#filing-download-and-cache-paths). The
  direct call and single cache root remain. The offline CLI replayed both
  quarterly excerpts with the expected USD totals. Explicit and indexed
  parsing each reused one. Previews preserved files and a bad writer
  produced exit 1.
- For each of taxonomy lint and coverage, a 2025 range and a single 2025
  year selected both excerpts. Ending in 2024 or starting in 2026 selected
  none. The JSON recorded the requested bounds in each case.
- Keep [backfill and rebuild][rebuild39]
  distinct. Rebuild checks infrastructure before changing the stream.
  [Doctor repair](../../internal/operator/maintenance/repair.go#L82)
  rechecks the databases because its plan may be stale.
- All 44 selected operator, importer and filing workflow tests passed.
  Two listener cases were excluded, including the only maintenance test.
  No real close failure, live rebuild, broker or upstream was exercised.
  Prior findings outside these paths remain unverified.

[io39]: ../cli-rules.md#4-io-signals-and-exit-codes
[simple39]: ../go-rules.md#readable-workflows
[todo39]: ../../TODO.md#go-02-operator-workflows
[rebuild39]: ../../internal/operator/maintenance/backfill.go#L145

## Period keys

**37 · GO-01e · 2026-12-31 · Resolved.** At `79abbfc`, every
[classification][class37] returned the period key twice. The
[statement builder][stat37] discarded the second copy. The
[summary][sum37] now collects unique keys from the selected rows, using
the same ordering as before. Both callers and the two period tests now
use just the group and key.

Normalized JSON matched byte for byte on the tracked 10-K, 10-Q and 8-K
samples and both quarterly excerpts. The comparison covered fiscal years,
quarters, year-to-date periods and instants, including their order.
Formatting and changed-line `wsl_v5` checks passed.

Across 33–37, 134 selected tests passed on the combined code. The optional
quarterly corpus was unavailable. The live-data smoke test and the TCP
listener test were excluded. The eleven bad-input and faulty-code cases
in 33–34 were rejected again. The close-error probe and offline CLI
comparisons in 35–36 also passed again.

[class37]: ../../internal/edgar/filing/normalize/view.go#L190
[stat37]: ../../internal/edgar/filing/normalize/statements.go#L56
[sum37]: ../../internal/edgar/filing/normalize/view.go#L157

## Filing download and cache paths

**36 · GO-01c, GO-01d · 2026-12-31 · Resolved.** At `bc1a7cb`,
[DownloadFilings][cmd36] passed nine arguments to a helper used nowhere
else. The operator and four tests passed the cache root twice. All agreed, so
no incorrect selection was observed. The command now calls the workflow
directly. [Local selection][path36], [replay][cache36] and [indexed
downloads][index36] read the cache root from the processing config.

Before and after, the offline CLI planned two quarterly excerpts without
a master index. Replay stored both expected USD totals with relative
source paths. Indexed and explicit parsing each reused the selected
filing. Preview counts, logging and unchanged files matched. An unwritable
output stream still produced exit 1.

All 37 selected operator, workflow and CLI tests passed, including
wrong-accession rejection. Formatting and changed-line `wsl_v5` checks
passed. Download tests used a local transport. The unrelated artifact
listener test was excluded. No external services ran.

[cmd36]: ../../internal/operator/commands.go#L248
[path36]: ../../internal/edgar/filing/workflow/local.go#L114
[cache36]: ../../internal/edgar/filing/workflow/reprocess.go#L21
[index36]: ../../internal/edgar/filing/workflow/workflow.go#L143

## Analysis store lifetime

**35 · GO-01a, GO-01b · 2026-12-31 · Resolved.** At `c191754`, a
temporary Go overlay made the [store][close35]
return a sentinel error after closing a disposable database. All four
owners reported success. Missing files and cancellation hid the close
error too.

[Download][download35], [local files][local30], [local selection][batch30]
and [single submission][single30] now return the close failure. The same
probe found both errors with `errors.Is` for missing inputs and for
cancellation after opening. All four left a borrowed store readable.
Preview worked with an absent database. [Saving][save35] and
[reuse][read35] use the attached store directly.

All 30 workflow, analysis store and worker tests passed offline, including
cold processing, reuse and failed replacement. Changed lines passed
`wsl_v5` and formatting checks. The close error was simulated. No live
worker or broker ran.

[download35]: ../../internal/edgar/filing/workflow/workflow.go#L32
[save35]: ../../internal/edgar/filing/workflow/persistence.go#L66
[read35]: ../../internal/edgar/filing/workflow/reuse.go#L66
[close35]: ../../internal/edgar/filing/store/store.go#L71

## Code simplicity baseline

**30 · GO-01 · 2026-12-31 · `3f95f42`.** First review of these paths
against the [Go conventions](../go-rules.md) using the
[review strategy](README.md#review-strategy). Reviewed clean application
code. No code or test changes. One cleanup error risk and four local
simplifications. The [register][follow35] tracks the proposals.

### Analysis store findings at review

| ID | Priority | Status | Rule and source lines | Evidence and impact | Action | Safeguard, verification and follow-up |
| --- | --- | --- | --- | --- | --- | --- |
| GO-01a | Medium | [Resolved](#analysis-store-lifetime) | [Cleanup](../cli-rules.md#4-io-signals-and-exit-codes) · [persistence.go:101](../../internal/edgar/filing/workflow/persistence.go#L101) · [store.go:71](../../internal/edgar/filing/store/store.go#L71) | The store joins statement and database close errors. The callback discards both, so the caller can report success after a cleanup failure. Static finding only. | Return the close error to the owner and join it with any processing error. | Check all four attachment sites below. Preserve errors on early return and cancellation. Never close a borrowed store. |
| GO-01b | Low | [Resolved](#analysis-store-lifetime) | [Explicit dependencies][simple30] · [saveViews][save35] · [hasReusableFilingView][read35] | Both functions request a store and defer an empty callback. Every non-preview path already attached the handle. | Use the attached store in these two functions. Keep acquisition and cleanup at the entry points. | Run cold processing, reuse, failed replacement and preview. Preserve the worker's borrowed connection. |

The owners are [download][download35],
[explicit files][local30], [indexed or cached filings][batch30] and a
[single submission][single30]. The single path can borrow a batch store.
Cache replay calls [processSubmission][replay30] with the attached config.
Previews return before [persistence][save30] and skip both
[reuse queries][reuse30]. The extra lookups do not open more connections.
No SQLite close failure was induced.

### Command and filing workflow

| ID | Priority | Status | Rule and source lines | Evidence and impact | Action | Safeguard, verification and follow-up |
| --- | --- | --- | --- | --- | --- | --- |
| GO-01c | Low | [Resolved](#filing-download-and-cache-paths) | [Single use][simple30] · [DownloadFilings][cmd36] · [direct call](../../internal/operator/commands.go#L267) | One caller unpacks the config into nine arguments across two files. The helper sets the directory and preview fields that [ProcessFilings](../../internal/edgar/filing/workflow/workflow.go#L30) immediately overwrites. | Call the workflow directly from DownloadFilings using the existing config and shared result writer. | Preserve logging, preview counts, selected paths, reuse and output errors. |
| GO-01d | Low | [Resolved](#filing-download-and-cache-paths) | [Parameters][simple30] · [operator](../../internal/operator/workflows.go#L37) · [ProcessLocalFilings][batch30] · [processIndexRecord](../../internal/edgar/filing/workflow/workflow.go#L132) | Passing the cache root twice allows file lookup and stored source paths to disagree. The one production caller and four local test calls supply the same directory as FilingsDirectory. | Use ProcessingConfig.FilingsDirectory for local selection, cache replay and indexed records. Remove the duplicate directory argument at those calls. | Repeat explicit file, indexed, preview and index-free replay checks. Keep wrong-accession rejection. |

### Normalization

| ID | Priority | Status | Rule and source lines | Evidence and impact | Action | Safeguard, verification and follow-up |
| --- | --- | --- | --- | --- | --- | --- |
| GO-01e | Low | [Resolved](#period-keys) | [Readable workflows][simple30] · [classifyPeriod][class37] · [statements][stat37] | Every branch returns the key twice. Statements discard the label and the [summary][sum37] reads only map keys. | Return group and key. Collect summary periods as a set, as [statementGroups](../../internal/edgar/filing/normalize/statements.go#L236) does. | Check the two production callers and both period tests. Preserve quarterly, fiscal, year-to-date and instant keys and their order. |

### Boundaries worth keeping

- [Command dispatch](../../cmd/chop/main.go#L122) binds context for the
  executable and five test calls. [Artifact options][art30] serve four
  operations. Confirmation stays in the cleanup command. [Worker
  startup][worker30] checks each store before connecting to JetStream.
- [matchesFiler](../../internal/edgar/filing/workflow/reprocess.go#L85)
  handles joint filers. Keep the separate checks for [source identity
  and reuse][reuse30] and the order of JSON, SQLite and fingerprint writes.
- [Discovery](../../internal/ingest/edgar/polling/polling.go#L11) assigns
  event identity. [Storage][store30] commits accession and message
  together. [Publication][pub30] records acknowledgment after delivery.
  These steps have distinct retry behavior. The [failure store][fail30]
  limits the worker's access through the [ingest API][boundary30].

### Verification and limits

Checked tracked callers in `cmd` and `internal`, including tests. Reran
32 focused tests with `go test -mod=readonly -count=1` across the CLI,
operator, normalization, workflow, polling and polling store. All passed.
In a new temporary root without a master index, preview planned both
quarterly excerpts and stored zero rows. Unfiltered `chop parse --reprocess`
stored both expected USD totals. Source bytes were unchanged.

See the [CLI](test-audit-results.md#cli-test-baseline), [normalization
findings](test-audit-results.md#parsing-and-normalization-baseline) and
[recovery checks](test-audit-results.md#ingest-and-recovery-baseline).
EDGAR-10 and EDGAR-11 were open at review time. See the
[subsequent fixes](repository-audit-results.md#filing-calculations).
No live services, full-suite run, lint or performance claims.
Other workflows remain unreviewed.

[follow35]: repository-audit-results.md#filing-workflow-follow-up

[simple30]: ../go-rules.md#readable-workflows
[local30]: ../../internal/edgar/filing/workflow/local.go#L17
[batch30]: ../../internal/edgar/filing/workflow/local.go#L65
[single30]: ../../internal/edgar/filing/workflow/submission.go#L45
[replay30]: ../../internal/edgar/filing/workflow/reprocess.go#L73
[save30]: ../../internal/edgar/filing/workflow/submission.go#L110
[reuse30]: ../../internal/edgar/filing/workflow/reuse.go#L12
[art30]: https://github.com/wingmans/go-chopstick/blob/8a3665d4e738e8d6c2a5a89eb261f58546c25ac5/cmd/chop/run.go#L348
[worker30]: ../../cmd/chop/worker_startup.go#L73
[store30]: ../../internal/ingest/edgar/polling/store/discoveries.go#L42
[pub30]: ../../internal/ingest/edgar/polling/outbox.go#L34
[fail30]: ../../internal/ingest/polling.go#L10
[boundary30]: ../architecture.md#source-tree
