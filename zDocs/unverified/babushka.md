# Calendar HTMX page nesting

The calendar filter uses `outerHTML` to replace `#calendar-results`.
Chopstick’s vendored HTMX client identifies the target by tag and ID.

```text
HX-Target: section#calendar-results
```

The original check compared that header against the bare ID.
[Calendar handler][calendar-handler]

```go
if response.HTMXTarget(r) == "calendar-results" {
```

The request fell through to `CalendarPage`, which renders the entire app
shell. HTMX inserted that response into the old results slot, including
another header, sidebar, filter form, and results section. Each subsequent
filter could insert another copy. The original test sent the bare ID, so it
passed without exercising the header sent by the browser.

The handler now accepts `section#calendar-results` and `calendar-results`,
following the News and Filings handlers. The calendar form also selects
`#calendar-results` from the response before swapping, so a full response
still contributes only the results section.

```diff
- if response.HTMXTarget(r) == "calendar-results" {
+ switch response.HTMXTarget(r) {
+ case "section#calendar-results", "calendar-results":
```

```diff
- hx-target="#calendar-results" hx-swap="outerHTML" hx-push-url="true"
+ hx-target="#calendar-results" hx-select="#calendar-results"
+ hx-swap="outerHTML" hx-push-url="true"
```

The regression test sends both header values and checks that each response
contains exactly one results section. A plain GET still renders the full
calendar page for reloads and shared URLs.

A headless Chrome check submitted two successive filters, then repeated the
swap with the target header omitted to exercise the full-page fallback.
Each swap kept one app shell, one filter form, and one results section.

## Linter follow-up

Warn when an HTMX request swaps into a page region, its endpoint can return
a full page for that request, and the interaction has no `hx-select` that
extracts the intended fragment. `hx-target` picks the swap destination.
`hx-select` picks the response content. A fragment-only endpoint also
satisfies the rule. If the linter can only read templates, a form whose
`action` and `hx-get` point to the same URL is a clue worth checking.

The sidebar is a useful signal because it belongs to the persistent app
shell. Let projects configure selectors for shell elements such as
`.module-sidebar` and `.app-header`. For a results-only swap, flag those
elements in the fragment HTMX would insert after applying `hx-select`.
Match project-specific selectors so a legitimate `<aside>` inside a results
panel can pass.

In a browser check, save the sidebar DOM node before the first filter
submission. Submit two filters and assert after each swap that exactly one
sidebar exists and it is still the original node. Apply that assertion to
results swaps. Full-page navigation can replace the sidebar.

A server-aware linter can also check that the fragment handler and its
tests accept the `HX-Target` format emitted by the bundled HTMX client.

[calendar-handler]: ../../internal/web/handlers/register/calendar.go
