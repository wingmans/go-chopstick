# SEC XML encoding

The polling worker accepts an SEC `getcurrent` Atom feed that declares
`ISO-8859-1`. It converts that encoding while reading the feed.

## Accession URL format

SEC commonly places accessions in feed links as an 18-digit value:

```text
.../edgar/data/320193/000032019326000001-index.htm
```

The normalized accession format used by the application is:

```text
0000320193-26-000001
```

The fetcher accepts both URL formats and normalizes the numeric form. If the
accession format is not recognized, the entry is skipped. DEBUG logging reports
the total entries, normalized events, and skipped entries:

```text
SEC Atom feed parsed entries=100 events=100 skipped=0
```
