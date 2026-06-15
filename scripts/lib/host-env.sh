#!/usr/bin/env bash
# Load .env (Docker Compose service hostnames) and remap them to localhost for
# processes running on the host machine (go run, go test, coverage, etc.).

_host_env_root="$(cd "$(dirname "${BASH_SOURCE[0]}")/../.." && pwd)"

if [[ -f "$_host_env_root/.env" ]]; then
	set -a
	# shellcheck disable=SC1091
	source "$_host_env_root/.env"
	set +a
elif [[ -f "$_host_env_root/.env.example" ]]; then
	set -a
	# shellcheck disable=SC1091
	source "$_host_env_root/.env.example"
	set +a
fi

_map_compose_host() {
	local var="$1"
	local service="$2"
	local val="${!var:-$service}"
	case "$val" in
	mysql | redis | rabbitmq | mock-wfa)
		val="127.0.0.1"
		;;
	esac
	export "$var=$val"
}

_map_compose_host DB_HOST mysql
_map_compose_host REDIS_HOST redis
_map_compose_host RABBITMQ_HOST rabbitmq

export DB_PORT="${MYSQL_PUBLISH_PORT:-${DB_PORT:-3306}}"
export REDIS_PORT="${REDIS_PUBLISH_PORT:-${REDIS_PORT:-6379}}"
export RABBITMQ_PORT="${RABBITMQ_PUBLISH_PORT:-${RABBITMQ_PORT:-5672}}"

export DB_DATABASE="${DB_DATABASE:-bulk}"
export DB_USERNAME="${DB_USERNAME:-bulk}"
export DB_PASSWORD="${DB_PASSWORD:-bulk}"
export RABBITMQ_USER="${RABBITMQ_USER:-bulk}"
export RABBITMQ_PASSWORD="${RABBITMQ_PASSWORD:-bulk}"
export RABBITMQ_VHOST="${RABBITMQ_VHOST:-/}"

if [[ "${SERVICE_WFA_URL:-}" == *mock-wfa* ]]; then
	export SERVICE_WFA_URL="http://127.0.0.1:${MOCK_WFA_PUBLISH_PORT:-8090}"
fi

unset _host_env_root _map_compose_host
