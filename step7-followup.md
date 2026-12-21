# Step 7 follow-up — ownership acquisition paused

On December 21, 2026 at 00:20 São Paulo time, both workers stopped
gracefully. The raw cache, processed reports and pending queue were
retained. Resume manually from a terminal when ready.

**Starting ingest also resumes historical downloads.** Atom and daily
index reconciliation share that worker and paused with it.

## Progress at the pause

The two-quarter window started June 30, 2026. The latest indexed filing
date was December 18. Coverage was partial for all three filing families.

| Measure | At pause |
|---|---:|
| Indexed ownership filings | 111,263 |
| Filings cached | 17,639 |
| Filings processed | 15,380 |
| Raw storage | 564 MB |
| Outstanding parsing failures | 0 |
| Unresolved download failures | 68 |

The viewer stayed online. All eight acceptance filings opened, and the
following reports matched the expected Q2 to Q3 2026 movements.

- [Pershing Square](http://127.0.0.1:8083/ownership/investors/2026053)
- [Berkshire Hathaway](http://127.0.0.1:8083/ownership/investors/1067983)
- [Duquesne Family Office](http://127.0.0.1:8083/ownership/investors/1536411)

## Options

1. **Resume manually later.** Continue the existing queue in terminal
   sessions whenever convenient.
2. **Separate historical acquisition from daily ingest.** Allow Atom and
   daily discovery to run while historical downloads remain paused.
3. **Restrict acquisition.** Add a way to select individual managers or
   institutional filings only for the pending work.
4. **Postpone acquisition.** Use the existing sample to develop reports
   and security mapping.

**Combine options 2 and 4.** Keep the bulk download paused
and use the existing sample. Before step 8, separate historical ownership
downloads from daily ingest and make them an explicit, resumable CLI
operation. The current ingest command still runs both.

## Resume manually with the current implementation

From the repository root, rebuild the binaries to include the ownership
XML parser fix for Windows-1252 and US-ASCII filings.

```sh
make build
```

When ready to resume, use separate terminals. The workers need local
NATS, and downloads need the outbound gateway.

**Terminal 1 — acquisition**

```sh
./bin/chop ingest run
```

**Terminal 2 — processing**

```sh
./bin/chop process run
```

**Terminal 3 — monitoring**

```sh
./bin/chop status
./bin/chop ownership status --verbose
```

Use `Ctrl+C` in each worker terminal to pause again. Progress is retained.
The ownership status command can also inspect local coverage while ingest
is stopped. After the queue drains, repeat the
[first acquisition checks](docs/ownership-scope.md#first-acquisition-checks)
before loading older history.
