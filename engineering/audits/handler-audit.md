# HTTP handler audit

The December 2026 audit and follow-up fixes are complete. See the
[findings and regression tests](handler-audit-results.md).

Review decisions in HTTP handlers that change calculation inputs, mutate
persisted state, gate workflows or permissions, or hide failures. Compare
behavior across HTTP, CLI, batch jobs and stores.

## Review steps

Use the [review strategy](README.md#review-strategy). For a diff, select
the affected method and route, middleware, handler, shared operation and
response template. For a full audit, enumerate all registrations from the
[router](../../internal/web/site/routes.go) and standalone entrypoints.
Derive coverage and exclusions from that inventory.

1. **Boundaries.** Trace one decision through the handler and its CLI,
   worker or report equivalent. Cite both implementations when duplicated.
   Record parity as `identical`, `divergent`, `missing-in-other-interface`
   or `http-only`. Identify the package that owns the rule.
2. **Lifetimes.** Follow request cancellation to the store or client.
   Check response body cleanup and error propagation on a separate pass.
   Verify that fallbacks preserve diagnostics and distinguish a missing
   record from an unavailable store.
3. **Regressions.** Recheck applicable findings, including O4 and O5 for
   ownership. Test shared decisions directly. For templ and HTMX output,
   use `httptest` with a realistic target header and inspect the rendered
   fragment, status and headers. For structural assertions, a `goquery`
   selector can check that a swap returns exactly one target and no page
   shell. See [calendar response tests][calendar] for a starting point.

[calendar]: ../../internal/web/handlers/register/calendar_test.go

## Decision rule

**Keep in handlers:**
* Request parsing and HTTP-layer input validation
* Read-only lookups and delegation to domain/store/report packages
* Response formatting, HTTP status mapping, and warning display
* Benign HTTP convenience work (pagination caps, default sort/view parameters)

**Flag for review:**
* Rules that alter calculation inputs or conflict resolution
* Direct or partial mutations to persisted state
* Workflow, action-gating, or authorization decisions
* Error suppression or rewriting that hides failures compared to CLI, batch, or
  store paths

*Example:* Displaying a split warning belongs in the web layer. Deciding whether
a split blocks a comparison belongs with the report rules.

**Scope boundaries:**
* Follow the existing architecture. Prefer an existing function or package;
  propose a new abstraction only if the evidence warrants it.
* Do not propose opportunistic refactors (e.g., rewriting SQL queries, changing
  wire schemas, or creating a shared `domain` package just to host one rule).
* Review handwritten templ sources and rendered output. Exclude generated
  code and unrelated presentation changes.

## Report

Follow the [audit reporting guide](README.md). Add a dated review to
[handler results](handler-audit-results.md). Record the router and
entrypoints, excluded files and any source changes made during the audit.

Group the common findings table by feature. Include the route and method,
handler function, parity assessment, responsible package and regression
test for each finding. Distinguish observed defects from inferred risks.
Flag authorization gaps, missing scope checks, idempotency failures or
silent partial writes for immediate review.

### Coverage table
Include all in-scope features, even those with no findings. Adapt this
inventory to the routes registered at the reviewed revision.

| Feature | Routes traced | Handler files | Findings count | Unreviewed / deferred paths |
| :--- | :--- | :--- | :--- | :--- |
| `charts` | | | | |
| `filings` | | | | |
| `news` | | | | |
| `ownership` | | | | |
| `register` | | | | |
| `status` | | | | |

### Open questions & assumptions
Document anything that could not be proven statically (e.g., middleware
ordering, runtime config flags, external feed quirks).
