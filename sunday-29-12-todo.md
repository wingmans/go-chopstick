# Ownership catch-up

Run from the repo root. Skip anything already running. Keep the terminal
tabs open and the computer awake. Allow about 7–10 hours and 12–15 GB free.

## Start the workers

**Tab 1 — ingest**

```sh
make gateway-start
make nats-start
./bin/chop ingest run --from-date 2026-06-30
```

**Tab 2 — processing**

```sh
./bin/chop process run
```

## Download the queued history (12c)

**Tab 3** — check that ingest has finished queuing the backlog.

```sh
./bin/chop status
```

Start the download when ready.

```sh
./bin/chop ownership resume
```

Press Ctrl+C in tab 3 to pause. Run the same command to continue.
It exits when downloads finish. Leave tabs 1 and 2 running.

## Check progress (12d)

Use another tab during the download or reuse tab 3 afterwards.

```sh
./bin/chop status
./bin/chop ownership status --from-date 2026-06-30 --verbose
```

Wait for processing to catch up. If failures remain, check them with

```sh
./bin/chop failures list --stage download
./bin/chop failures list --stage ownership
```

## While it runs

- [ ] Review recent ownership changes against the
      [architecture](docs/architecture.md) and [CLI rules](docs/cli-rules.md).
      Check holder reports, history downloads and corporate action logic.
- [ ] Clean up duplicate guides, broken links to `step7-followup.md` and
      the old ownership plan link in `TODO.md`.
- [x] Record in the Duquesne notes and ownership plan that the SEC
      inquiry was sent.

## After processing

- [x] 13a — Verify Pershing, Berkshire and Duquesne against their filings.
- [x] 13b — Compare [June and September coverage](docs/ownership-13b-post.csv)
      with the [offline baseline](docs/ownership-13b.csv).
- [x] 14a.1 — Recheck suspected 1,000× value errors and amendments.
      See the [valuation audit](docs/ownership-14a1.csv).
- [x] 14c — Verify both cached [Handelsbanken filings][handelsbanken]
      without creating positions or inferring exits.

[handelsbanken]: ownership-plan.md#handelsbanken-parsing-errors
