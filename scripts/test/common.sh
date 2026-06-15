#!/usr/bin/env bash
set -euo pipefail

ROOT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")/../.." && pwd)"
cd "$ROOT_DIR"

if [[ -f .env ]]; then
  set -a
  # shellcheck disable=SC1091
  source .env
  set +a
fi

API_PORT="${API_PUBLISH_PORT:-8012}"
BASE_URL="${BASE_URL:-http://127.0.0.1:${API_PORT}}"

red()   { printf '\033[31m%s\033[0m\n' "$*"; }
green() { printf '\033[32m%s\033[0m\n' "$*"; }
bold()  { printf '\033[1m%s\033[0m\n' "$*"; }

require_cmd() {
  command -v "$1" >/dev/null 2>&1 || {
    red "missing required command: $1"
    exit 1
  }
}

wait_for_api() {
  local attempts="${1:-60}"
  local i
  bold "Waiting for API at ${BASE_URL}/health/ ..."
  for ((i = 1; i <= attempts; i++)); do
    if curl -sf "${BASE_URL}/health/" >/dev/null; then
      green "API is ready"
      return 0
    fi
    sleep 1
  done
  red "API did not become ready in ${attempts}s"
  return 1
}

assert_status() {
  local name="$1"
  local expected="$2"
  local actual="$3"
  local body="$4"

  if [[ "$actual" == "$expected" ]]; then
    green "PASS ${name} (HTTP ${actual})"
    return 0
  fi

  red "FAIL ${name}: expected HTTP ${expected}, got ${actual}"
  if [[ -n "$body" ]]; then
    echo "$body" | head -c 2000
    echo
  fi
  return 1
}

curl_form() {
  local method="$1"
  local path="$2"
  local form_data="${3:-}"
  curl -sS -w "\n%{http_code}" -X "$method" "${BASE_URL}${path}" \
    -H "Content-Type: application/x-www-form-urlencoded" \
    --data-raw "$form_data"
}

run_request() {
  local name="$1"
  local method="$2"
  local path="$3"
  local expected="$4"
  local form_data="${5:-}"

  bold "→ ${name}"
  local response body status
  response="$(curl_form "$method" "$path" "$form_data")"
  status="$(echo "$response" | tail -n1)"
  body="$(echo "$response" | sed '$d')"

  assert_status "$name" "$expected" "$status" "$body"
}

run_request_get() {
  local name="$1"
  local path="$2"
  local expected="$3"

  bold "→ ${name}"
  local response body status
  response="$(curl -sS -w "\n%{http_code}" "${BASE_URL}${path}")"
  status="$(echo "$response" | tail -n1)"
  body="$(echo "$response" | sed '$d')"

  assert_status "$name" "$expected" "$status" "$body"
}
