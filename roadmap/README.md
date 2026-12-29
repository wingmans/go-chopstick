# Roadmap

These proposals are drafts. Track scheduled work in [TODO.md](../TODO.md).

- [Cache and offline replay](cache-plan.md) proposes testing
  offline reconstruction before adding a mounted archive and remote storage.
- [Graphviewer extraction](graphviewer.md) proposes moving the
  reusable chart component and its tests into a separate GitHub repository.
- [Portfolio module](portfolio.md) awaits specifications. The proposed
  [return calculations](return-tracking.md) compare hypothetical baskets.
- [Calendar evidence](calendar.md) covers C1–C3.
- [Register evidence](register.md) covers R1–R2 and RU1–RU4.
- [News classification](news-classification.md) would use filing evidence.
- [Taxonomy tuner](taxonomy-tuner.md) describes X2 and links its proposed
  report contract.
- [Manual pages](man-page.MD) would supplement Kong help.
- [Coverage profiles](coverage-profiles.md) records a deferred proposal.
- [Index performance](master-index-options.md) records deferred options.
- [Multi-market sources](plan-multi-market.md) describes exchange data needs.
- [Other exchanges](other-exchanges.md) is deferred until the SEC
  and EDGAR workflow has proved reliable in routine use.
- **Fault injection** comes last. Start only when [TODO.md](../TODO.md)
  has no open items and the rest of the roadmap is implemented.

## Possible work in other projects

- An HTMX checker could compare `hx-target`, `hx-select` and swap mode
  across successive requests. See the [Calendar regression][filters].
- In `wingmans/go-proxy-app`, evaluate a policy for the throttling
  component with shared per-request budgets for SEC hosts, rejection of
  unknown destinations, pinned builds and health checks. Keep current
  [gateway requirements](../engineering/development.md) in force,
  including credentials and no direct fallback.

[filters]: ../engineering/development.md#calendar-filters-and-nested-pages
