# Architecture rules

**Draft for [A2][task].** The [architecture guide][current] describes
the running system. This page will explain where new responsibilities
belong and how to decide when a rule needs to be shared.

## Feature ownership

Follow a feature from its entry point to the result the user sees.
Keep related decisions together in the package that owns the behavior.
For example, the CLI and web can both use the same holder report while
each controls how it presents warnings.

Use the parts of vertical slice architecture and Clean Architecture that
help here. Organize by feature and keep shared calculations independent
of HTTP, CLI and transport details. A feature can use the existing Go
packages directly. Avoid creating a layer, interface or duplicate model
just to match an architectural diagram.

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

## Current examples

- The [EDGAR handoff][handoff] separates downloading a filing, committing
  processing results and acknowledging the event. The [consumer][consumer]
  handles retry and acknowledgement after work returns.
- The [holder report][report] prepares data used by the CLI and web.
  [Finding O4][audit] records the change and its regression checks.

## Decision for review

When a calculation needs data from several stores, which existing package
should coordinate it? Use the holder report to test the proposed answer
against the [application design goals](design-goals.md).

[task]: ../cleanup-plan.md#a2-agree-on-design-goals-and-architecture
[current]: ../docs/architecture.md
[handoff]: ../docs/architecture.md#edgar-handoff
[consumer]: ../internal/edgar/events/consumer.go
[report]: ../internal/register/ownership.go
[audit]: audits/handler-audit-results.md#follow-up-on-december-28
