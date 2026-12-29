# Application design goals

**Draft for [A2][task].** These goals guide feature decisions.

Chopstick is a personal investment research tool. It should help an
investor notice what changed, inspect the evidence and test whether an
idea would have made a difference to a portfolio.

## Five-year goals

These goals describe what the maintainer wants to do with Chopstick.
The [roadmap](../roadmap/README.md) tracks proposals separately.

- Track real portfolios and simulate portfolios of shares listed on major
  markets. Build coverage across most mature markets, prefer open data
  wherever possible and let the investor choose which inputs to retain.
- Rank new filings from the SEC Atom feed by their relevance to the
  investor. Compare successive 10-K and 10-Q filings to see which risks
  a company has added, removed or described differently. Show the relevant
  passages so the investor can judge the significance of a change.
- Follow potential IPOs through S-1 filings, amendments and related forms.
  Track stock splits and other newsworthy events. Distinguish an early
  [filing candidate](../docs/news.md) from a confirmed event.
- Highlight insider purchases more prominently than sales. Follow changes
  in the reported holdings of selected large investors.
- Let people query the underlying data and carry out their own quantitative
  analyses beyond the built-in screens. Excel is a likely starting point.
- Test whether a few simple financial ratios derived from XBRL can predict
  a later outcome. The definition of success and the time horizon are open.

## Correctness when evidence is incomplete

Prioritize correctness over returning a result immediately. Show the
available evidence and warn the investor about what is missing. Withhold
any comparison or calculation that depends on the missing evidence.

### Comparative figures in later filings

Check the evidence for each figure and period. A verified prior-year
figure in a later filing can support a calculation. Show which filing
supplied each figure and flag any missing original filing.

For example, if the 2025 10-K reports verified, comparable revenue for
2024 and 2025, show revenue growth and cite the 2025 filing for both
figures. Comparing changes in risk disclosures still requires the text
of both 10-Ks. Keep that comparison pending until both filings have been
parsed and verified. During development, the operator decides when to
retrieve the missing filing.

The [current history view](../docs/edgar/filing-view.md#company-history)
shows source evidence. Growth and risk comparisons remain in
[I4](../TODO.md#ingestion-and-calendar).

### Conflicting figures

If a newer filing reports a different value for the same figure and
period and Chopstick cannot verify it, keep the older verified value
visible with its source. Warn beside the value, identify the newer filing
and explain what could not be verified. Include both accession numbers so
the operator can inspect the evidence and follow up with a specific
question. Withhold calculations that depend on resolving the conflict.

### Conflicting ticker assignments

During development, every change to an existing ticker's CIK requires
the maintainer's explicit approval. Before requesting approval, verify
the change using a filing or official notice that names both companies
and gives the effective date. Treat the change as issuer succession only
if that evidence confirms one company succeeded the other. A shared ticker
or accession alone leaves the conflict open.

Keep the stored mapping while the conflict is open. Price sync should
warn and skip the affected ticker, then continue with the others.

## Reliability in daily use

The application should run reliably over years of routine use. When a
job fails, the logs should identify the affected work, where it stopped,
what succeeded and what went wrong. The operator should be able to
diagnose the problem and decide what to retry from that evidence.

## Offline operation and recovery

When internet access is down, `chop process run` should keep processing
retained raw files into local databases and other storage. `chop-web`
should keep serving local data. Both workers need local JetStream for
queued work.

`chop ingest run` should resume acquisition automatically when the network
returns, including downloads interrupted by the outage. It should keep
downloading and queuing work while processing, the web viewer or both are
stopped. Processing should be able to catch up when it restarts.

During development, the archive is a folder under `data/` on the same
disk as the local cache. There is no separate cache server.

The long-term goal is to keep downloading while the archive is offline,
as long as local storage is available. Ingest should save new raw files
locally. Once the archive is available again, copy those files to it and
verify the copies. The [archive roadmap][sync] starts with manual sync.

## Learning and experimentation

Building Chopstick should be fun. Learning how the SEC and other markets
work and experimenting with local language models are goals in their own
right. A business idea might emerge along the way.

Possible experiments include running or training a model to rank filings,
searching news about followed companies, assessing sentiment and adding
technical analysis to charts. The choice of model, tools and indicators
remains open.

## Current examples

- The [service overview](../README.md#development) explains which parts
  of the application remain usable when a worker or the gateway is down.
- [Ownership replay](../docs/ownership-scope.md#replay-cached-filings)
  can reconstruct stored results from retained filings. Checking for
  missing filings requires separate evidence from the index.
- The [cache roadmap](../roadmap/cache-plan.md) proposes extending offline
  reconstruction to other datasets and moving retained inputs to an
  archive. That work is still proposed.

Use these priorities to review the [architecture rules](architecture-rules.md).

[sync]: ../roadmap/cache-plan.md#4-archive-sec-submissions-on-the-mounted-disk
[task]: ../cleanup-plan.md#a2-agree-on-design-goals-and-architecture
