#!/usr/bin/env bash
set -euo pipefail

ROOT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")/../.." && pwd)"
cd "$ROOT_DIR"

if [[ ! -f .env ]]; then
	cp .env.example .env
fi

# shellcheck disable=SC1091
source "$ROOT_DIR/scripts/lib/host-env.sh"

export HTTP_ADDR="${HTTP_ADDR:-:8012}"

exec go run ./cmd/api
