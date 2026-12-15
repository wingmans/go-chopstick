# Register import notes

## December 9, 2026 snapshot

The retained SEC archive is
`data/cache/register/sec/submissions-2026-12-09.zip`, about 1.5 GiB. It contains
996,019 filer JSON files and 5,574 supplemental filing-history files. The filer
JSON includes CIK, company names, SIC, addresses, and contacts. Where supplied,
it also includes tickers and exchanges. Filing-history entries include forms,
dates, accession numbers, and document filenames.

The current import stores profiles and former names in `data/register.db`.
The ZIP retains the ticker, exchange, and filing-history fields for replay.

| SQLite object | Rows | Disk space |
| --- | ---: | ---: |
| `filers` table | 996,019 | 168.5 MiB |
| `filers` including indexes | | 222.0 MiB |
| `names` including its index | 73,295 | 12.4 MiB |
| Entire `register.db` | | 234.5 MiB |

## Proposed filter

Before inserting into SQLite, require at least one reported ticker and at least
one reported exchange other than OTC. Insert the profile and former names only
for qualifying filers. This includes foreign issuers with a reported exchange
listing. SIC remains available as an industry filter.

Keep the complete ZIP. The filter reduces SQLite writes and database size. A
fresh development database can be populated by `chop setup --register` followed
by `chop register reprocess`, using the retained SEC files. The filter is
pending approval.

## Import feedback

The first sync downloads the full ZIP, then decompresses and parses each filer
profile and writes the SQLite rows individually. The command prints a summary
when the import completes. Proposed feedback is a message when the download
starts, a message when the ZIP is ready, and a running count every 100,000
filers.

## One-step replay follow-up for other commands

Use the complete offline replay pattern for Prices and other command groups
with reprocess subcommands. One default command should restore the group's
data from all its caches. Keep the existing targeted subcommands and filters
available for granular replays.

Each follow-up requires explicit permission to start and approval of that
command's proposed replay behavior.
