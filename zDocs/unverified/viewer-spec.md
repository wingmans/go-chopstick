# Spec: Yahoo Finance-Style Ticker Viewer (Go + HTMX 4 + Vanilla Canvas)

## 1. Stack & Simplicity Constraints
- **Language & Runtime:** Go standard library (`net/http`, `html/template`,
  `encoding/json`, `sync`). Avoid heavy frameworks or unnecessary third-party
  libraries.
- **Hypermedia:** HTMX 4 (`fetch()`-based) returning HTML fragments; use
  `<hx-partial>` when a single action updates multiple independent regions
  (e.g., chart + active timeframe button state).
- **Client Scripting:** Vanilla JS only. A small, self-contained `<canvas>`
  chart controller (~60–100 lines) reads OHLCV series data from a JSON script
  block (`<script type="application/json" id="ohlcv-data">`) inside the swapped
  chart fragment and handles resize, crosshair hover, and OHLCV readout updates.
  No Alpine.js or chart libraries unless a specific need arises later.
- **CSS:** Single vanilla stylesheet using `font-variant-numeric: tabular-nums`
  for prices, deltas, volumes, and tables.

## 2. Core Layout & Endpoints
- `GET /` — Renders page shell with symbol search input, default ticker view,
  and panel containers.
- `GET /tickers/search?q={query}` — Returns HTMX fragment list of matching
  tickers/names.
- `GET /tickers/{symbol}/quote` — Quote header + key statistics grid (Price,
  Delta, % Change, Market State, Prev Close, Open, Day Range, 52W Range, Volume,
  Avg Volume, Market Cap, P/E).
- `GET /tickers/{symbol}/chart?range={1D|5D|1M|6M|YTD|1Y|5Y|MAX}` — Returns
  chart fragment containing:
  1. Timeframe selector buttons (`hx-get`, `hx-target="#chart-panel"`).
  2. Live hover readout bar (Date/Time, O, H, L, C, Vol — defaulting to latest
     bar).
  3. `<canvas>` element + embedded `<script type="application/json">` OHLCV
     payload + lightweight inline/module canvas initializer.
-
  `GET /tickers/{symbol}/financials?tab={income|balance|cashflow}&period={annual|quarterly}`
  — Returns tabular financial statement fragment.

## 3. Data Interface, Caching & Failure Modes
- **Provider Interface:**
  ```go
  type MarketDataProvider interface {
      Search(ctx context.Context, query string) ([]SearchResult, error)
      GetQuote(ctx context.Context, symbol string) (Quote, error)
      GetHistory(ctx context.Context, symbol, rng string) ([]OHLCV, error)
      GetFinancials(ctx context.Context, symbol, stmt, period string) (FinancialTable, error)
  }
  ```
