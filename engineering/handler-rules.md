# HTTP handler responsibilities

**Draft for [A4][task].** Follow the [handler decision rule][rule] when
a change could affect another interface.

## Requests and responses

- Parse paths, queries and headers. Validate HTTP inputs and apply
  presentation defaults such as page size, sort order and selected tab.
- Pass the request context through lookups and report preparation.
  Delegate writes, transactions, eligibility, retries and authorization
  decisions to the package that owns the operation.
- Map results to status, headers and a page, fragment or redirect.
  Preserve warnings and distinguish absent data from a failed lookup.
  Check both the response and the effect of any requested action.

## Shared reports

A rule that changes an input, calculation or conflict outcome belongs
with the [report owner][report]. The [CLI][command] and [web][web] use
Register's [holder report][holders] for split checks and share counts.
Show the resulting warning beside the figure. Let Register determine
whether a split blocks comparison. The [parity test][parity] covers
missing, broken, active and cancelled calendar evidence (O4).
The [investor test][investor] checks that only verified splits adjust
positions (O5).

## HTTP outcomes

The [calendar handler][calendar] maps an unavailable store to 503 and
a missing event in an available store to 404. Invalid dates return 400
on a full page. For an HTMX filter request they return 200 with the
validation message so it can replace the results. The [route test][r1]
checks both response modes (handler R1).

For a [News download][news], a missing accession returns 404. A store
failure returns 500. Neither queues work. After a successful lookup,
the explicit request can outlive the page and the [viewer][viewer]
bounds submission to twelve seconds. An unavailable queue returns
503. The [lookup test][n2] checks that errors prevent submission (N2).

Use `httptest` with realistic target headers to check the rendered
response. Test the shared calculation at its owning boundary.

[task]: ../cleanup-plan.md#a4-extract-handler-guidance
[rule]: audits/handler-audit.md#decision-rule
[report]: architecture-rules.md#feature-ownership
[command]: ../cmd/chop/holders.go#L37
[web]: ../internal/web/handlers/ownership/handlers.go#L130
[holders]: ../internal/register/ownership.go#L238
[parity]: ../internal/web/site/ownership_integration_test.go#L317
[investor]: ../internal/web/site/ownership_integration_test.go#L387
[calendar]: ../internal/web/handlers/register/calendar.go#L70
[r1]: ../internal/web/handlers/register/calendar_test.go#L135
[news]: ../internal/web/handlers/news/handlers.go#L120
[viewer]: ../cmd/internal/viewer/viewer.go#L49
[n2]: ../internal/web/handlers/news/handlers_test.go#L232
