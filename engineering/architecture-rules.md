# Architecture rules

The [architecture guide][current] describes the running system.
Use these rules to place new responsibilities and identify decisions
that callers share.

## Feature ownership

Follow a feature from its entry point to the result the user sees.
Keep related decisions together in the package that owns the behavior.
When a report needs data from several stores, the package that owns the
report coordinates the reads and decides which results it can show.
The web page controls how it presents results and warnings. Under the
[CLI rules][cli], a command can print a one-line confirmation.
`internal/operator` formats terminal tables and multi-line reports.

Use the parts of vertical slice architecture and Clean Architecture that
help here. Organize by feature and keep shared calculations independent
of HTTP, CLI and transport details. A feature can use the existing Go
packages directly. Avoid creating a layer, interface or duplicate model
just to match an architectural diagram.

## Report calculations

Keep reports simple. Compute running totals and percentages from the
underlying records when the report runs. Share the calculation across
the CLI and web so both give the same answer.

Use a temporary table when several steps need the same intermediate
result. Keep its lifetime tied to the operation. Too many temporary
tables make the workflow harder to follow. A permanent table for each
report also duplicates data and clutters the schema.

Before storing a derived result, measure the cost of calculating it on
demand. Weigh the time saved against the cost of keeping another copy
accurate when inputs change or are reprocessed.

## Design decisions

When a design choice involves a meaningful trade-off, the maintainer
decides. Present the options, explain their consequences and recommend
one. Wait for the maintainer's decision before implementing that choice.
For example, show the measured cost of a slow report before proposing a
permanent summary table.

## External data access

Use retained local files and databases first. Keep processing, replay,
reports and verification offline whenever the required inputs are local.
Use local fixtures to test downloads.

The [outbound client][client] requires every external HTTP request to go
through the shared [proxy][gateway] running in Docker. Keep that requirement
in the connection code. Deployments can configure the proxy address and
credentials, but callers cannot switch off proxy routing.

This keeps all Chopstick processes within a shared request budget for
each provider and reduces the risk of a block. The SEC and its subdomains
share one limit, while the ECB and Wikipedia each have their own.

Before using a new endpoint, check the [proxy rules][policy] and add a
rule if needed. If the proxy is unavailable, report the outage and keep
using local data. Never fall back to a direct external connection.

## Retry and recovery

Retry temporary failures with exponential backoff. Increase the delay
after each failed attempt up to a cap. Add a little random variation so
workers recovering from the same outage spread their requests out.
Respect the provider's retry instructions for outbound requests.

Once a parser identifies a defect in the raw data that will recur on the
same input, flag the filing for operator review and continue with the
next filing. Withhold results that depend on the defective input.

### Filing review

Keep a filing on the operator's review list when the parser reports
malformed XBRL (`xbrl_error`) or a broken reference (`xbrl_reference`).
Saving partial results or acknowledging the queue message leaves the
review open. Close it when a clean replay resolves the defect or the
operator explicitly dismisses it.

Dismissal closes the review item only. Keep the diagnostic visible, show
independently supported figures and [withhold calculations][correctness]
that still depend on the defective evidence.

### Current behavior

The [outbound client][client] backs off on HTTP 429 responses and honors
`Retry-After` up to its delay cap. [SEC downloads][download] also use a
[throttling delay][delay] when scheduling redelivery. Financial and
ownership processing use the [same retry hook][extraction] with ceilings
of 1, 2, 4, 8 and then 16 minutes. Jitter selects the upper quarter of
each interval. The [consumer][consumer] still enforces the attempt limit.

