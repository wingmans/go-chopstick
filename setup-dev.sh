#!/usr/bin/env bash
set -euo pipefail

fail() {
  printf '%s\n' "$*" >&2
  exit 1
}

usage() {
  printf 'Usage: bash %s [--noop]\n' "${0##*/}"
}

noop=false
for arg in "$@"; do
  case "$arg" in
    --noop)
      noop=true
      ;;
    -h|--help)
      usage
      exit 0
      ;;
    *)
      usage >&2
      exit 2
      ;;
  esac
done

root_dir="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd -P)"
cd "$root_dir"
data_dir="${CHOP_DATA_DIR:-${CHOPSTICK_DATA_DIR:-data}}"
[[ "$data_dir" = /* ]] || data_dir="$root_dir/${data_dir#./}"
[[ ! -e "$data_dir" && ! -L "$data_dir" || -d "$data_dir" ]] ||
  fail "Data directory is unavailable: $data_dir"
"$noop" || mkdir -p "$data_dir"
[[ ! -d "$data_dir" ]] || data_dir="$(cd "$data_dir" && pwd -P)"

export CHOP_DATA_DIR="$data_dir"
export CHOP_NATS_URL=nats://127.0.0.1:4222
export CHOP_EDGAR_SET=us-gaap
edgar_year="$(date -u +%Y)"
export CHOP_EDGAR_FROM_YEAR="$edgar_year"

log_dir="$data_dir/logs/setup-dev-$(date -u +%Y%m%dT%H%M%SZ)-$$"
web_pid_file="$log_dir/chop-web.pid"
edgar_limit=600
backfill=(env TZ=UTC ./bin/chop --verbose --log=debug backfill "--set=$CHOP_EDGAR_SET" "--from-year=$CHOP_EDGAR_FROM_YEAR")

print_command() {
  printf '  +'
  printf ' %q' "$@"
  printf '\n'
}

run() {
  print_command "$@"
  "$noop" || "$@"
}

check_open_files() {
  local path open_pids
  local files=()
  for path in "$data_dir"/{chop-ingest.lock,chop-process.lock,polling.db,analysis.db,ownership.db}; do
    [[ ! -e "$path" ]] || files+=("$path")
  done
  [[ ${files[0]+present} ]] || return 0

  open_pids="$(lsof -t -- "${files[@]}" 2>&1)" || {
    [[ -z "$open_pids" ]] || fail "Could not verify closed Chopstick files: $open_pids"
  }
  [[ -z "$open_pids" ]] ||
    fail "Stop existing Chopstick services before replay. Open files held by PID(s): $open_pids"
}

wait_for_listener() {
  local pid="$1"
  local deadline=$((SECONDS + 15))
  shift

  until lsof -nP -a -p "$pid" "$@" -sTCP:LISTEN -t >/dev/null 2>&1; do
    kill -0 "$pid" 2>/dev/null || return 1
    (( SECONDS < deadline )) || return 1
    sleep 1
  done
}

check_local_nats() {
  local pid_file="$data_dir/nats/nats.pid"
  local pid
  [[ -f "$pid_file" ]] || fail "No project-local NATS PID file at $pid_file"
  pid="$(<"$pid_file")"
  [[ "$pid" =~ ^[1-9][0-9]*$ ]] || fail "Invalid NATS PID in $pid_file"
  wait_for_listener "$pid" -iTCP:4222 ||
    fail "Project-local NATS did not open port 4222. See $data_dir/nats/nats.log"
}

stop_replay() {
  local pid="$1"
  local deadline=$((SECONDS + 10))
  kill -TERM "$pid" 2>/dev/null || true
  while kill -0 "$pid" 2>/dev/null && (( SECONDS < deadline )); do
    sleep 1
  done
  kill -KILL "$pid" 2>/dev/null || true
  wait "$pid" 2>/dev/null || true
}

cancel_replay() {
  stop_replay "$1"
  exit "$2"
}

replay_edgar() {
  local pid deadline
  print_command "${backfill[@]}"
  printf 'EDGAR replay limit: %s seconds\n' "$edgar_limit"
  "$noop" && {
    printf '  On incomplete replay, restore master.tsv from retained quarterly TSVs if needed.\n'
    return 0
  }

  "${backfill[@]}" &
  pid=$!
  trap 'cancel_replay "$pid" 130' INT
  trap 'cancel_replay "$pid" 143' TERM
  deadline=$((SECONDS + edgar_limit))
  while kill -0 "$pid" 2>/dev/null && (( SECONDS < deadline )); do
    sleep 1
  done

  replay_result=incomplete
  kill -0 "$pid" 2>/dev/null && {
    stop_replay "$pid"
    trap - INT TERM
    printf 'Warning: EDGAR replay reached its time limit. Workers will continue from available data.\n'
    return 0
  }
  wait "$pid" && replay_result=complete
  trap - INT TERM
  [[ "$replay_result" == complete ]] ||
    printf 'Warning: EDGAR replay ended early. Workers will continue from available data.\n'
}

restore_cached_master() {
  local LC_ALL=C
  local index_dir="$data_dir/cache/indexes"
  local temporary
  local quarters=("$index_dir"/quarterly/*-QTR*.tsv)
  [[ ! -s "$index_dir/master.tsv" ]] || return 0
  [[ -f "${quarters[0]}" ]] || {
    printf 'Warning: No retained quarterly TSVs to reconstruct the master index.\n'
    return 0
  }

  temporary="$(mktemp "$index_dir/.master-XXXXXX")"
  cat "${quarters[@]}" >"$temporary" && mv -f -- "$temporary" "$index_dir/master.tsv" || {
    rm -f -- "$temporary"
    fail "Could not reconstruct the master index."
  }
  printf 'Restored the master index from %d cached quarterly TSVs.\n' "${#quarters[@]}"
}

build_web_command() {
  local setting value
  printf -v web_command 'set -e\ncd %q\nexport CHOP_DATA_DIR=%q\nexport CHOP_EDGAR_SET=%q\n' \
    "$root_dir" "$data_dir" "$CHOP_EDGAR_SET"
  for setting in CHOP_INGEST_COMMAND_ADDRESS CHOP_WEB_ADDRESS CHOP_COMMAND_ADDRESS EDGAR_HTTP_ADDRESS EDGAR_FILINGS_ADDRESS EDGAR_NEWS_ADDRESS; do
    value="$(printenv "$setting")" && {
      printf -v web_command '%s\nexport %s=%q' "$web_command" "$setting" "$value"
      continue
    }
    printf -v web_command '%s\nunset %s' "$web_command" "$setting"
  done
  printf -v web_command '%s\nprintf "%%s\\n" "$$" >%q\nexec ./bin/chop-web --verbose > >(tee -ia %q) 2>&1' \
    "$web_command" "$web_pid_file" "$log_dir/chop-web.log"
}

open_web_ghostty() {
  /usr/bin/open -na Ghostty.app --args -e /bin/bash -c "$web_command"
}

wait_for_web() {
  local pid deadline=$((SECONDS + 15))
  until [[ -s "$web_pid_file" ]]; do
    (( SECONDS < deadline )) || return 1
    sleep 1
  done
  pid="$(<"$web_pid_file")"
  [[ "$pid" =~ ^[1-9][0-9]*$ ]] || return 1
  wait_for_listener "$pid" -iTCP
}

start_workers() {
  local deadline
  nohup ./bin/chop process run --verbose </dev/null >"$log_dir/chop-process.log" 2>&1 &
  process_pid=$!
  nohup ./bin/chop ingest run --verbose </dev/null >"$log_dir/chop-ingest.log" 2>&1 &
  ingest_pid=$!
  printf 'Worker PIDs: processing %s, ingest %s\n' "$process_pid" "$ingest_pid"

  deadline=$((SECONDS + 15))
  until grep -Fq 'starting processing' "$log_dir/chop-process.log" 2>/dev/null; do
    kill -0 "$process_pid" 2>/dev/null || fail "Process startup failed. See $log_dir/chop-process.log"
    (( SECONDS < deadline )) || fail "Process startup timed out. See $log_dir/chop-process.log"
    sleep 1
  done
  wait_for_listener "$ingest_pid" -iTCP ||
    fail "Ingest startup failed. See $log_dir/chop-ingest.log"
}

start_services() {
  local process_pid ingest_pid
  printf '  + nohup ./bin/chop process run --verbose\n'
  printf '  + nohup ./bin/chop ingest run --verbose\n'
  "$noop" || start_workers
  run ./bin/chop --verbose status

  printf '  + Open a new Ghostty window for ./bin/chop-web --verbose\n'
  printf '  + Check the web listener\n'
  "$noop" && return 0
  build_web_command
  open_web_ghostty || {
    printf 'Could not open Ghostty. Run this command in a terminal:\n' >&2
    printf '  /bin/bash -c %q\n' "$web_command" >&2
    return 1
  }
  wait_for_web || fail "Web did not open a listener. Check the new Ghostty window and $log_dir/chop-web.log"
  kill -0 "$process_pid" "$ingest_pid" 2>/dev/null || fail "A worker exited. See $log_dir"
  printf 'Web is running in the new Ghostty window.\n'
}

setup_data() {
  printf 'Data directory: %s\n' "$data_dir"
  printf 'Logs: %s/{setup,chop-process,chop-ingest,chop-web}.log\n' "$log_dir"
  printf 'EDGAR: %s, filing year %s onward. Yahoo prices: sp500.\n' "$CHOP_EDGAR_SET" "$CHOP_EDGAR_FROM_YEAR"
  "$noop" || check_open_files

  run make build
  run make nats-start
  "$noop" || check_local_nats
  run ./bin/chop --verbose setup
  run ./bin/chop --verbose doctor "--set=$CHOP_EDGAR_SET"
  run ./bin/chop --verbose register reprocess
  run ./bin/chop --verbose prices reprocess --set=sp500
  run ./bin/chop --verbose forex reprocess
  replay_edgar
  "$noop" || {
    [[ "$replay_result" == complete ]] || restore_cached_master
    printf 'EDGAR replay: %s\n' "$replay_result"
  }
  run ./bin/chop --verbose register calendar reprocess \
    "--from=$CHOP_EDGAR_FROM_YEAR-01-01" "--set=$CHOP_EDGAR_SET" \
    --cik=0000217410 --cik=0002071668 --cik=0002058707 --cik=0002132873
  start_services
}

"$noop" && {
  setup_data
  exit 0
}

command -v lsof >/dev/null || fail "lsof is required to check local services."
[[ ! -L "$data_dir/nats" && ! -L "$data_dir/nats/store" && ! -L "$data_dir/nats/nats.pid" ]] ||
  fail "Refusing to start local NATS through a symlink."
mkdir -p "$log_dir"
setup_data 2>&1 | tee -a "$log_dir/setup.log"
