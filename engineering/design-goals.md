# Application design goals

**Draft for [A2][task].** This page collects decisions for review.

Chopstick supports local investment research using retained filings,
market data and issuer records. This guide will explain which capabilities
matter most when a design choice involves a trade-off.

## Current examples

- The [service overview](../README.md#development) explains which parts
  of the application remain usable when a worker or the gateway is down.
- [Ownership replay](../docs/ownership-scope.md#replay-cached-filings)
  can reconstruct stored results from retained filings. Checking for
  missing filings requires separate evidence from the index.
- The [cache roadmap](../roadmap/cache-plan.md) proposes extending offline
  reconstruction to other datasets and moving retained inputs to an
  archive. That work is still proposed.

## Decision for review

Which workflows should remain available when the network or an archive
is unavailable? Record the maintainer's priorities here and use them to
evaluate the [architecture rules](architecture-rules.md).

[task]: ../cleanup-plan.md#a2-agree-on-design-goals-and-architecture
