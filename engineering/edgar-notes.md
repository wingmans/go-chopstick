# Filing implementation notes

See the [operator guide](../docs/edgar/index.md) for supported inputs
and output. The extraction outlines describe the example filings and
include design alternatives.

## 10-K

### Extraction outline

The recommended first implementation is:

1. Parse the SEC submission envelope and isolate each `DOCUMENT` block.
2. Select `msft-20260630_htm.xml` when it is available.
3. Parse the normalized instance with a namespace-aware XML parser.
4. Build maps for context ID, unit ID, and concept QName.
5. Iterate through facts and resolve each fact's context and unit.
6. Preserve dimensions, decimals, scale, sign, and the original value.
7. Load the Microsoft XSD when concept labels, data types, or relationships are
   needed.
8. Use the Inline XBRL HTML only when visible placement, narrative text, or
   table presentation is important.

A useful fact model is:

```text
Fact
  Concept
  Namespace
  Value
  ContextID
  UnitID
  Period
  EntityCIK
  Dimensions
  Decimals
  Scale
  Sign
```

The main complications are the SEC wrapper, XHTML presentation markup, Inline
XBRL transformation rules, continuation chains, hidden facts, dimensional
contexts, footnotes, and company extension concepts. The normalized instance
avoids most XHTML handling while retaining the annual filing's semantic XBRL
data.

## 10-Q

### Extraction outline

The recommended first implementation is:

1. Parse the SEC submission envelope and isolate each `DOCUMENT` block.
2. Prefer `msft-20241231_htm.xml` when it is available.
3. Parse the normalized instance with a namespace-aware XML parser.
4. Build maps for context ID, unit ID, and concept QName.
5. Iterate over facts and resolve each fact's context and unit.
6. Preserve dimensions, decimals, scale, sign, and the original value.
7. Later compare the normalized instance with the Inline XBRL facts in
   `msft-20241231.htm`.

A useful fact model is:

```text
Fact
  Concept
  Namespace
  Value
  ContextID
  UnitID
  Period
  EntityCIK
  Dimensions
  Decimals
  Scale
  Sign
```

The main parsing complications are XHTML embedded around the facts, numeric
transformation rules, continuation chains, hidden facts, dimensional contexts,
and company extension concepts. The normalized instance avoids most XHTML
handling while retaining the semantic XBRL data.

## 8-K

### Extraction outline

This filing requires two extraction paths:

1. Parse the SEC submission envelope and isolate each `DOCUMENT` block.
2. Parse `msft-20260429_htm.xml` for document/entity XBRL metadata.
3. Resolve the four contexts and their stock-class dimensions.
4. Parse `msft-ex99_1.htm` as HTML for the earnings-release narrative and
   tables.
5. Treat the exhibit's GAAP and non-GAAP values as presentation data unless
   they can be validated through another structured source.

For XBRL metadata, a small fact model is sufficient:

```text
Fact
  Concept
  Namespace
  Value
  ContextID
  EntityCIK
  Dimensions
```

For the earnings release, the important additional model is table-oriented:

```text
Report
  Title
  ReportDate
  PeriodEndDate
  Sections
  Tables
    RowLabel
    Columns
    Values
    Units
```

The key assessment result is that this 8-K is XBRL-enabled at the filing
metadata level, but it is not a numeric XBRL financial statement filing. A
general extractor must therefore support filings where XBRL metadata exists
while substantive financial data remains in HTML exhibits.

## Inspecting the local polling catalog

Inspect the catalog and rejected entries under the default data root.

```sh
sqlite3 -readonly data/polling.db \
  'SELECT COUNT(*), MAX(processed_at) FROM processed_accessions;'
sqlite3 -readonly data/polling.db \
  'SELECT received_at, title, reason FROM dead_letters ORDER BY id DESC LIMIT 20;'
```

## Atom feed encoding

The SEC `getcurrent` Atom feed may declare `ISO-8859-1` encoding. Go's XML
decoder does not handle non-UTF-8 encodings by default and returns:

```text
xml: encoding "ISO-8859-1" declared but Decoder.CharsetReader is nil
```

The polling fetcher configures `xml.Decoder.CharsetReader` with
`golang.org/x/net/html/charset` so the declared encoding is converted while
the feed is decoded.

## Parser references

- Design inspiration: [palafrank/edgar folder.go](https://github.com/palafrank/edgar/blob/master/folder.go)
  and [filing.go](https://github.com/palafrank/edgar/blob/master/filing.go).
  No runtime dependency on that library is planned.
- Consult SEC EDGAR documentation when format behavior is ambiguous; document
  assumptions and limitations rather than inferring universal rules from the
  three fixtures.

## Taxonomy versions

The registry has both a schema version and a taxonomy version. Changes must be
reviewed and committed like code because they can change displayed values and
comparisons.

## Storage Decision

The taxonomy is application configuration and is version-controlled with the
code that interprets it.

The taxonomy does not belong beside golden filings. The directory boundaries
are:

- `internal/edgar/filing/taxonomy.json`: shipped default taxonomy;
- `golden/`: test filings and expected results;
- `data/sets/`: constituent memberships;
- `data/parsed/`: generated parsed results;
- `data/cache/filings/`: pristine downloaded filings.
