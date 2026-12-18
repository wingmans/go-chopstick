#!/usr/bin/env bash
set -euo pipefail

fail() {
  printf '%s\n' "$*" >&2
  exit 1
}

usage() {
  printf 'Usage: bash %s [--noop | --confirm]\n' "${0##*/}"
}

noop=false
confirm=false
for arg in "$@"; do
  case "$arg" in
    --noop)
      noop=true
      ;;
    --confirm)
      confirm=true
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

"$noop" || "$confirm" || {
  usage >&2
  exit 2
}

root_dir="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd -P)"
cd "$root_dir"
data_dir="${CHOP_DATA_DIR:-${CHOPSTICK_DATA_DIR:-data}}"
[[ "$data_dir" = /* ]] || data_dir="$root_dir/${data_dir#./}"
[[ ! -e "$data_dir" && ! -L "$data_dir" || -d "$data_dir" ]] ||
  fail "Data directory is unavailable: $data_dir"
[[ ! -d "$data_dir" ]] || data_dir="$(cd "$data_dir" && pwd -P)"

case "$root_dir/" in
  "$data_dir/"*)
    fail "Refusing to reset unsafe data directory: $data_dir"
    ;;
esac
[[ "$data_dir" != / ]] || fail "Refusing to reset the filesystem root."

export CHOP_DATA_DIR="$data_dir"
log_file="$data_dir/logs/reset-dev.log"
nats_pid_file="$data_dir/nats/nats.pid"

databases=("$data_dir"/{polling,analysis,ownership,register,market,forex}.db{,-wal,-shm,-journal})
index_state=("$data_dir"/cache/indexes/{master.tsv,import-state.json})
derived_dirs=("$data_dir"/{parsed,validation,tmp})

preview_reset() {
  local removal=remove path
  "$noop" && removal='would remove'

  printf '  Stop chop-web and the ingest and processing workers using this data directory\n'
  printf '  make nats-stop\n'
  printf '  make nats-reset\n'
  for path in "$data_dir"/nats/{store,nats.pid,nats.log}; do
    printf '    %s %q\n' "$removal" "$path"
  done
  for path in "${databases[@]}" "${index_state[@]}" "${derived_dirs[@]}"; do
    printf '  %s %q\n' "$removal" "$path"
  done
}

open_file_pids() {
  local path open_pids pid status=0
  local files=()
  local paths=("$data_dir"/{chop-ingest,chop-process}.lock)
  case "${1:-}" in
    workers) shift ;;
    *) paths+=("${databases[@]}" "$data_dir/chop-web.lock") ;;
  esac
  for path in "${paths[@]}"; do
    [[ ! -e "$path" ]] || files+=("$path")
  done
  [[ ${files[0]+present} ]] || return 0

  # lsof can return 1 when some paths have no matches, even with PIDs on stdout.
  open_pids="$(lsof -t "$@" -- "${files[@]}" 2>&1)" || status=$?
  (( status <= 1 )) || fail "lsof failed with status $status: $open_pids"
  [[ -n "$open_pids" ]] || return 0
  while IFS= read -r pid; do
    [[ "$pid" =~ ^[1-9][0-9]*$ ]] || fail "Could not check open Chopstick files: $open_pids"
  done <<<"$open_pids"
  printf '%s\n' "$open_pids"
}

stop_chopstick_services() {
  local open_pids pid executable matching_pid deadline
  local stopping=()
  open_pids="$(open_file_pids)"
  while IFS= read -r pid; do
    [[ -n "$pid" ]] || continue
    executable="$(ps -ww -p "$pid" -o comm=)" || continue

    case "${executable##*/}" in
      chop|chop-web|chop-ingest|chop-process)
        # A finite chop command can have the same databases open as a worker.
        case "${executable##*/}" in
          chop) matching_pid="$(open_file_pids workers -a -p "$pid")" ;;
          *) matching_pid="$(open_file_pids -a -p "$pid")" ;;
        esac
        [[ "$matching_pid" == "$pid" ]] || continue
        printf 'Stopping %s (PID %s)\n' "${executable##*/}" "$pid"
        kill -TERM "$pid" || {
          kill -0 "$pid" 2>/dev/null && fail "Could not stop PID $pid."
          continue
        }
        stopping+=("$pid")
        ;;
    esac
  done <<<"$open_pids"

  [[ ${stopping[0]+present} ]] || return 0
  deadline=$((SECONDS + 30))
  for pid in "${stopping[@]}"; do
    while kill -0 "$pid" 2>/dev/null; do
      (( SECONDS < deadline )) || fail "Chopstick PID $pid did not stop within 30 seconds."
      sleep 1
    done
  done
}

check_open_files() {
  local open_pids
  open_pids="$(open_file_pids)"
  [[ -z "$open_pids" ]] ||
    fail "Chopstick files are still open by PID(s): $open_pids"
}

stop_nats() {
  local pid= pid_command expected deadline
  test ! -L "$nats_pid_file" || fail "Refusing to read a symlinked NATS PID file."

  [[ ! -f "$nats_pid_file" ]] || {
    pid="$(<"$nats_pid_file")"
    [[ "$pid" =~ ^[1-9][0-9]*$ ]] || fail "Invalid NATS PID in $nats_pid_file"
  }
  [[ -z "$pid" ]] || ! kill -0 "$pid" 2>/dev/null || {
    pid_command="$(ps -ww -p "$pid" -o args=)"
    expected="$root_dir/.tools/bin/nats-server -js -sd $data_dir/nats/store -p 4222 -m 8222"
    [[ "$pid_command" == "$expected" ]] ||
      fail "PID $pid does not match this data directory's NATS command. Check $nats_pid_file."
  }

  make nats-stop
  deadline=$((SECONDS + 30))
  while [[ -n "$pid" ]] && kill -0 "$pid" 2>/dev/null; do
    (( SECONDS < deadline )) || fail "NATS PID $pid is still running."
    sleep 1
  done
  ! lsof -nP -iTCP:4222 -sTCP:LISTEN -t >/dev/null ||
    fail "A NATS listener is still using port 4222."
}

reset_data() {
  printf 'Resetting derived data in %s\n' "$data_dir"
  printf 'Reset log: %s\n' "$log_file"
  preview_reset
  stop_chopstick_services
  check_open_files
  stop_nats
  check_open_files
  make nats-reset
  rm -f -- "${databases[@]}" "${index_state[@]}"
  rm -rf -- "${derived_dirs[@]}"
  printf 'Reset complete. Retained inputs are available for setup.\n'
}

for path in "$data_dir"/{cache,cache/indexes,nats}; do
  [[ ! -L "$path" ]] || fail "Refusing to reset through a symlink: $path"
done

"$noop" && {
  printf 'Data directory: %s\n' "$data_dir"
  printf 'Reset log: %s\n' "$log_file"
  preview_reset
  exit 0
}

[[ -d "$data_dir" ]] || {
  printf 'No data directory to reset: %s\n' "$data_dir"
  exit 0
}

command -v lsof >/dev/null || fail "lsof is required to check for open Chopstick files."
mkdir -p "$(dirname "$log_file")"
reset_data 2>&1 | tee -a "$log_file"
