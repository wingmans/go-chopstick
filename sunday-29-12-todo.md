# Ownership catch-up and review

Run the blocks individually from the repo root. Start history manually.
While it runs, work through the architecture and documentation checks.
Leave older backfills, rebuilds and database resets out of this run.

## 1. Prepare the two-quarter run (12c)

- [ ] Use the existing installation and the same data directory throughout.
      These examples assume `./data`. Check for existing workers first.
      Allow 12–15 GB free and roughly 7–10 hours for the full backlog.
      Keep the machine awake and connected.

```sh
df -h ./data
ps -axo pid,command | grep -E '[c]hop .*run|[c]hop ownership resume'
make gateway-status
make nats-status
```

- [ ] Build current binaries before starting fresh workers. Start only
      missing services. Leave a healthy shared gateway running.

```sh
make build
make gateway-start
make nats-start
./bin/chop doctor
./bin/chop doctor repair --dry-run
```

Only apply the repair if the preview shows expected missing resources,
such as the history consumer after upgrading. Review unexpected missing
databases or incompatible resources before continuing.

```sh
./bin/chop doctor repair
./bin/chop doctor
```

## 2. Run in the background

- [ ] Create a log directory for this run. Save the printed path. In a
      new terminal, set `run_dir` to that path to resume monitoring.

```sh
mkdir -p ./data/logs
run_dir=$(mktemp -d "$PWD/data/logs/ownership.XXXXXXXX")
printf '%s\n' "$run_dir"
./bin/chop ownership status --verbose | tee "$run_dir/before.txt"
```

- [ ] Start only missing workers. Processing drains cached work. Ingest
      handles Atom, scheduled index catch-up and history selection.

```sh
nohup ./bin/chop process run </dev/null >"$run_dir/process.log" 2>&1 &
echo $! >"$run_dir/process.pid"
nohup ./bin/chop ingest run </dev/null >"$run_dir/ingest.log" 2>&1 &
echo $! >"$run_dir/ingest.pid"
```

- [ ] Verify startup. Wait for the initial index scan and transfer from
      `edgar-download-v2` to `edgar-ownership-history-v1` to settle.
      Check the logs for startup errors. An early empty queue can mislead.

```sh
tail -n 20 "$run_dir"/*.log
./bin/chop status
./bin/chop ownership status --verbose
```

- [ ] When ready, start **one** finite history job. This is the manual
      download step. Reuse this block to continue after a pause, once
      the previous job has exited. Append to the same log.

```sh
nohup ./bin/chop ownership resume </dev/null >>"$run_dir/history.log" 2>&1 &
echo $! >"$run_dir/history.pid"
```

- [ ] Monitor progress. Ctrl+C stops the log viewer. The jobs continue.

```sh
./bin/chop status
./bin/chop ownership status --verbose
tail -f "$run_dir"/*.log
```

To pause history alone, inspect the saved PID and command first.

```sh
ps -p "$(cat "$run_dir/history.pid")" -o pid,command
```

Only signal the matching live `chop ownership resume` process.

```sh
kill -TERM "$(cat "$run_dir/history.pid")"
```

## 3. Reconcile and validate (12d, 13a, 13b and 14a.1)

- [ ] Confirm the history queue drained and processing caught up. Keep
      ingest running for status and failure lists. Check pending and
      in-flight work even when the history command exited successfully.

```sh
./bin/chop status | tee "$run_dir/queues.txt"
./bin/chop ownership status --verbose | tee "$run_dir/after.txt"
diff -u "$run_dir/before.txt" "$run_dir/after.txt"
./bin/chop failures list --stage download --limit 100
./bin/chop failures list --stage ownership --limit 100
du -sh ./data/cache/filings ./data/ownership.db
```

- [ ] Follow the [acquisition checks][checks].
      Reconcile missing, cached, failed and processed accessions by family.
      Separate later publications. Preserve the June 30 baseline across
      the January 1 UTC window change.
- [ ] Run the investor fixtures and read-only local sample checks. Review
      Pershing, Berkshire and Duquesne against their actual filings.
      Recheck suspected unit errors, amendments and split adjustments.

```sh
go test -mod=readonly -count=1 ./internal/web/site \
  -run '^Test(Pershing|Berkshire|Duquesne)InvestorReport$'
CHOP_OWNERSHIP_SAMPLE="$PWD/data" go test -mod=readonly -count=1 -v \
  ./internal/edgar/ownership/store \
  -run '^Test(CompanyOwnership|SharesOutstanding)Sample$'
./bin/chop ownership holders --cik 320193 --quarter 2026-06-30
./bin/chop ownership holders --cik 1652044 --quarter 2026-09-30 --verbose
./bin/chop register map-ownership
```

- [ ] Repeat the [13b audit](ownership-plan.md) against the December 18
      issuer set. The sample tests alone do not reproduce the
      [security-level baseline](docs/ownership-13b.csv). Compare dated
      links, current and stale managers, exact counts, estimates and
      withheld percentages by CIK and CUSIP. Assess earlier Schedule
      evidence for June separately before choosing more downloads.

## 4. Recheck the architecture of recent changes

- [ ] Read [AGENTS.md](AGENTS.md), the [architecture](docs/architecture.md),
      [CLI rules](docs/cli-rules.md) and
      [database conventions](docs/database-conventions.md).
      Record each finding with a file, impact and smallest fix.
- [ ] Recheck CLI audit F12 and F15 in `cmd/chop/holders.go` and
      `cmd/chop/workers.go`. Trace report assembly, web dependencies,
      history queue selection, attempt limits, cancellation and errors.
- [ ] Trace ingest through the gateway, durable queues, retained files
      and processing. Verify accession deduplication and acknowledgement
      after commit. Confirm a paused history job leaves daily ingest live.
- [ ] Review corporate action decisions in the web handler against the
      ownership store. Check that shared rules stay reusable, web reads
      remain read-only and unavailable evidence produces clear warnings.
- [ ] Check SQL ownership, generated queries, v1 schemas and dependency
      changes. Separate existing lint findings from new regressions.

```sh
git log -15 --oneline
make test
make lint
git status --short
git diff --check
```

## 5. Clean up documentation

- [ ] Use the [documentation audit](documentation-audit-plan.md) to
      consolidate maintained guides under `docs/` and track work in
      [TODO.md](TODO.md).
      Preserve the acceptance cases, audit CSVs and filing evidence.
- [ ] Replace references to the removed `step7-followup.md` with the
      [history instructions](docs/ownership-scope.md#resume-queued-history).
      Fix the archived ownership plan link in `TODO.md`.
- [ ] Align the [cheat sheet](cheat-sheet.md), operator guide and ownership
      plan on background jobs, manual history and daily reconciliation.
      Mark completed work and distinguish sample results from full coverage.
- [ ] Correct the unsent status in the [Duquesne notes][duquesne]
      and ownership plan. The inquiry was sent. Retain the original draft
      and evidence separately from any subsequent SEC response.
- [ ] Verify links and examples, wrap Markdown prose at 80 columns and
      inspect the diff before retiring duplicate notes.

[checks]: docs/ownership-scope.md#first-acquisition-checks
[duquesne]: docs/duquesne-13f/README.md
