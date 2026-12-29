# Filings cache, offline replay and archive roadmap

Keep the original inputs so we can change how Chopstick parses, stores and
queries data without downloading it again. First prove that the CLI can
rebuild the analytical databases offline from a clean data directory.
Fill any replay gaps before adding archive support.

V1 ends with SEC submissions on a mountable 2 TB disk. On the road,
Chopstick can still use local files and download new filings to the SSD.
Sync them manually when the disk is connected again.

## Storage model

Keep the existing layout under `CHOP_DATA_DIR` (default `data/`). The
archive mirrors the relative paths of retained inputs. For example,
`cache/filings/<accession>.txt` has the same name under either root.

| Data | Where it lives | Retention |
|---|---|---|
| Source files and reference snapshots | SSD and archive | Keep long term |
| Parsed files and analytical SQLite databases | SSD | Rebuild from inputs |
| Reports and experimental datasets | Where the work runs | Recreate |
| NATS, polling state, logs and temporary files | SSD | Keep local |

Inventory inputs across the whole data root. SEC submissions live under
`cache/filings/`, Russell snapshots under `raw/constituents/` and Yahoo
price batches under `market/yahoo/`. Copying only `cache/` would miss inputs.

## V1 roadmap

### 1. Audit offline replay

For each dataset, record its source files, required reference data, CLI
invocation, outputs and dependencies. Use that inventory to establish
replay order. Start with the [CLI reference](../docs/cli-reference.md) and
check each path against a clean data root.

| Dataset | Replay path to verify |
|---|---|
| SEC financial filings | `chop parse --reprocess` |
| Ownership filings | `chop ownership replay` |
| SEC indexes | Check offline extraction and stitching from quarterly ZIPs |
| Prices | `chop prices reprocess` |
| Forex | `chop forex reprocess` |
| Register | `chop register reprocess` |
| Calendar | `chop register calendar reprocess --from=YYYY-MM-DD` |
| S&P 500 and Nasdaq-100 | `chop constituents reprocess` |
| Russell 1000 and 2500 | Check whether retained snapshots suffice directly |
| Ownership mapping | `chop register map-ownership --apply` |

Two cases deserve an early check. Can we regenerate the quarterly TSVs
and `master.tsv` from retained ZIPs without running a network refresh?
Can consumers read Russell snapshots directly after a clean setup? Add
a replay step only where a derived output actually needs rebuilding.

### 2. Fill missing CLI replay paths

Extend existing commands first. Reuse the parsers, importers and stores
behind them. Follow the [CLI rules](../engineering/cli-rules.md) for additions.
Keep replay usable without the gateway, credentials, NATS or workers.
Preserve the inputs and report unreadable or invalid files by name.

Keep replay and coverage separate. [Ownership replay][replay] scans files
that exist and can resume after interruption. It cannot tell which files
are absent. Compare against a retained index or a known accession list
to identify missing submissions. Fetch those separately. Ownership
backfill with `--reprocess` can download missing files.

[replay]: ../docs/ownership-scope.md#replay-cached-filings

### 3. Prove offline reconstruction

Start with a known sample of ownership filings, then repeat the test for
each dataset in the inventory.

1. Stop the outbound gateway for the integration test. Leave gateway
   credentials unset and keep NATS and workers out of the replay path.
2. Point `CHOP_DATA_DIR` at a clean temporary directory. Populate it only
   with the selected source files and required reference snapshots.
3. Initialize the required disposable SQLite databases with `chop setup`
   and run the replay commands in dependency order.
4. Compare results with known values. For ownership, compare accessions,
   holdings and reported totals. For prices and forex, compare observations
   for the same instruments and dates.
5. Rerun to check resume behavior and duplicate handling. Omit one known
   filing and verify coverage identifies its accession. Check that replay
   reports an unreadable input without trying to fetch it.
6. Restore the gateway to its prior state and remove the temporary data.

Use fixture tests that fail on any attempted upstream request. A stopped
gateway blocks successful downloads but cannot prove no request was tried.

Move on to the archive once every analytical dataset can be reconstructed
from retained inputs alone.

### 4. Archive SEC submissions on the mounted disk

Start with manual, one-way sync. Verify that the intended disk is mounted
and that the archive directory exists on it. Never create a substitute
archive on the internal disk. These examples use the default data root
and an illustrative mount point.

Copy completed submissions, leaving existing archive files untouched.

```bash
rsync -a --ignore-existing --include='*.txt' --exclude='*' \
  data/cache/filings/ /Volumes/Archive/chopstick/cache/filings/
```

Check for missing or differing files with a checksum dry run.

```bash
rsync -rcni --include='*.txt' --exclude='*' \
  data/cache/filings/ /Volumes/Archive/chopstick/cache/filings/
```

Investigate any differences manually. Treat the local file as the only
copy until verification succeeds. Keep local removal manual.

Repeat the ownership test with a fresh disposable database and point
`chop ownership replay --cache-dir` at the mounted filings directory.
Compare the same accessions, holdings and totals with the local run.

### 5. Add optional archive lookup for SEC filings

Introduce one optional setting, `CHOP_ARCHIVE_DIR`, for the archive root.
When unset, preserve current local behavior. Reuse the existing
[SEC path and download helpers](../internal/edgar/sec/filings.go) and add a
small lookup helper for the two roots.

| Local file | Archive | Acquisition | Replay |
|---|---|---|---|
| Present | Any state | Read local | Read local |
| Missing | File present | Read archive | Read archive |
| Missing | File absent | Download locally | Report if expected |
| Missing | Disk unavailable | Download locally | Report unavailable |

- Check the configured mount at the start of a batch. If it disappears,
  report it once and continue with available local files. Mark archive
  coverage incomplete until the disk is available again.
- For directory replay, scan both available locations and process each
  accession once, preferring the local copy. For coverage, count a filing
  found in either location once.
- Keep the archive read-only during processing. If a compressed submission
  needs normalization, work on a local copy. Keep new downloads local and
  publish completed files atomically through the existing downloader.

Verify local-only, archive-only, duplicate and missing submissions, plus
a disconnected disk. V1 is complete when an archived filing remains usable
after its verified local copy is removed and acquisition still works away
from the disk.

## After v1

### 6. Extend archive reads to other datasets

Start with Yahoo price CSV batches and ECB forex XML files. Use the same
replay commands and compare results for identical selections. Decide how
to preserve revisions before syncing mutable feeds or active SEC indexes.

### 7. Move the archive to another machine

When the disk moves, consider a read-only HTTP service for submissions,
size checks and mount health. Keep upstream requests, credentials and rate
limits in ingest. Address access control and timeouts then. Avoid one
request per filing for large coverage reports.

## Later mirror experiment

After testing the mounted archive, evaluate whether a remote mirror is
needed. Round-trip compressed objects byte for byte and verify their hashes
with bounded memory. Prove that retained objects and their metadata suffice
to reconstruct the catalog offline before proposing a service.

## Storage experiments

Once replay is reliable, compare storage choices using identical inputs.
Record the source identifiers, filing dates, parser versions, input
selection and reference snapshots so each experiment can be repeated.

| Target | Experiment |
|---|---|
| SQLite | Baseline for application queries and storage size |
| DuckDB | Compare large ownership datasets across quarters |
| PostgreSQL | Test relational queries with concurrent users |
| Parquet | Measure compression and scan speed for selected columns |
| Graph database | Explore shared holders and director relationships |

Measure raw bytes, stored bytes including indexes, replay time and
representative query times. Separate file reads, parsing and persistence.
Add a dedicated exporter when an experiment calls for one. Keep v1 free
of background sync, automatic eviction and a separate cache database.
