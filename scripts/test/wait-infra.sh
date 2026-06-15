#!/usr/bin/env bash
set -euo pipefail

SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
# shellcheck disable=SC1091
source "${SCRIPT_DIR}/common.sh"

require_cmd docker

bold "Waiting for docker compose infra healthchecks ..."

services=(mysql redis rabbitmq)
attempts=60

for ((i = 1; i <= attempts; i++)); do
  all_ok=1
  for svc in "${services[@]}"; do
    cid="mbm-${svc}"
    if ! docker inspect "$cid" >/dev/null 2>&1; then
      all_ok=0
      break
    fi
    running="$(docker inspect --format='{{.State.Running}}' "$cid" 2>/dev/null || echo false)"
    if [[ "$running" != "true" ]]; then
      all_ok=0
      break
    fi
    health="$(docker inspect --format='{{if .State.Health}}{{.State.Health.Status}}{{else}}none{{end}}' "$cid" 2>/dev/null || echo missing)"
    if [[ "$health" != "healthy" && "$health" != "none" ]]; then
      all_ok=0
      break
    fi
  done

  if ((all_ok == 1)); then
    green "Infra is healthy"
    exit 0
  fi
  sleep 2
done

red "Infra did not become healthy in $((attempts * 2))s"
docker compose ps
exit 1
