#!/usr/bin/env bash
# Smoke performance load: creates parallel bulk jobs, publishes tmp messages, waits for finish.
set -euo pipefail

SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
# shellcheck disable=SC1091
source "${SCRIPT_DIR}/common.sh"

require_cmd go

bold "Performance load test against ${BASE_URL}"
echo "  LOAD_JOBS=${LOAD_JOBS:-2}  LOAD_ITEMS=${LOAD_ITEMS:-25}  LOAD_CHUNK_SIZE=${LOAD_CHUNK_SIZE:-1}"
echo "  LOAD_TIMEOUT=${LOAD_TIMEOUT:-180}s  LOAD_MIN_ITEMS_PER_SEC=${LOAD_MIN_ITEMS_PER_SEC:-0}"
echo ""

go run ./cmd/loadtest
