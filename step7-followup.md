# Step 7 follow-up — ownership acquisition paused

On December 21, 2026 at 00:20 São Paulo time, both workers stopped
gracefully. The raw cache, processed reports and pending queue were
retained. Resume manually from a terminal when ready.

**Step 7a is implemented.** Starting ingest resumes Atom and scheduled
index reconciliation. Historical ownership downloads stay paused until
you run the separate command below.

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

## Options considered at the pause

1. **Resume manually later.** Continue the existing queue in terminal
   sessions whenever convenient.
2. **Separate historical acquisition from daily ingest.** Allow Atom and
   daily discovery to run while historical downloads remain paused.
3. **Restrict acquisition.** Add a way to select individual managers or
   institutional filings only for the pending work.
4. **Postpone acquisition.** Use the existing sample to develop reports
   and security mapping.

We chose options 2 and 4. Use the sample while bulk downloads are paused.

## Step 7a — independent terminal controls

On a checkout upgraded from step 7, build the binaries and provision the
new durable consumer once with NATS running. Keep the existing stream.

```sh
make build
./bin/chop doctor repair
```

Use separate terminals from the repository root. The workers need local
NATS, and downloads need the outbound gateway.

**Terminal 1 — live acquisition**

```sh
./bin/chop ingest run
```

**Terminal 2 — processing**

```sh
./bin/chop process run
```

**Terminal 3 — monitoring and optional history**

```sh
./bin/chop status
./bin/chop ownership status --verbose
```

On first startup, let ingest transfer previously selected batch ownership
messages from `edgar-download-v2` to `edgar-ownership-history-v1`.
This preserves the backlog without fetching those submissions. Earlier
batch messages lack a scheduled discovery marker, so this includes
pending daily index matches from before the upgrade.

Only when ready to download history, run the following command.

```sh
./bin/chop ownership resume
```

Press `Ctrl+C` in terminal 3 to pause history alone. Run the same command
to continue. It exits when the history queue drains. Processing can still
be running. The live workers remain independent.

Once processing catches up, repeat the
[first acquisition checks](docs/ownership-scope.md#first-acquisition-checks)
before loading older history.
