# Master Index Discovery Performance

## Status

This is a future review note. It does not authorize a new service, scheduler,
database, or pipeline framework.

The November 2026 development `master.tsv` was about 500 MB and contained
about 5.8 million rows. A complete scan is therefore visible during startup or
backfill even when most source filings are already cached.

No optimization is currently planned. This note records the measurements and
options discussed on 4 November 2026 so the decision can be revisited later.

## Observed Backfill

One backfill discovery run reported:

```text
examined=5804940 matched=2492951 new=0 duration_ms=488972
```

Discovery therefore spent about eight minutes and nine seconds finding no new
accessions. Stitching the quarterly TSV files, including refreshing the latest
period, takes less than 20 seconds.

A warm-cache `wc -l` over the approximately 500 MB stitched file completed in
about 0.6 seconds. That is not a parser benchmark, but it demonstrates that raw
file reading is not sufficient to explain the discovery duration.

## Current Path

Discovery currently performs these operations sequentially:

1. Scan `master.tsv` one line at a time with `bufio.Scanner`.
2. Split and normalize every row.
3. Parse the filing date for every valid row.
4. Apply financial and market-wide ownership policies. Startup also
   includes [recent News candidates](../../docs/news.md).
5. Collect matching records in batches of 1,000.
6. Insert accessions and outbox messages into `polling.db` in one transaction.
7. Publish pending outbox messages to NATS, waiting for each acknowledgement.

The reported discovery duration therefore includes file parsing, filtering,
SQLite work, and NATS publication. Do not assume that line-by-line reading is
the dominant cost until these parts are measured separately.

`bufio.Scanner` is buffered. Although the API returns one line at a time, it
does not issue one disk read per line. In the observed `new=0` run, the more
important work was approximately 2.49 million attempted accession inserts and
an outbox check after every batch of 1,000 matching rows.

Known avoidable work includes:

- allocating all fields with `strings.Split` for every row;
- parsing dates before knowing whether a row is relevant;
- repeatedly normalizing and linearly searching configured CIKs;
- rescanning unchanged historical quarters on every fresh reconciliation;
- publishing NATS messages synchronously one at a time.

The [optimization proposals](../../roadmap/master-index-options.md) remain
deferred. These measurements describe the original development run.
