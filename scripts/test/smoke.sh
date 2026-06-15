#!/usr/bin/env bash
set -euo pipefail

SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
# shellcheck disable=SC1091
source "${SCRIPT_DIR}/common.sh"

require_cmd curl

failures=0
SMOKE_KEY="smoke-$(date +%s)"

run_or_fail() {
  if ! "$@"; then
    failures=$((failures + 1))
  fi
}

bold "Smoke tests against ${BASE_URL}"

run_or_fail run_request_get "GET /health/" "/health/" 200
run_or_fail run_request_get "GET /version" "/version" 200
run_or_fail run_request_get "GET /hostname" "/hostname" 200

run_or_fail run_request \
  "POST /v1/bulkProcesses validation (missing key)" \
  POST "/v1/bulkProcesses" \
  422 \
  "items=1&svc=wfa"

run_or_fail run_request \
  "POST /v1/bulkProcesses create" \
  POST "/v1/bulkProcesses" \
  200 \
  "key=${SMOKE_KEY}&items=1&svc=wfa"

run_or_fail run_request_get \
  "GET /v1/bulkProcesses/{key}" \
  "/v1/bulkProcesses/${SMOKE_KEY}" \
  200

run_or_fail run_request_get \
  "GET /v1/bulkProcesses not found" \
  "/v1/bulkProcesses/does-not-exist-${SMOKE_KEY}" \
  404

if ((failures > 0)); then
  red "${failures} smoke test(s) failed"
  exit 1
fi

green "All smoke tests passed"
