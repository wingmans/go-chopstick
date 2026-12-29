# Return Tracking V1

## Summary

Build a local historical return tracker for hypothetical model portfolios.

The proposed first version would

- support US-listed stocks, ADRs, and ETFs in USD;
- compare one model portfolio with one benchmark;
- use an ETF, such as SPY, as the proxy for a published index;
- allocate target weights once and then let them drift;
- use dividend- and split-adjusted daily values;
- calculate cumulative total return, CAGR, calendar-year returns, and excess
  return;
- generate Markdown and JSON reports;
- keep market-data acquisition outside the return engine.

Reports must describe the result as hypothetical and warn about
survivorship bias when today's selected stocks are applied to earlier periods.

## Proposed inputs

Use the [market workflow](../docs/market-inspection.md) for acquisition.
[Portfolio](portfolio.md) scope remains open. Keep the comparison offline
and independent of [chart rendering](graphviewer.md). Record a single
approved dataset for both baskets and preserve its provider, adjustments
and verification evidence. A raw close alone cannot establish total return.

### Stable identity

Use an internal `security_id` as the permanent identity.

Do not use ticker, CIK, or ISIN as the primary key:

- a ticker identifies a listing and can change;
- a CIK identifies an SEC registrant, not necessarily one security;
- an ISIN identifies an instrument issue rather than the underlying company.

A security definition contains:

- stable ID;
- display name;
- currency, restricted to USD in V1;
- optional normalized CIK for linking to EDGAR;
- no provider-specific symbols.

A separate source-mapping manifest maps each security ID to Yahoo and Stooq
symbols. The return tracker does not read that mapping.

### Portfolio manifest

Keep user-authored definitions in JSON. The manifest contains:

- `schema_version`;
- securities;
- baskets;
- comparisons.

A basket contains:

- stable ID and display name;
- role: `portfolio` or `benchmark`;
- members identified by `security_id`;
- optional decimal target weights.

Weights follow these rules:

- either every member has a weight or none does;
- omitted weights mean equal allocation;
- supplied weights must total exactly 100%;
- weights are applied once at the effective start date;
- mixed weighted and unweighted members are invalid.

A single-ETF benchmark is represented as a one-member benchmark basket.
Custom benchmark baskets use the same model as portfolios.

A comparison contains:

- stable ID;
- portfolio basket ID;
- benchmark basket ID;
- requested start date;
- optional end date, defaulting to the latest approved observation.

### Candidate and canonical market data

A downloader candidate contains:

- security ID;
- observation date;
- currency;
- unadjusted close where available;
- adjusted close where available;
- dividend and split events where available;
- provider and provider symbol;
- declared adjustment capability.

The promoted canonical observation contract contains only:

- dataset ID;
- security ID;
- date;
- currency;
- positive `total_return_value`.

`total_return_value` is an index-like value whose ratios represent total
return. Its absolute level has no meaning.

A manual import must use this canonical format. Broker-specific conversion is
outside V1; the tool must not guess column meanings from arbitrary exports.

## Return Calculation and Reporting

### Date handling

For the requested period:

- choose the first US trading observation on or after the requested start;
- choose the last observation on or before the requested end;
- require every portfolio and benchmark member on every included date;
- reject leading gaps, internal gaps, late IPOs, and incomplete constituents;
- never silently drop a security or forward-fill a missing market observation.

The report must show both requested and effective dates.

### Basket calculation

For each basket:

1. Normalize each member's starting total-return value to one.
2. Allocate the starting basket value using its target weights.
3. Calculate each member's value from its adjusted-value ratio.
4. Sum member values for the basket value on every date.
5. Let weights drift without rebalancing.

This represents dividend reinvestment according to the selected provider's
adjustment convention.

The calculations produce:

- daily basket value and daily return series;
- cumulative total return;
- CAGR when the period is at least one year;
- complete calendar-year returns;
- a clearly labelled partial-period return where applicable;
- portfolio minus benchmark excess return in percentage points.

Do not sum constituent returns. Do not average daily constituent returns after
the initial allocation.

### Report contents

The Markdown report contains:

- comparison name and generation time;
- requested and effective dates;
- portfolio and benchmark definitions;
- initial weights;
- total return, CAGR, and excess return;
- annual return comparison;
- data source and dataset ID;
- validation or approval warnings;
- methodology and limitations.

The JSON report contains the same metadata plus daily basket values and
returns. It is the machine-readable contract for later web and risk analytics.

Write timestamped immutable reports and refresh `latest.md` and `latest.json`
only after both formats complete successfully.

## Acceptance checks

### Verification and promotion

Cover:

- agreement within 25 basis points;
- a blocking numerical discrepancy;
- a structural mismatch;
- explicit promotion approval with a recorded reason;
- rejection of mixed-source datasets;
- whole-comparison fallback to an eligible canonical source;
- rejection of Stooq as a total-return fallback;
- idempotent promotion by dataset ID.

### Return mathematics

Use hand-calculated fixtures for:

- one security;
- a two-security equal-weight portfolio;
- explicit unequal weights;
- weights drifting over multiple periods;
- a dividend-adjusted value differing from raw close;
- weekend start and end dates;
- total return, CAGR, annual return, and excess return;
- rejection of missing observations;
- proof that constituent returns are weighted rather than summed.

### Storage and reports

Verify:

- atomic and idempotent imports;
- preservation of older datasets;
- report reproduction from matching config and dataset ID;
- deterministic Markdown and JSON golden files;
- no network access during return calculation;
- failure without partial report replacement.

V1 is accepted when a fixture portfolio can be compared with an ETF benchmark,
the result matches hand calculations, its inputs are fully traceable, and the
same imported dataset reproduces byte-equivalent output.

## Explicit Exclusions and Defaults

V1 excludes:

- real trades, deposits, withdrawals, taxes, and fees;
- rebalancing;
- non-USD listings and FX conversion;
- direct price-index benchmarks such as `^GSPC`;
- historical index reconstruction;
- scheduled services and web UI;
- volatility, Sharpe ratio, drawdown, and tracking error;
- strategy selection and backtesting;
- VIX, intraday, and option data;
- automatic broker-format detection;
- silent provider mixing or missing-data repair.

Use EDGAR dividend observations as supporting evidence only. A reported
amount alone cannot establish a complete history of payments.
