# Extract Graphviewer into a GitHub repository

**Roadmap draft.** Let another Go application render the same interactive
charts from in-memory data. Chopstick should keep its existing Charts page
and work offline after the application is built.

The candidate is [the chart component][chart]. It already uses only the Go
standard library and embeds its HTML, CSS and JavaScript. The filing
artifact viewer is a separate component and stays in Chopstick.

Quote summaries and financial statement tabs remain possible application
features outside the renderer. Use [Charts](../docs/index.md#charts)
for the current interface.

## Proposed boundary

| Move to Graphviewer | Keep in Chopstick |
| --- | --- |
| Go renderer, input types, embedded assets and asset registration | Page layout, route registration, HTMX swap targets and URLs |
| Price, candle, OHLCV, rate and comparison rendering | Market and forex queries, instrument selection and price basis |
| Moving averages, comparison alignment and event display | Earlier closes for lookback, event selection and warning decisions |
| Component tests and browser fixture | [Chart handler tests][handlers] and [site integration tests][site] |

Start with one Go module exposing the existing `chart` package at its root.
Keep the current API, `<price-chart>` element, CSS variables and
`/assets/chart/` URLs. The host supplies data and navigation links.
Fragment URLs remain optional so a plain Go HTTP server can use the chart.

## Delivery checklist

### GV1. Establish a baseline

- [ ] Record the Chopstick source revision. Run the component, chart
      handler and site tests plus the [browser test][browser].
- [ ] Capture the expected behavior for gaps in trading dates, incomplete
      candles, missing volume and averages that need earlier closes.
      Retain the regression for [shared dates and primary averages][c2].

### GV2. Prove the module works independently

- [ ] Copy just the component and its tests into an isolated local module.
      Keep the original package in Chopstick during the trial.
- [ ] Add a small example using fixed data, `http.ServeMux` and the embedded
      assets. Verify rendering and navigation without Chopstick, HTMX,
      SQLite, upstream requests or a JavaScript build step.
- [ ] Run `go test ./...` and the headless browser test in the new module.
      Verify zoom, pan, keyboard controls, resizing and element removal.
      Confirm that the module has no Chopstick imports or third-party
      dependencies.

### GV3. Review and release

- [ ] Confirm the GitHub owner, repository name, visibility and license
      before publishing. Suggested module path is
      `github.com/wingmans/graphviewer`. Confirm module access for builds.
- [ ] Record source attribution, supported Go version, host setup and
      browser test instructions. Review the export for unrelated files.
- [ ] Publish the reviewed module and tag the first tested release.
      Verify a clean example can consume that tag.

### GV4. Switch Chopstick to the release

- [ ] Pin the tagged module in Chopstick. Update Go and templ imports,
      regenerate templates and keep the host's existing asset routes.
      Remove any temporary local module replacement.
- [ ] Repeat GV1 against the release. Verify equity, forex and comparison
      views, including full-page loads and HTMX swaps. Check that assets
      load once and chart controls still work after repeated swaps.
- [ ] Remove the local component in the same integration change. Update
      the [operator guide][guide] and architecture references. Preserve
      historical audit links by pointing them at the original revision.
- [ ] From a clean checkout run `make test` and `make build`. Confirm the
      viewer needs no sibling checkout or external asset service.

Keep the integration change independently reversible. If the release
breaks a chart, revert that change to restore the local package, imports
and module files together. No database changes are involved.

[chart]: ../internal/web/components/chart/
[handlers]: ../internal/web/handlers/charts/handlers_test.go
[site]: ../internal/web/site/server_test.go
[browser]: ../internal/web/components/chart/chart_browser_test.go
[guide]: ../docs/index.md#charts
[c2]: ../engineering/audits/handler-audit-results.md#handler-fixes
