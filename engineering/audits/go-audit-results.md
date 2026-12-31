# Go code review

## Command handlers

**40 · GO-03 · 2026-12-31 · Review complete.** At `bfe8eea`, the
[technical CLI review](cli-iaudit-findings.md#command-handlers) found
five local simplifications in `cmd/chop`. All remain open. The temporary
comparison of 50 command help pages found no change from omitting three
unused Kong variables. No command, flag, default or test was changed.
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
| GO-02c | Low | Open | [Existing types][simple39] · [caller](../../cmd/chop/run.go#L399) · [lint](../../internal/operator/taxonomy.go#L216) · [coverage](../../internal/operator/taxonomy.go#L265) | The CLI passes both validated year bounds in Filter and copies of them in TaxonomyConfig. Both scans repeat the [SEC year check](../../internal/edgar/sec/index_reader.go#L198). The JSON selection uses the copies. | Use Filter for selection and JSON metadata. Remove the duplicate bounds, arguments and inYearRange in this package. Preserve JSON field names. | Repeat the eight selections below and compare both counts and metadata. |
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
[art30]: ../../cmd/chop/run.go#L348
[worker30]: ../../cmd/chop/worker_startup.go#L73
[store30]: ../../internal/ingest/edgar/polling/store/discoveries.go#L42
[pub30]: ../../internal/ingest/edgar/polling/outbox.go#L34
[fail30]: ../../internal/ingest/polling.go#L10
[boundary30]: ../architecture.md#source-tree
