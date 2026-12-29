# IPO and spin-off candidate storage

Local snapshot on 2026-12-16. Downloading the missing raw submissions would
add about **6.1 GB** for the 90-day window or **6.4 GB** for the entire
local News catalog. The full estimate includes the 90-day window.

## Candidate coverage

News identifies [IPO and spin-off candidates](../../docs/news.md) by form.
Ingest discovers all six forms and downloads them on demand. A candidate
filing alone does not establish an IPO or spin-off date.

| Form | News catalog | Cached in News | Missing | Calendar processed |
| --- | ---: | ---: | ---: | ---: |
| S-1 | 161 | 6 | 155 | 0 |
| S-1/A | 219 | 0 | 219 | 0 |
| F-1 | 60 | 0 | 60 | 0 |
| F-1/A | 81 | 0 | 81 | 0 |
| 10-12B | 1 | 0 | 1 | 0 |
| 10-12B/A | 8 | 1 | 7 | 2 |
| **Total** | **530** | **7** | **523** | **2** |

Cached counts match News accessions in `polling.db` to raw files under
`data/cache/filings/`. Calendar counts come from `register.db`. Both
`10-12B/A` extractions required review. One was filed on 2026-09-15,
before the earliest candidate in the local News catalog.

## Additional raw storage

The 90-day window covers 2026-09-18 through 2026-12-16 inclusive. Both
estimates count only missing files for accessions in the local catalog.

| Form | 90 days | Est. MB | Full catalog | Est. MB |
| --- | ---: | ---: | ---: | ---: |
| S-1 | 153 | 2,032 | 155 | 2,048 |
| S-1/A | 209 | 2,791 | 219 | 2,900 |
| F-1 | 58 | 545 | 60 | 582 |
| F-1/A | 71 | 625 | 81 | 718 |
| 10-12B | 1 | 7 | 1 | 7 |
| 10-12B/A | 6 | 114 | 7 | 117 |
| **Total** | **498** | **6,115** | **523** | **6,372** |

The local SEC submissions snapshot from 2026-12-09 supplied sizes for 512
of the 523 missing files. For the remaining four S-1, six S-1/A and one F-1
filings, the estimate uses the mean size for the same form in each window.
MB and GB are decimal. Totals use unrounded sizes. Future filings and
derived files are excluded.

## Disk usage on December 16, 2026

`du` reported **80.27 GiB** under `data/` before any additional downloads.
The sizes below are allocated disk space in binary units.

| Top-level entry | Disk usage |
| --- | ---: |
| `cache/` | 58.22 GiB |
| `parsed/` | 19.86 GiB |
| Files directly in `data/` | 1.57 GiB |
| `market/` | 580.5 MiB |
| `logs/` | 25.5 MiB |
| `tmp/` | 22.8 MiB |
| `nats/` | 8.9 MiB |
| `logos/` | 5.4 MiB |
| `run/` | 408 KiB |
| `sets/` | 68 KiB |
