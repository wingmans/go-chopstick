# Register import notes

## December 9, 2026 snapshot

The retained SEC archive is
`data/cache/register/sec/submissions-2026-12-09.zip`, about 1.5 GiB. It contains
996,019 filer JSON files and 5,574 supplemental filing-history files. The filer
JSON includes CIK, company names, SIC, addresses, and contacts. Where supplied,
it also includes tickers and exchanges. Filing-history entries include forms,
dates, accession numbers, and document filenames.

The snapshot import stored profiles and former names in `data/register.db`.
The ZIP retains the ticker, exchange, and filing-history fields for replay.

| SQLite object | Rows | Disk space |
| --- | ---: | ---: |
| `filers` table | 996,019 | 168.5 MiB |
| `filers` including indexes | | 222.0 MiB |
| `names` including its index | 73,295 | 12.4 MiB |
| Entire `register.db` | | 234.5 MiB |

## Unresolved proposals

The December note proposed requiring a ticker and a non-OTC exchange
before writing profiles and former names. This could reduce storage but
would exclude filers without a qualifying listing. The importer still
reads all filer entries. Keeping the full ZIP allows replay if the
selection policy changes.

Download-start and ZIP-ready messages plus progress every 100,000 profiles
were proposed. The importer reports snapshot results. These milestones
are proposals, as is extending full Register-style replay to other groups.
Prices replay still selects securities through a manifest or named set.

See [Register](../../docs/register.md) for the current workflow.
