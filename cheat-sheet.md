# Chopstick development reset

This resets all six SQLite stores and reuses the retained inputs. Replay EDGAR
for `us-gaap` from 2022, without a separate 13F backfill. Restore Yahoo prices
for `sp500`. When this guide was written, the cache held batches for 502 of
503 symbols. `HUBB` had no cached batch.

## 1. Build and remove the old databases

Build the binaries from the current checkout.

```zsh
cd /Users/paul/wingman/github.com/wingmans/chopstick && make build
```

Stop `chop-ingest`, `chop-process`, and `chop-web` with Ctrl-C in their
terminals. Web needs to close its read-only handles while the files are
replaced. It can serve during backfill.

```zsh
rm -f -- \
  data/{polling,analysis,ownership,register,market,forex}.db{,-wal,-shm,-journal}
```

Keep `data/cache/`, `data/market/yahoo/batches/`, and `data/sets/`. Use the
explicit file list because JetStream has its own `index.db` under `data/nats/`.
The EDGAR rebuild manages that stream.

## 2. Initialize each schema

```zsh
export CHOPSTICK_DATA_DIR="$PWD/data"

./bin/chop setup --polling
./bin/chop setup --analysis
./bin/chop setup --ownership
./bin/chop setup --register
./bin/chop setup --market
./bin/chop setup --forex
```

## 3. Replay the caches

Register, market, and forex replay offline.

```zsh
./bin/chop register reprocess
./bin/chop prices reprocess --set sp500
./bin/chop forex reprocess
```

One EDGAR command repopulates `polling.db`, `analysis.db`, and `ownership.db`.
It resets the EDGAR JetStream stream, recreates `analysis.db`, and reuses
retained indexes and raw filings. Cache misses can go to SEC. Keep ingest and
process stopped until the rebuild finishes.

```zsh
export EDGAR_NATS_URL=nats://127.0.0.1:4222
export CHOP_OUTBOUND_GATEWAY_URL=http://127.0.0.1:8090

make nats-start && make gateway-start && \
  ./bin/chop rebuild edgar --confirm --set us-gaap --from-year 2022
```

Run these after replay if you want current data. Register sync can download a
fresh SEC submissions ZIP, so skip it if the retained snapshot is enough.
Price sync fills missing coverage and updates the sync watermarks.

```zsh
./bin/chop register sync
./bin/chop prices sync --set sp500 --max-symbols 0
./bin/chop forex sync
```

## 4. Start the services

Run each command in its own terminal from the repository root.

```zsh
./bin/chop-process
```

```zsh
CHOP_OUTBOUND_GATEWAY_URL=http://127.0.0.1:8090 ./bin/chop-ingest
```

```zsh
./bin/chop-web
```

Web is at `http://127.0.0.1:8083/`. To browse during the EDGAR rebuild, start
web once the rebuild logs `starting backfill`. If the rebuild finishes with
unresolved failures, start both workers and review the failure list.

```zsh
./bin/chop failures list
```
