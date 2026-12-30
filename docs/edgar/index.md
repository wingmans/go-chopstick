# EDGAR ingestion and filing analysis

See the [operator guide](../index.md) for service startup, backfill, and
rebuild. [Architecture][architecture] describes event delivery.
[News](../news.md), [Calendar](../calendar.md), and
[ownership](../ownership-scope.md) have distinct selection rules.

## Source files and local commands

Paths are relative to `CHOP_DATA_DIR`, which defaults to `data/`.
Set `CHOP_SEC_USER_AGENT` to include contact information. Network requests
use the [outbound gateway](../outbound-gateway.md).

| Input or output | Location |
| --- | --- |
| Quarterly SEC ZIPs | `cache/index-zips/` |
| Extracted TSVs | `cache/indexes/quarterly/` |
| Combined local index | `cache/indexes/master.tsv` |
| Complete submissions | `cache/filings/<accession>.txt` |
| Parsing artifacts | `parsed/<10-digit-cik>/<accession>/` |
| Web projections | `analysis.db` |

```sh
./bin/chop index refresh --from-year 2022 --noop
./bin/chop index refresh --from-year 2022
./bin/chop filings --cik 789019 --form-type 10-Q --year 2025 --noop
./bin/chop parse --file golden/formtypes/sample_10-Q.txt --noop
```

Index refresh starts no earlier than 2016. It stitches retained quarterly
TSVs into the local master. A complete local master can cover a subset of
SEC history. `index refresh --latest` requests a fresh latest quarter.
`index import --latest` submits the newest **local** quarter
to running ingest over TCP. `index status` reports import coverage.
Index checksum sidecars use the `-CHK.txt` suffix and record the SHA-256,
size, source, and check time.

### Select filings by accession

Pass `--accessions-file` to `chop filings` with one dashed SEC accession
per line, for example `0000092122-26-000054`. Blank lines and duplicates
are ignored. The command rejects empty lists, file paths in the list
and malformed numbers. The
[ownership example](../cheat-sheet.md#targeted-quarterly-filings)
uses the same cache and parser as any other filing download.

The command first finds every requested accession in the local master
index, applying the form, year and issuer filters together. If any entry
is missing or filtered out, it lists the unmatched numbers and stops
before downloading. For a joint filing, the first matching index row
supplies the archive path. Use `--cik` or `--set` to narrow the issuers.
Only the matching rows are buffered. Without a list, filings stream as
usual.

## Index records

The master index is read as a stream. `IndexReader.Next` parses and returns one
`EdgarIndex` at a time, so a multi-gigabyte `master.tsv` does not need to fit in
memory. `IndexFilter` can restrict records by CIK and by one or more exact form
types.

The SEC fields are represented as follows:

| Field | Meaning |
| --- | --- |
| `CIK` | Central Index Key identifying the filer |
| `CompanyName` | Filer name associated with the filing |
| `FormType` | Submitted SEC form, such as `10-K` or `10-Q` |
| `DateFiled` | Filing date, parsed as `time.Time` |
| `FilingPath` | SEC-relative path to the raw submission text file |
| `IndexPath` | Optional legacy value retained when reading old local TSVs |

New extraction writes the five authoritative SEC master-index fields. It does
not synthesize an HTML index path. `IndexReader` still accepts old six-column
local TSVs so existing cache files can be read during migration.

## Unique form types

`UniqueFormTypes` scans the master index through `IndexReader`, collects form
types in a set, and returns sorted unique values. The set is small even when
the source file is very large.

## Filing downloads

`filings` selects from the master, downloads missing submissions, and
processes them. `parse` uses local submissions only. Run
`chop parse --reprocess` to replay all cached financial submissions,
including filings absent from the master. Add `--noop` to preview. See the
[parser guide](parser-xbrl-reader.md) for selection and failure behavior.

The serial downloader uses the SEC-relative filing path for the request
and stores the final filename locally. It ignores the optional HTML index
path. A temporary file is renamed into place after a successful response.
Older gzip-wrapped submissions can be expanded locally. Preserve source
encoding and raw content for deterministic replay.

The ingest process shares a 125 ms request gate across SEC readers. Local
file checks consume no request budget. The gateway also enforces a common
limit across processes.

## Document inspection

For a locally parsed filing, substitute its CIK and accession in these
examples. The standalone viewer listens on `127.0.0.1:8091` by default.
Use `--address` to choose another loopback address.

```sh
go run ./cmd/chop artifacts list \
  --cik 0001898496 \
  --accession 0001213900-26-111193

go run ./cmd/chop artifacts extract \
  --cik 0001898496 \
  --accession 0001213900-26-111193 \
  --type EX-99.1 --type GRAPHIC

go run ./cmd/chop artifacts serve \
  --cik 0001898496 \
  --accession 0001213900-26-111193

go run ./cmd/chop artifacts clean --confirm \
  --cik 0001898496 \
  --accession 0001213900-26-111193
```

Extraction preserves filenames for HTML references, decodes graphics,
and limits a bundle to 300 MiB. The viewer filters documents by name,
type, and graphics. Arrow keys navigate visible results. Cleanup requires
`--confirm` and a matching generated manifest. It removes only the selected
bundle and leaves raw and parsed files in place. Use `--noop` to check
that the manifest matches before cleanup or to count the documents
selected for extraction.

## Filing review and recovery

On the Filings page, choose **Review filings** to list local filings
with malformed XBRL or broken references. Open a filing marked **Needs
review** to inspect the diagnostics. Saving partial results and
acknowledging a queue message leave the review open.

A clean replay closes the review. Choose **Dismiss** on the filing
detail page to close the current item without correcting its source.
Diagnostics and independently supported figures stay visible. Calculations
that depend on defective evidence remain unavailable. A changed source
with a defect or a changed defect opens a new review. If the review has
changed or closed since the page loaded, reload the filing.

Dismissals survive restart and reuse of the same evidence. They live
in `analysis.db` and are lost when that database is recreated. Existing
databases without review fields require recreation and replay.

If a queued submission is missing, extraction stops for that accession.
Use `chop failures list` to identify the blocked filing. Restore the
source or request acquisition before `chop failures retry --stage process`.
Processing never downloads the submission itself.

Temporary financial and ownership processing errors retry after 45–60
seconds initially. The delay range doubles after each failure up to
12–16 minutes, subject to the configured attempt limit. Exhausted work
remains available for manual retry.

## Polling diagnostics

A preview with `--noop` prints the index plan or filing counts even with
`--log=off`. After `chop index import --dry-run`, `chop status` and
`chop index status` retain the most recent preview counts or error until
ingest restarts. The last committed import stays separate.

Use `chop status` and `chop failures list` for live operation.

See [Atom encoding and accession normalization](sec-xml-encoding.md)
and [SEC references](sec.md).

## Reading and validating results

- [10-K](10-K.md), [10-Q](10-Q.md), and [8-K](8-K.md) fixture walkthroughs
- [Parsing and XBRL](parser-xbrl-reader.md) and
  [legacy extraction diagnostics][xbrl-parsing-error-fix]
- [Compact views](filing-view.md), [dividends](dividends.md), and
  [JSON benchmark](../../engineering/audits/json-benchmark.md)
- [Taxonomy](taxonomy.md), [data quality](data-quality.md),
  [lint and coverage](taxonomy-linter.md), and [validation](validation.md)

[architecture]: ../../engineering/architecture.md
[xbrl-parsing-error-fix]: ../../engineering/audits/xbrl-parsing-error-fix.md
