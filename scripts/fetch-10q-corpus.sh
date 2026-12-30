#!/usr/bin/env bash
set -euo pipefail

cd "$(dirname "$0")/.."
export CHOP_10Q_CORPUS="${CHOP_10Q_CORPUS:-$PWD/golden/10q-2026}"
[[ "$CHOP_10Q_CORPUS" = /* ]] || CHOP_10Q_CORPUS="$PWD/$CHOP_10Q_CORPUS"
export CHOP_10Q_DOWNLOAD=1

exec go test -mod=readonly -count=1 -v -run '^TestGolden10Q2026ParsedCorpus$' \
  ./internal/edgar/filing/normalize