The [review key](../internal/edgar/filing/store/store.go#L112) binds
dismissal to the source digest and extraction diagnostics. Processing
updates that state with the filing view. Queue acknowledgement can
resolve a delivery failure without closing the review. See the
[recovery checks](audits/repository-audit-results.md#processing-and-recovery).

## Missing raw filings

During development, processing should identify the missing filing and
report which results it blocks. The operator decides when to ask ingest
to fetch it. This gives the operator a chance to investigate data quality
before filling the gap. Ingest owns the download and its retries.
Indexed local processing warns and continues. A missing queued source
leaves a processing failure for manual retry after the source is restored.

The long-term goal is for processing to request the missing filing from
ingest automatically. The same [correctness rule][correctness] applies
in both cases.

## Package hierarchy

Group related packages so a reader can find a feature by its purpose.
Within ingestion, start with the kind of data, then the source. For
example, [membership](../internal/ingest/membership/) owns the workflow
and keeps the iShares and Wikipedia readers under its own `internal/`.
Prices and forex follow the same pattern for Yahoo and ECB.

Use a nested `internal/` when Go should restrict who can import a
package. A directory can group packages without containing Go code or
introducing a forwarding API. Keep closely related functions in the
same package when separate files are enough.

When reviewing a new source, ask where a reader would look for it,
which code is specific to the provider and which callers need access.
Add only the packages needed by the current source.

## Filing ownership and recovery

Ingest owns discovery, selection, acquisition and the retained raw file.
Processing owns interpretation and the results derived from that file.
Each store owns its writes and transaction boundaries. The worker reports
the outcome of its stage. The shared event consumer handles redelivery
and acknowledgement. The operator decides when to retry exhausted work.
The viewer reads committed results and presents them with their evidence.

For example, after a download exhausts its attempts, the operator can
inspect the failure with `chop failures list`. On an [operator retry][requeue],
ingest resets the attempt count and republishes the work. The failure
stays visible until the worker succeeds.

### A 10-K from discovery to display

Follow Microsoft's [10-K fixture][sample], accession `0001193125-26-323660`.
This trace assumes the configured company set includes Microsoft and
selection enables 10-Ks.

1. The [polling store][discoveries] saves the accession and its outgoing
   event together in `polling.db`. The [publisher][outbox] marks the event
   sent after JetStream confirms receipt. Failed publication leaves it
   pending.
2. [Selection][selection] checks the form and company. If publishing the
   selection fails, the consumer returns the original message for
   redelivery. [Acquisition][download] reuses the [local file][raw] or
   downloads it through the proxy. It publishes the download event once
   the file is ready.
3. The [processing worker][extraction] opens the local submission. The
   [filing workflow][workflow] checks the accession and reuses eligible
   results or parses the filing. It [writes the views][persistence] and
   the [analysis store][store] commits the filing and dividend views
   together. The source fingerprint and Register profile are separate
   writes.
4. On success, the [consumer][consumer] clears any prior stage failure
   before acknowledging the message. A failed cleanup requests redelivery.
   A committed filing can already be visible at this point.
5. The [filing page][detail] reads the stored view by CIK and accession.
   The [local fixture test][detail-test] checks that the page shows
   $331.8B in revenue and a gross margin of 67.94%.

The [handoff tests][queue-tests] use separate local submissions to check
queue recovery. The [workflow tests][workflow-tests] check that a failed
replacement cannot make old results eligible for reuse. The development
rules for [missing inputs](#missing-raw-filings) and [filing review][review]
describe how to handle gaps that retries alone cannot resolve.

## Current examples

- The [CLI command][command] and [web handler][handler] both ask Register
  for the [holder report][report]. Register combines holdings, stock split
  history and shares outstanding. The [CLI][terminal] and [web page][web]
  call [PercentOut][percent] to calculate each holder's percentage using
  the share count for the quarter of that position.
  [Finding O4][audit] records the change and its regression checks.
- The [ownership importer][session] uses a temporary table to track which
  filings it has seen. It drops the table when the import session ends.

[correctness]: design-goals.md#correctness-when-evidence-is-incomplete
[current]: architecture.md
[cli]: cli-rules.md#1-thin-cli-boundary-cmdname
[gateway]: ../docs/outbound-gateway.md#policy
[client]: ../internal/platform/outbound/client.go
[download]: ../internal/ingest/edgar/submission.go
[delay]: ../internal/edgar/sec/retry.go
[extraction]: ../internal/process/internal/edgar/extraction.go
[policy]: ../infra/outbound.rules
[sample]: ../golden/formtypes/sample_10-K.txt
[discoveries]: ../internal/ingest/edgar/polling/store/discoveries.go
[outbox]: ../internal/ingest/edgar/polling/outbox.go
[selection]: ../internal/ingest/edgar/selection.go
[raw]: ../internal/edgar/sec/filings.go
[workflow]: ../internal/edgar/filing/workflow/submission.go
[persistence]: ../internal/edgar/filing/workflow/persistence.go
[store]: ../internal/edgar/filing/store/store.go
[detail]: ../internal/web/handlers/filings/handlers.go
[detail-test]: ../internal/web/handlers/filings/handlers_test.go
[queue-tests]: ../internal/process/handoff_test.go
[workflow-tests]: ../internal/edgar/filing/workflow/submission_test.go
[review]: #filing-review
[requeue]: ../internal/ingest/edgar/polling/failures.go
[consumer]: ../internal/edgar/events/consumer.go
[report]: ../internal/register/ownership.go
[command]: ../cmd/chop/holders.go
[handler]: ../internal/web/handlers/ownership/handlers.go
[terminal]: ../internal/operator/holders.go
[web]: ../internal/web/templates/pages/ownership/holders.templ
[percent]: ../internal/edgar/ownership/store/shares.go
[session]: ../internal/edgar/ownership/store/session.go
[audit]: audits/handler-audit-results.md#follow-up-on-december-28
