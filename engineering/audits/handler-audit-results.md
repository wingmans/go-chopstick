# HTTP handler audit results

## December 30 company history

**21 · I4 · 2026-12-30.** The [company page test][annual] first showed
both amounts without growth. The [history calculation][growth] and
[company page][growth-page] now show 25.00% for FY2024 revenue of 100
and FY2025 revenue of 125. Both link to the 2025 10-K while the 2024
original is missing. Disputing either input keeps the verified figures
and warning visible and withholds growth, as required by the
[comparative rule](../design-goals.md#comparative-figures-in-later-filings).

Temporary checks covered declining and zero revenue, a zero base, a
skipped year, different units and rounding. Filing, handler and site
tests and `wsl_v5` passed. Local HTTP recorders and temporary stores only.
The real NVIDIA smoke test was excluded.

[growth]: ../../internal/edgar/filing/history.go#L39
[growth-page]: ../../internal/web/templates/pages/filings/company.templ#L60

**22 · I4 · 2026-12-30.** The [HTTP case][annual] at `98510fe` listed
the missing 10-K without explaining the effect on risk comparisons.
The [notice][risk-page] now appears alongside verified growth and clears
after the original view is saved. Filing, handler and site tests and
`wsl_v5` passed. The real NVIDIA smoke test was excluded.

The [catalog lookup][originals] covers up to 100 local matches. A local
view alone cannot establish whether both disclosure texts are verified.
No text comparison or retrieval was performed.

[risk-page]: ../../internal/web/templates/pages/filings/company.templ#L28
[originals]: ../../internal/web/handlers/filings/dashboard.go#L198

## December 29 route review

Working tree on `7ac9ae6`, including pending decisions. See the
[run record](repository-audit-results.md#verification-on-december-29)
for scope, exclusions and test limits.

[Decision rule](handler-audit.md#decision-rule) ·
[Earlier fixes](#follow-up-on-december-28) ·
[Agent queue](repository-audit-results.md#agent-handoff)

Reviewed [site registration](../../internal/web/site/routes.go#L21),
[web startup](../../cmd/internal/viewer/viewer.go#L39), the
[standalone viewer](../../internal/operator/artifacts.go#L84) and
handwritten handlers and templates. All web packages with tests passed.
The [standalone listener test](../../internal/operator/artifacts_test.go#L12)
passed both drain and timeout cases in the December 29 rerun. No browser,
real downloads, generated internals or presentation redesign. This pass
changed no code.

### Guidance recheck · December 29

**A4 · chunk 15.** Rechecked [shared reports and response mapping][rules]
at 1924f2c. TestCompanyInstitutionalHolders, TestCompanyHolderCalendarParity,
TestCalendarActionReview and TestInvestorPageAdjustsOnlyVerifiedSplits
passed for O4 and O5. TestCalendarErrorResponses covered 400, HTMX 200,
404 and 503 for R1. TestDownloadAction and TestDownloadLookupFailuresNeverQueue
passed for N2. Local HTTP requests and temporary stores only.

[rules]: ../handler-rules.md

### Financial evidence

| ID | Priority | Status | Rule and source lines | Evidence and impact | Action | Safeguard, verification and follow-up |
| --- | --- | --- | --- | --- | --- | --- |
| I4 | High | Resolved | [Comparatives and conflicts](../design-goals.md#comparative-figures-in-later-filings) · GET `/companies/{cik}`, [company](../../internal/web/handlers/filings/handlers.go#L91) → [internal/edgar/filing/history.go:91](../../internal/edgar/filing/history.go#L91) → [internal/web/templates/pages/filings/company.templ:42](../../internal/web/templates/pages/filings/company.templ#L42) | The newest fact wins even if its view is partial. History retains the winning accession but renders only its value. The fixture below showed $110 and neither accession. | Filing history owns eligibility, conflict and source selection. Carry both sources on conflict. Web shows the source, missing original and warning. Keep the verified value and withhold disputed calculations. | Extend [internal/edgar/filing/history_test.go:8](../../internal/edgar/filing/history_test.go#L8) and [internal/web/handlers/filings/handlers_test.go:168](../../internal/web/handlers/filings/handlers_test.go#L168). Test a verified comparative without its original and a conflicting newer partial figure in both orders. Check both accession numbers and the rendered warning. |

**I4 · 2026-12-29 · chunk 13.** The [HTTP case][annual] showed the
verified comparative, warning, two source accessions and missing
original. The [history test][partial] retained the verified value in
both input orders. The resolved row covers that evidence. The
[backlog](../../TODO.md#ingestion-and-calendar) still calls for a
two-year growth scenario and pending risk comparison. Neither is
rendered by the company history template. No live filing acquisition.

[annual]: ../../internal/web/handlers/filings/handlers_test.go#L592
[partial]: ../../internal/edgar/filing/history_test.go#L46

**I4 · 2026-12-29.** TestHistoryChecksPartialFactsInEitherOrder and
TestCompanyHistoryShowsVerifiedComparativeAndConflictingSource reproduced the
missing evidence. Both now pass, including a supported partial fact and the two
accessions on conflict. HTTP recorders only. Catalog warnings use up to 100
matching 10-Ks and do not infer missing report periods.

**I4 reproduction.** Using the [10-K fixture][history-input], store
a complete filing dated January 31, 2025 reporting FY2024 revenue 100.
For a second accession dated February 1, report 110 for the same year
and unit. Include another revenue fact with a missing context. Processing
returned an extraction error but persisted the partial view. A request
to `/companies/123` through the registered routes and an in-memory
recorder returned HTTP 200 and displayed **$110** without either
accession. The missing context belonged to a separate fact. Partial
status alone does not invalidate 110. The demonstrated gap is the lack
of sources and a verification check on conflict. Keep 100 visible when
110 cannot be verified. Retain 110 when independently verified.

[history-input]: ../../internal/edgar/filing/workflow/test_helpers_test.go#L12

The [current test](../../internal/edgar/filing/history_test.go#L10) uses
complete views. Retain the valid newer-fact case. A missing original
requires independent catalog evidence. Absent local views alone cannot
establish that an issuer filed. The separate EDGAR-08 calculation issue
also reaches filing detail. Count it once in the repository report.

### Coverage

**I3 · 2026-12-29.** Added [POST on the filing detail page][dismiss].
The [route test][dismiss-test] verified a 303 redirect, durable dismissal,
a stale form returning 409 and cross-origin rejection with 403. Checks
used a temporary database and `httptest`. The [queue regression][queue]
covers recovery across processing runs.

[dismiss]: ../../internal/web/handlers/filings/handlers.go#L198
[dismiss-test]: ../../internal/web/handlers/filings/handlers_test.go#L451
[queue]: repository-audit-results.md#chunk-06-verification--2026-12-29

| Feature | Routes traced | Handler files and prior IDs | Open | Limits |
| --- | --- | --- | --- | --- |
| Filings | 9 GET, 1 POST | [Dashboard, company, detail, API](../../internal/web/handlers/filings/handlers.go#L32), [raw and viewer](../../internal/web/handlers/filings/raw_handlers.go#L38). F1–F4 retained. | 1 | I4. Browser and live filings excluded. |
| Charts | 2 GET | [Page and plot](../../internal/web/handlers/charts/handlers.go#L23). C1 and C2 retained. | 0 | D1 deferred. |
| News | 2 GET, 1 POST | [Feed and download](../../internal/web/handlers/news/handlers.go#L47). N1 and N2 retained. | 0 | Local request boundary only. |
| Ownership | 3 GET | [Directory, issuer, investor](../../internal/web/handlers/ownership/handlers.go#L39). O4 and O5 retained. | 0 | External coverage excluded. |
| Register | 7 GET | [Search, logos, SIC, calendar, indexes](../../internal/web/handlers/register/handlers.go#L34). R1 and R2 retained. | 0 | D2 deferred. |
| Status | 1 GET | [Status](../../internal/web/handlers/status/handlers.go#L15) | 0 | No running service probe. |
| Assets | 3 GET | [Site](../../internal/web/site/routes.go#L42), [chart](../../internal/web/components/chart/chart.go#L27) | 0 | Static registration only. |
| Shared viewer | 3 nested | [Files, assets, root](../../internal/web/components/artifactviewer/viewer.go#L143) | 0 | Same mux in both entrypoints, counted once outside the 28 site patterns. |

No reopened handler findings. The original eleven resolutions stand,
plus [N2](repository-audit-results.md#sprint-2--2026-12-28).
[News](../../internal/web/handlers/news/handlers.go#L120) separates a
missing filing, unavailable requester and store failure before enqueue.
[Both response modes](../../internal/web/handlers/news/handlers_test.go#L236)
cover 404, 503 and 500. After validation the request detaches cancellation
for dispatch. The [viewer adapter](../../cmd/internal/viewer/viewer.go#L46)
bounds that call to 12 seconds. The
[calendar case](../../internal/web/handlers/register/calendar_test.go#L135)
keeps unavailable and missing distinct.
[Holder parity](../../internal/web/site/ownership_integration_test.go#L317)
protects the shared calculation.

## Original December 28 review

| Review | Scope |
| --- | --- |
| Date | 2026-12-28 |
| Base commit | `7331f7e42ba8d5179c8a5562f27d4160b52d5a60` |
| Snapshot | Local working tree including the pending ownership item 3 changes. Links refer to this snapshot. |
| Entrypoints | [chop-web](../../cmd/chop-web/main.go#L72) through [viewer.Serve](../../cmd/internal/viewer/viewer.go#L16) and [site.routes](../../internal/web/site/routes.go#L21). Also [chop artifacts serve](../../internal/operator/artifacts.go#L100). |
| Exclusions | Generated files, template rendering, browser code and unrelated presentation. Read route constants from handwritten Go. |
| Changes | No source files modified. Tests used temporary directories and Go overlays. No live database, feed or worker changes. |

**All 11 findings are resolved.** The original audit is preserved below.
The [first three fixes](#follow-up-on-december-28) and the remaining
[handler fixes](#handler-fixes) link to regression tests.

The audit found **nine new actions** and confirmed **two known actions**.
Seven new findings were reproduced in fixtures. The other two identify
risks from code review. None requires a new dependency or database table.

## Follow-up on December 28

The findings below describe the original snapshot. Track fixes here.

| Item | Change | Regression checks |
| --- | --- | --- |
| F2 | [Select an exact ticker](../../internal/constituents/set.go#L47) or omit a multi-class issuer’s ticker. | [Both orders](../../internal/constituents/set_test.go) and [HTML and JSON](../../internal/web/handlers/filings/handlers_test.go#L435) |
| O4 | [Prepare both holder reports together](../../internal/register/ownership.go#L238) and [render terminal output separately](../../internal/operator/holders.go). | [Calendar failures, stale holdings and cancellation](../../internal/web/site/ownership_integration_test.go#L317) |
| O5 | [Reconcile corporate actions in Register](../../internal/register/investor_actions.go). | [Event rules](../../internal/register/investor_actions_test.go) and [investor comparisons](../../internal/web/site/ownership_integration_test.go#L387) |

The [replay comparison](ownership/ownership-plan.md#post-replay-validation)
covers the company and investor pages.

## Handler fixes

| Item | Change | Regression checks |
| --- | --- | --- |
| F1 | Reparse changed sources in memory and replace stale generated bundles by source digest. Keep metadata available without a source. | [TestRawSourceReplacement](../../internal/web/handlers/filings/raw_handlers_test.go) |
| F4 | Log the cause and accession when serving plain text at the viewer root. Skip fallback on cancellation. | [TestViewerFallbackDiagnostic](../../internal/web/handlers/filings/raw_handlers_test.go) |
| F3 | Resolve exact tickers and numeric queries alongside the explicit CIK on S-1 and S-1/A searches. Keep free-text filters. | [TestCatalogIssuerFilters](../../internal/web/handlers/filings/handlers_test.go) |
| R1 | Return 503 for unavailable calendars and 404 only for missing events. Keep HTMX validation messages swappable. | [TestCalendarErrorResponses](../../internal/web/handlers/register/calendar_test.go) |
| N1 | Share the regular-file size check across News, downloads and coverage. Offer retries for empty files and flag inspection failures. | [TestNewsCacheState](../../internal/web/handlers/news/handlers_test.go) and [TestDownloadRecoversEmptyFiling](../../internal/edgar/sec/filings_test.go) |
| R2 | Keep successful index tickers visible and warn when fallback lookups fail. Confirmed listings still take precedence. | [TestRegisterTickerSearch](../../internal/web/handlers/register/handlers_test.go) |
| C1 | Warn when currency inventory reads fail. Keep equity charts usable and tolerate an absent optional database. | [TestCurrencyInventoryNotice](../../internal/web/handlers/charts/handlers_test.go) |
| C2 | Align comparison prices and moving averages in the chart component. Use all primary sessions before selecting shared dates. | [TestAlignComparisonKeepsPrimarySessions](../../internal/web/components/chart/averages_test.go) and [chart HTTP tests](../../internal/web/handlers/charts/handlers_test.go) |

## Findings

The route map below expands the shorthand in this table. Each row has
one owner and a proposed regression test. Priority reflects impact
when the condition occurs. The fixtures do not measure production frequency.

| Priority | Type | Route and function | Blast radius / parity | Decision and impact | Target owner & seam | Verification |
| --- | --- | --- | --- | --- | --- | --- |
| **High F1** | Observed defect | Raw documents and viewer · [loadOrParseFiling](../../internal/web/handlers/filings/raw_handlers.go#L149), [rawDocument](../../internal/web/handlers/filings/raw_handlers.go#L137) | Source evidence · `divergent` from [CLI extraction](../../internal/operator/artifacts.go#L61) and [processing](../../internal/edgar/filing/workflow/reuse.go#L85) | Stored offsets survived a source change. Reading four bytes returned `MORE` instead of `GOOD`. [Viewer extraction](../../internal/web/handlers/filings/artifact_viewer.go#L70) consumes the same metadata. | In the raw filing loader, use the existing [fingerprint check](../../internal/edgar/parser/fingerprint.go#L65) before using stored offsets. Reparse the current source in memory on a miss, or report unavailable. | `httptest` with a shifted source. Assert current bytes or explicit failure for document and viewer. Preserve metadata-only inspection without the source. |
| **High F2** | Observed defect | Filings, API and ownership company · [Register](../../internal/web/handlers/filings/handlers.go#L32), [dashboardData](../../internal/web/handlers/filings/dashboard.go#L90), [company](../../internal/web/handlers/ownership/handlers.go#L116) | Multi-class issuers · `divergent` from [set membership](../../internal/constituents/set.go#L81) | The last ticker for a CIK wins. A search for `MSFT` returned `ZZZ` in a synthetic two-ticker set. Ownership uses the same last-match rule. | Add a small pure selection helper on the existing constituent set. Preserve an exact ticker match. For CIK-only queries avoid implying a unique ticker when several exist. | Test both member orders, both tickers, a CIK alone and a single listing. Check HTML, JSON and ownership links without changing the JSON shape. |
| **High F3** | Observed defect | Filings and API · [catalogDashboardData](../../internal/web/handlers/filings/dashboard.go#L108) | S-1 and S-1/A searches · `divergent` from [ordinary filings](../../internal/web/handlers/filings/dashboard.go#L63) | Adding a matching CIK to a ticker query removed the filing. The explicit CIK skips ticker resolution. The [catalog](../../internal/ingest/edgar/polling/store/sql/queries/catalog.sql#L49) then treats the ticker as free text. | Resolve exact ticker and CIK together in a pure filings filter helper. Reject conflicts, clear resolved text, preserve genuine text filters. | `httptest` both forms with ticker alone, matching and conflicting CIKs, and company text. Compare HTML and JSON counts. |
| **High R1** | Observed defect | Calendar list and evidence · [calendarError](../../internal/web/handlers/register/calendar.go#L67), [calendarReport](../../internal/web/handlers/register/calendar.go#L49) | All event searches · `divergent` from [Register setup error](../../internal/register/register.go#L34) | A missing database looks like a missing event. The full page returned 404 and the fragment 200. Both lost the setup hint. | In the HTTP adapter reserve missing-event handling for a genuine evidence miss. Recognize wrapped setup errors first and preserve the unavailable status for operational faults. | `httptest` a missing database, empty initialized calendar, absent event ID and invalid filter. Check both status and notice for page and HTMX. |
| **High N1** | Observed defect | News · [index](../../internal/web/handlers/news/handlers.go#L96) | View/download choice · `divergent` from [coverage](../../internal/edgar/ownership/importer/coverage.go#L55) | An empty submission gets a viewer link. Coverage counts zero bytes as missing. Stat errors also collapse into a cache miss. | Centralize the nonempty regular-file rule in [sec](../../internal/edgar/sec/filings.go#L357). Preserve the News symlink policy. Check the [downloader cache hit](../../internal/edgar/sec/filings.go#L137) too, so retry can recover. | Test missing, zero-byte, regular, symlink and unreadable entries. Use a fake downloader upstream to check recovery and repeat requests. |
| **Medium R2** | Observed defect | Register profile · [load](../../internal/web/handlers/register/handlers.go#L183) | Issuers without confirmed tickers · `divergent` from [IndexTickers](../../internal/register/indexes.go#L197) | The store can return tickers and joined lookup failures. The profile logged the failure and returned success without disclosing incomplete evidence. | Keep confirmed listings first. Propagate a partial-result warning from the fallback, preserve successful tickers and distinguish cancellation. | `httptest` one unavailable index alongside a successful one. Also cover total failure, no matches and confirmed listings. |
| **Medium C1** | Observed defect | Charts page · [currencyPairs](../../internal/web/handlers/charts/series.go#L39) | Currency selector · `divergent` from [forex status](../../internal/ingest/forex/workflow.go#L40) | Invalid SQLite data yielded the same empty selector input as a healthy empty inventory. Only debug logging can expose the error. | Have the chart loader return an inventory warning for read failures. Keep a usable equity chart and retain the optional missing-file case. | `httptest` missing, empty, corrupt and populated forex stores with a valid stock selected. Only the failed read needs an error notice. |
| **Medium F4** | Inferred risk | Viewer root · [artifactViewer](../../internal/web/handlers/filings/artifact_viewer.go#L43) and [second fallback](../../internal/web/handlers/filings/artifact_viewer.go#L74) | Viewer diagnostics · `divergent` from [serveArtifacts](../../internal/operator/artifacts.go#L103) | A successful plain-text fallback bypasses the normal error logger, even for a bundle failure. Users can read the source but operators lose the cause. | Keep the fallback in the HTTP adapter. Log the original error and accession when switching to raw text. Propagate cancellation. | `httptest` a bad manifest with a readable source. Assert one diagnostic, plain text at the root and no fallback for an asset request. |
| **Medium C2** | Inferred risk | Charts and plot · [configureAverages](../../internal/web/handlers/charts/averages.go#L51), [comparePrices](../../internal/web/handlers/charts/compare.go#L31) | Comparison inputs · `http-only` | The handler package selects warm-up closes and aligns averages to shared dates. The order affects values when one market skips a session. Existing tests support the current order. | Keep SQL reads in the loader. Put the pure alignment of points and averages beside [SimpleMovingAverages](../../internal/web/components/chart/averages.go#L71) using existing chart types. | Pure function test with a missing middle session, earlier closes, adjusted prices and sparse volume. Average on the primary series before intersecting dates. |
| **Medium O4** | Inferred risk · Known item 4 | Company holders · [holders](https://github.com/wingmans/go-chopstick/blob/7331f7e42ba8d5179c8a5562f27d4160b52d5a60/internal/web/handlers/ownership/handlers.go#L168) | CLI and web · `divergent` | A Register read error aborts the [CLI](../../cmd/chop/holders.go#L36). Web retains shares and warns. A missing file already has [separate handling](../../internal/register/ownership.go#L234). | Share preparation beside Register's holder helpers. Preserve shares, suppress unverifiable changes and estimates, and propagate cancellation. Leave formatting at the edges. | Compare both callers with absent, empty, broken and populated calendars. Include a split, stale position and exact denominator. |
| **Medium O5** | Inferred risk · Known item 5 | Investor · [investorActions](https://github.com/wingmans/go-chopstick/blob/7331f7e42ba8d5179c8a5562f27d4160b52d5a60/internal/web/handlers/ownership/actions.go#L15), [addEvent](https://github.com/wingmans/go-chopstick/blob/7331f7e42ba8d5179c8a5562f27d4160b52d5a60/internal/web/handlers/ownership/actions.go#L72) | Investor comparisons · `missing-in-other-interface` | Only web interprets market symbol counts, milestones, ratios and participants before [ApplyActions](../../internal/edgar/ownership/store/actions.go#L95). Direct store loads lack that step. | Move conversion to a pure Register function returning existing `InvestorAction` values. Keep source reads in the handler and arithmetic in the store. | Extend [action cases](../../internal/register/investor_actions_test.go#L9) through application. Match once, withhold on conflicts, ignore cancelled events and check both merger participants. |

## Coverage

The [router](../../internal/web/site/routes.go#L21) registers 28 patterns in
normal startup, 27 GET and one POST. GET also matches HEAD. There are
three additional method-independent patterns in the viewer's own mux.
They are listed separately because two servers use that mux.

| Feature | Routes traced | Handler files | Findings count | Unreviewed / deferred paths |
| --- | --- | --- | --- | --- |
| Charts | 2/2 | [handlers](../../internal/web/handlers/charts/handlers.go#L20), [series](../../internal/web/handlers/charts/series.go#L90), [averages](../../internal/web/handlers/charts/averages.go#L14), [compare](../../internal/web/handlers/charts/compare.go#L13) | 2 · C1, C2 | None |
| Filings | 9/9 | [handlers](../../internal/web/handlers/filings/handlers.go#L30), [CIK](../../internal/web/handlers/filings/cik.go#L6), [dashboard](../../internal/web/handlers/filings/dashboard.go#L19), [raw](../../internal/web/handlers/filings/raw_handlers.go#L32), [raw files](../../internal/web/handlers/filings/raw_files.go#L24), [viewer](../../internal/web/handlers/filings/artifact_viewer.go#L14) | 4 · F1–F4 | None |
| News | 3/3 | [handlers](../../internal/web/handlers/news/handlers.go#L47) | 1 · N1 | None |
| Ownership | 3/3 | [handlers](../../internal/web/handlers/ownership/handlers.go#L33), [actions](../../internal/web/handlers/ownership/actions.go#L15) | 2 · O4, O5. F2 counted under filings | None |
| Register | 7/7 | [handlers](../../internal/web/handlers/register/handlers.go#L32), [calendar](../../internal/web/handlers/register/calendar.go#L16), [indexes](../../internal/web/handlers/register/indexes.go#L18) | 2 · R1, R2 | None |
| Status | 1/1 | [handlers](../../internal/web/handlers/status/handlers.go#L14) | 0 | None |
| Static assets | 3/3 | [site](../../internal/web/site/routes.go#L39), [chart](../../internal/web/components/chart/chart.go#L25) | 0 | None |
| Shared viewer | 3/3 nested | [openBundle](../../internal/web/components/artifactviewer/viewer.go#L127) | 0 additional | None |

### Entrypoints and middleware

- [viewer.Serve](../../cmd/internal/viewer/viewer.go#L16) requires polling and
  ownership paths. [site.Open](../../internal/web/site/server.go#L41) opens the
  read-only stores and optionally loads the selected company set. In
  embedded configurations without polling the three News routes are
  absent, leaving 25 site patterns. Ownership routes stay registered.
- [web.Run](../../internal/web/webserver.go#L40) serves the application.
  [Server.ServeHTTP](../../internal/web/site/routes.go#L50) logs the request
  when configured, then calls the Go mux. There is no other application
  middleware in this chain.
  [Response helpers](../../internal/web/response/response.go#L14)
  handle output. HTMX selection is local to handlers.
- [Standalone serving](../../internal/operator/artifacts.go#L100) mounts the
  viewer mux directly. The site enters it after [checking the target
  and rewriting the path][viewer-route].
  The site adds the outer GET constraint. The inner registrations do
  not specify methods.

### Route map

The table uses literal mux patterns, including the exact trailing slash
matches. Path constants come from
[navigation](../../internal/web/templates/base/navigation.go#L5),
[plot](../../internal/web/templates/pages/charts/view.go#L13),
[download](../../internal/web/templates/pages/news/view.go#L9) and
[viewer](../../internal/web/components/artifactviewer/links.go#L6).
Standard mux redirects and method responses are implicit.

| Method | Pattern | Handler and decision path | Other entrypoint or equivalent |
| --- | --- | --- | --- |
| GET | `/{$}` | [Redirect](../../internal/web/handlers/filings/handlers.go#L36) preserving query | HTTP only |
| GET | `/filings` | [index](../../internal/web/handlers/filings/handlers.go#L46) → dashboardData → full page or HTMX | Same selection as API |
| GET | `/api/filings` | [apiFilings](../../internal/web/handlers/filings/handlers.go#L122) → dashboardData → JSON | [Analysis summaries](../../internal/edgar/filing/store/filings.go#L27) or [polling catalog](../../internal/ingest/edgar/polling/store/store.go#L102) |
| GET | `/companies/{cik}` | [company](../../internal/web/handlers/filings/handlers.go#L68) → [annual views](../../internal/web/handlers/filings/dashboard.go#L172) and dividends | [BuildCompanyHistory](../../internal/edgar/filing/history.go#L43) owns year selection |
| GET | `/filings/{cik}/{accession}` | [detail](../../internal/web/handlers/filings/handlers.go#L133) → stored filing and dividends | [Filing report](../../internal/edgar/filing/report/inventory.go#L70) reads the same stored view |
| GET | `/debug/raw/api/filings/{cik}/{accession}` | [rawAPIFiling](../../internal/web/handlers/filings/raw_handlers.go#L43) → loadOrParseFiling → JSON | [Parser](../../internal/edgar/parser/submission_reader.go#L31) on cache miss |
| GET | `/debug/raw/filings/{cik}/{accession}` | [rawInspector](../../internal/web/handlers/filings/raw_handlers.go#L60) → same loader | [Artifact list](../../internal/operator/artifacts.go#L43) uses parsed data |
| GET | `/debug/raw/filings/{cik}/{accession}/documents/{document}` | [rawDocument](../../internal/web/handlers/filings/raw_handlers.go#L82) → resolved source and byte range, sandbox and nosniff | CLI extraction checks the source first |
| GET | `/viewer/` | [artifactViewer](../../internal/web/handlers/filings/artifact_viewer.go#L14) parses CIK and accession, redirects to trailing slash, opens or builds bundle | [Standalone viewer](../../internal/operator/artifacts.go#L103) opens existing bundle |
| GET | `/charts` | [page](../../internal/web/handlers/charts/handlers.go#L27) → series, search and currency pairs. Failed comparison keeps primary chart | [Price history](../../internal/ingest/prices/history.go#L80) and [FX observations](../../internal/ingest/forex/forex.go#L86) |
| GET | `/charts/plot` | [fragment](../../internal/web/handlers/charts/handlers.go#L51) → same loader, HTMX retarget or URL replacement | Same calculation as page |
| GET | `/news` | [index](../../internal/web/handlers/news/handlers.go#L53) → catalog and cache probe → full page or HTMX | [ListFilings](../../internal/ingest/edgar/polling/store/store.go#L102) |
| GET | `/news/{$}` | [index alias](../../internal/web/handlers/news/handlers.go#L49) | Identical to `/news` |
| POST | `/news/actions/download/{accession}` | [requestDownload](../../internal/web/handlers/news/handlers.go#L124) → catalog check → requester → redirect or HTMX | [Local command](../../cmd/internal/viewer/viewer.go#L46) → [ingest](../../internal/ingest/on_demand.go#L14) → [submission worker](../../internal/ingest/edgar/submission.go#L68) |
| GET | `/ownership` | [directory](../../internal/web/handlers/ownership/handlers.go#L43) → selected companies and local managers | [ListInvestors](../../internal/edgar/ownership/store/investor.go#L71) |
| GET | `/ownership/companies/{cik}` | [company](../../internal/web/handlers/ownership/handlers.go#L106) → selected set, holders, disclosures and coverage | [CLI holders](../../cmd/chop/holders.go#L24) accepts a CIK independently of the set |
| GET | `/ownership/investors/{cik}` | [investor](../../internal/web/handlers/ownership/handlers.go#L78) → completed quarter pair check → investorActions | [LoadInvestorReport](../../internal/edgar/ownership/store/investor.go#L87) returns the base comparison |
| GET | `/register` | [serve](../../internal/web/handlers/register/handlers.go#L98) → [load](../../internal/web/handlers/register/handlers.go#L137) → dated lookup, profile or search page | [Register report](../../internal/operator/register.go#L11) shares the securities load, then computes coverage |
| GET | `/register/logos/{file}` | [serveLogo](../../internal/web/handlers/register/handlers.go#L43) → canonical CIK, SVG, sandbox and nosniff | HTTP only |
| GET | `/register/sic-options` | [sicOptions](../../internal/web/handlers/register/handlers.go#L81) | [SICOptions](../../internal/register/sic.go#L442) |
| GET | `/register/calendar` | [calendarReport](../../internal/web/handlers/register/calendar.go#L34) → filter, page or HTMX fragment | [CalendarReport](../../internal/register/calendar_report.go#L36) also supplies ownership |
| GET | `/register/calendar/{event_id}` | [calendarEvidence](../../internal/web/handlers/register/calendar.go#L60) | [CalendarEvidence](../../internal/register/calendar_report.go#L74) |
| GET | `/register/indexes` | [indexes](../../internal/web/handlers/register/indexes.go#L18) → definitions | [Indexes](../../internal/register/indexes.go#L26) |
| GET | `/register/indexes/{index}` | [indexes](../../internal/web/handlers/register/indexes.go#L25) → history, CIK grouping, prefix search and pagination | [IndexHistory](../../internal/register/indexes.go#L98) also used by [constituents sync](../../internal/operator/constituents.go#L28) |
| GET | `/status` | [Inline handler](../../internal/web/handlers/status/handlers.go#L15) passes News availability | [CLI status](../../internal/operator/status.go#L15) queries live ingest. Different purpose |
| GET | `/assets/chart/chart.js` | [RegisterAssets](../../internal/web/components/chart/chart.go#L27) strips chart prefix, serves embedded file | HTTP only |
| GET | `/assets/chart/chart.css` | [RegisterAssets](../../internal/web/components/chart/chart.go#L28) uses same file server | HTTP only |
| GET | `/assets/{category}/{file}` | [Inline handler](../../internal/web/site/routes.go#L42) sets nosniff and strips assets prefix | HTTP only |
| Any, inner | `/files/` | [Bundle files](../../internal/web/components/artifactviewer/viewer.go#L130) → sandbox, nosniff and prefix stripping | Same standalone mux |
| Any, inner | `/viewer-assets/` | [Embedded assets](../../internal/web/components/artifactviewer/viewer.go#L137) → prefix stripping | Same standalone mux |
| Any, inner | `/` | [Viewer HTML](../../internal/web/components/artifactviewer/viewer.go#L139) rejects unknown paths | Same standalone mux |

## Verification and boundaries

- **42 existing top-level tests passed** across ten packages with
  `go test -mod=readonly -count=1` and a focused name filter. These
  included [route wiring](../../internal/web/site/server_test.go#L181),
  [comparison alignment][alignment],
  [downloads](../../internal/web/handlers/news/handlers_test.go#L159),
  [Register tickers][tickers],
  [holder reports](../../internal/web/site/ownership_integration_test.go#L249),
  [investor splits](../../internal/web/site/ownership_integration_test.go#L281)
  and [assets](../../internal/web/components/artifactviewer/viewer_test.go#L14).
  The site tests cover Status. Its package has no standalone tests.
- **Seven observations** came from separate temporary `httptest` fixtures.
  F1 changed `prefixGOOD` to `prefixMOREGOOD` after saving the offset.
  F2 gave one issuer two synthetic symbols. F3 added `cik=123` to
  `form_type=S-1&q=ABC` for the matching issuer. Counts fell from one
  to zero. N1 used an empty file. R1 omitted Register. R2 made the
  snapshot table unavailable in a test database. C1 used invalid SQLite
  bytes. The follow-up tables link to the permanent regression tests.
- **Writes and retries.** Site databases are opened read-only. The
  viewer can create a disposable bundle.
  [Extraction](../../internal/edgar/artifacts/artifacts.go#L98)
  stages files and
  [publishes by rename](../../internal/edgar/artifacts/artifacts.go#L151).
  News uses a [12-second timeout](../../cmd/internal/viewer/viewer.go#L46)
  independent of browser cancellation. Ingest rechecks the catalog.
  [Each request gets a distinct event ID][event-id].
  The [existing test](../../internal/web/handlers/news/handlers_test.go#L193)
  expects two explicit requests to reach the requester. Repeated requests
  alone cannot establish duplicate persisted holdings.
  [Processing](../../internal/process/internal/edgar/ownership.go#L53)
  delegates to the retained filing workflow.
- **Keep intentional differences.** The
  [selected-set test][selection]
  expects an outside issuer to return 404. This is a browsing rule.
  Index grouping preserves unresolved rows. The
  [quote](../../internal/web/handlers/charts/series.go#L259)
  uses the ordinary close even for adjusted plots, as the
  [chart test](../../internal/web/handlers/charts/handlers_test.go#L84) expects.
  [Range selection](../../internal/web/handlers/charts/series.go#L337),
  pagination and fragment targeting are view concerns.

## Open questions and assumptions

- F2 now leaves the ticker blank on a multi-class issuer search unless
  the query matches a listing exactly. The API shape is unchanged.
- Site viewer bundles are disposable. The
  [viewer](../../internal/web/components/artifactviewer/viewer.go) checks
  the parsed source digest before reuse. The parser fingerprint
  compares size and modification time, so a replacement preserving both
  can still go undetected.
- The [default listener](../../internal/web/webserver.go#L30) is local.
  The review assumes a single-operator app. No tenant or permission
  model was evident in the inspected chain. Deployment exposure, live
  data quality, concurrent requests and crash recovery were outside
  the fixture checks. No confirmed **Stop / Escalate** case emerged.

[viewer-route]: ../../internal/web/handlers/filings/artifact_viewer.go#L84
[alignment]: ../../internal/web/handlers/charts/handlers_test.go#L147
[tickers]: ../../internal/web/handlers/register/handlers_test.go#L226
[event-id]: ../../internal/ingest/on_demand.go#L45
[selection]: ../../internal/web/site/ownership_integration_test.go#L142
