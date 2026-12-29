# Historical notes

Use the [operator guide](../docs/index.md) for current behavior and the
[backlog](../TODO.md) for verified remaining work. Historical commands,
schemas, paths, measurements and external proposals below reflect their
original context. They are not operating instructions.

## Processed material

The [archive](archive/) retains original discussions after consolidation.

| Notes | Current reference |
| --- | --- |
| `corp-cal.md` | [Calendar](../docs/calendar.md) |
| `ipo-spinoff.md` and `priority-queue.md` | [News](../docs/news.md) and [queue work](../TODO.md#ingestion-and-calendar) |
| `register.md` and `plan-register-indexes.md` | [Register](../docs/register.md) |
| `ownership.md` and `ownership-plan.md` | [Ownership](../docs/ownership-scope.md) |
| [SQL audit](../engineering/audits/database-audit.md), [results](../engineering/audits/database-audit-results.md) and [follow-ups](../engineering/audits/database-follow-ups.md) | [Database conventions](../engineering/database-conventions.md) |
| `daemon-pipeline-plan.md` | [Current service boundaries](../engineering/architecture.md) |

The [browser check](browser-debug-check.mjs) remains at its original path.
Review its [environment assumptions][browser-smoke-check]
before use.

## Unverified proposals

[Unverified material](unverified/) preserves ideas whose adoption is unclear.
Implemented portions are covered by the maintained guides.

- `plan-register.md` and `register-consolidation-plan.md` mix former CLI
  workflows with proposals for global identifiers and enrichment.
- `zzz-corporate-calendar.md` surveys supplemental extraction tools and
  possible datasets beyond the EDGAR pilot.
- `plan2.md`, `man-page.MD` and `architecture-diagram-to-be-v4.svg` assume
  older service or storage boundaries.
- `plan-multi-market.md` proposes cross-provider lineage and exact rates.
- `babushka.md` records the fixed Calendar issue and a possible external
  HTMX linter enhancement.
- The mirror, ETF providers, return tracking, taxonomy tuner and report
  format, and News classification notes describe possible extensions.
- The proxy follow-up targets a separate checkout. The ticker viewer
  specification describes routes that differ from the shipped Charts UI.

[browser-smoke-check]: ../engineering/development.md#browser-smoke-check
