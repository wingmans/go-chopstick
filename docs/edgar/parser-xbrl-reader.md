# Local submission parser and XBRL reader

The [filing workflow](../../internal/edgar/filing/workflow/) coordinates
selection, downloads, local parsing, and persistence. The
[parser](../../internal/edgar/parser/) reads local bytes without fetching
schemas or other resources. The workflow applies
[taxonomy mappings](taxonomy.md) after parsing.

## Usage

```sh
go run ./cmd/chop filings -c 0000789019 -f 10-Q -y 2025
go run ./cmd/chop filings -c 0000789019 -f 10-Q -y 2025 --reprocess
go run ./cmd/chop filings -c 0000789019 -n
go run ./cmd/chop parse -c 0000789019 -f 10-Q -y 2025
go run ./cmd/chop parse --file golden/formtypes/sample_10-K.txt
go run ./cmd/chop parse --file golden/formtypes/sample_10-K.txt --reprocess
go run ./cmd/chop-web
```

`filings` downloads missing raw submissions and processes them. `parse`
uses local submissions only. Both select by CIK, form, and filing year
from `data/cache/indexes/master.tsv`. Omitting the year selects all
available years. Missing local files in an index selection are skipped
by `parse`. For explicit inputs, repeat `--file` without index filters.
A missing explicit file is an error. `-f` selects a form type.

- `--reprocess` bypasses reuse without forcing a new download.
- `--noop` previews decisions without downloading, normalizing gzip,
  extracting XBRL, or writing results. It can read local headers and
  fingerprints. Combine it with `--reprocess` to preview a rebuild.

## Submission inventory

The reader accepts a `<SEC-DOCUMENT>` envelope, including the legacy
`PRIVACY-ENHANCED MESSAGE` wrapper. It keeps byte offsets into the
original submission, the ordered header, repeated and unknown fields,
filer and item collections, and header dates in `YYYYMMDD` format.
Accession identifies a filing. Multiple filings can share a date.

Each embedded document retains its type, sequence, filename, description,
inferred role, and source range. This avoids copying every attachment into
the parsed result. A discrepancy in the declared document count produces
a diagnostic. A truncated envelope can prevent parsing entirely.

| Sample | Documents | Facts |
| --- | ---: | ---: |
| [10-K](10-K.md) | 130 | 1,869 |
| [10-Q](10-Q.md) | 106 | 1,580 |
| [8-K](8-K.md) | 10 | 28 |

The quarterly sample declares 107 documents. The difference from the
106 found in the file illustrates why the inventory is retained.

## XBRL instances

The reader checks filename and submission metadata, then verifies the
root element and namespace with `encoding/xml`. Conventional instances
often end in `_htm.xml`. An SEC document marked `TYPE=XML` can even
contain CSS or JavaScript. Taxonomy linkbases such as `_def.xml`,
`_lab.xml` and `_pre.xml` remain in the inventory.

The extracted instance already incorporates inline transformations.
Applying scale or sign again would change the value. The parser reads
the instance once and does not merge the inline HTML representation.

- Facts preserve concept, value, context and unit references, precision
  or decimals, language, nil status, available IDs and source document.
  Numeric strings preserve precision. Keep duplicates, missing facts,
  nil values, and zero distinguishable.
- Contexts preserve entity and scheme, instant or duration, and explicit
  and typed dimensions. XBRL dates retain their XML-decoded values.
  Unit measures include numerators and denominators for divided units.
- Namespace URI and local name identify concepts and dimensions across
  prefixes. Extensions stay available. Resolve context and unit IDs
  within their instance using `Context`, `Unit`, and `FactsByConcept`.
- Schema references, footnote resources, and relationships retain
  supporting evidence. XML nesting is limited to 256 elements.

The reader handles US-ASCII declarations. After strict XML parsing fails,
reviewed legacy patterns can be normalized in memory. The original
filing remains unchanged. See [diagnostics](xbrl-parsing-error-fix.md)
and the [malformed fixtures][fixtures].

## Extraction results

| Status | Interpretation |
| --- | --- |
| `complete` | Extraction finished. External taxonomy and schema validation are separate. |
| `no_xbrl` | No instance was found. Metadata and exhibits remain useful. |
| `unsupported` | Inline-only input cannot supply an extracted instance. |
| `partial` | Inspect extraction errors, broken references or unsupported elements. |

Envelope failures prevent usable output. A readable submission can be
persisted and still fail on `xbrl_error` or `xbrl_reference` diagnostics.
A document-count warning alone does not fail the filing. Batch summaries
track selected, processed, reused, planned, and failed counts. Individual
filing failures do not stop the batch. Cancellation or an unreadable
master index can stop traversal. Check the exit status and diagnostics
before assuming every selected filing succeeded.

## Persistence and reuse

The first filer CIK determines storage, falling back to the header CIK.
Do not infer it from the accession prefix or override it with the CIK
from a selected index row. Metadata retains all filers. A cached
`source_path` such as `0000950170-25-010491.txt` resolves relative to
the filings directory when `source_base` is `filings`. Explicit sources
outside it use `absolute`.

The workflow writes `data/parsed/<CIK>/<accession>/filing.json`. The
[compact filing view](filing-view.md) and [dividend view](dividends.md)
also have JSON copies. Financial processing writes those copies before
committing the SQLite views together. The web application reads the
SQLite projections and opens local artifacts for inspection.

On the warm path a matching source fingerprint and a reusable SQLite view
with the same source path avoid loading verbose JSON. Reusable parsed
JSON can restore a missing view. Missing or damaged parsed results then
require extraction. Check identity, source location and checksum,
parser and schema versions, and extraction status when investigating
reuse. Permission failures are reported. See [reuse decisions][reuse]
and the [JSON benchmark](json-benchmark.md).

[reuse]: ../../internal/edgar/filing/workflow/reuse.go
[fixtures]: ../../internal/edgar/parser/testdata/malformed-xbrl/README.md

## References

- [XBRL 2.1 specification](https://www.xbrl.org/Specification/XBRL-2.1/REC-2003-12-31/XBRL-2.1-REC-2003-12-31%2Bcorrected-errata-2013-02-20.html)
  for instance structure and document-local context/unit references.
- [SEC webmaster FAQ](https://www.sec.gov/about/webmaster-frequently-asked-questions)
  for complete-submission header and document-format guidance.
- Design inspiration: [palafrank/edgar folder.go](https://github.com/palafrank/edgar/blob/master/folder.go)
  and [filing.go](https://github.com/palafrank/edgar/blob/master/filing.go).
  No runtime dependency on that library is planned.
- Consult SEC EDGAR documentation when format behavior is ambiguous; document
  assumptions and limitations rather than inferring universal rules from the
  three fixtures.
