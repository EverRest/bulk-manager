#!/usr/bin/env bash
set -euo pipefail

ROOT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")/../.." && pwd)"
cd "$ROOT_DIR"

if [[ -f "$ROOT_DIR/.env" ]]; then
	set -a
	# shellcheck disable=SC1091
	source "$ROOT_DIR/.env"
	set +a
fi

COVERAGE_DIR="${COVERAGE_DIR:-build/coverage}"
PROFILE="${COVERAGE_DIR}/coverage.out"
HTML="${COVERAGE_DIR}/coverage.html"
COBERTURA="${COVERAGE_DIR}/cobertura.xml"

WANT_COBERTURA=false
WANT_CHECK=false
CHECK_ONLY=false
for arg in "$@"; do
	case "$arg" in
	--cobertura) WANT_COBERTURA=true ;;
	--check) WANT_CHECK=true ;;
	--check-only) WANT_CHECK=true; CHECK_ONLY=true ;;
	esac
done

infra_healthy() {
	local port="${DB_PORT:-3306}"
	if command -v nc >/dev/null 2>&1 && nc -z 127.0.0.1 "$port" 2>/dev/null; then
		return 0
	fi
	if command -v docker >/dev/null 2>&1; then
		if docker compose --profile infra ps --status running 2>/dev/null | grep -qE 'mysql|rabbitmq|redis'; then
			if command -v nc >/dev/null 2>&1 && nc -z 127.0.0.1 "$port" 2>/dev/null; then
				return 0
			fi
		fi
	fi
	return 1
}

if [[ "$CHECK_ONLY" == true ]]; then
	mkdir -p "$COVERAGE_DIR"
else
	echo "Removing previous coverage output: ${COVERAGE_DIR}"
	rm -rf "$COVERAGE_DIR"
	mkdir -p "$COVERAGE_DIR"
fi

PACKAGES=()
while IFS= read -r pkg; do
	PACKAGES+=("$pkg")
done < <(go list ./internal/... ./pkg/...)

# shellcheck disable=SC1091
source "$ROOT_DIR/scripts/lib/host-env.sh"

TEST_TAGS=()
if infra_healthy; then
	echo "Docker infra healthy — including integration tests (-tags=integration)"
	TEST_TAGS=(-tags=integration)
else
	echo "Docker infra not available — skipping integration tests"
fi

echo "Running tests with coverage..."
go test "${TEST_TAGS[@]}" "${PACKAGES[@]}" \
	-count=1 \
	-covermode=atomic \
	-coverprofile="$PROFILE"

echo ""
echo "Coverage by function:"
if [[ "$CHECK_ONLY" == true ]]; then
	go tool cover -func="$PROFILE" | awk '/^total:/ {print "Total coverage: " $3}'
	total="$(go tool cover -func="$PROFILE" | awk '/^total:/ {print $3}')"
else
	go tool cover -func="$PROFILE" | tee "${COVERAGE_DIR}/coverage.txt"
	total="$(go tool cover -func="$PROFILE" | awk '/^total:/ {print $3}')"
	echo ""
	echo "Total coverage: ${total}"
	echo ""
	echo "Writing HTML report: ${HTML}"
	go tool cover -html="$PROFILE" -o "$HTML"
fi

if [[ "$WANT_COBERTURA" == true ]]; then
	GOCOVER_COBERTURA="${GOCOVER_COBERTURA:-$(go env GOPATH)/bin/gocover-cobertura}"
	if [[ ! -x "$GOCOVER_COBERTURA" ]]; then
		echo "Installing gocover-cobertura..."
		go install github.com/boumenot/gocover-cobertura@v1.3.0
		GOCOVER_COBERTURA="$(go env GOPATH)/bin/gocover-cobertura"
	fi
	echo "Writing Cobertura XML: ${COBERTURA}"
	"$GOCOVER_COBERTURA" < "$PROFILE" > "$COBERTURA"
fi

if [[ "$WANT_CHECK" == true ]] || [[ -n "${COVERAGE_MIN:-}" ]]; then
	min="${COVERAGE_MIN:-100}"
	total_num="${total%%%}"
	echo ""
	echo "Checking coverage threshold (minimum: ${min}%)..."
	if awk -v t="$total_num" -v min="$min" 'BEGIN { exit !(t + 0 >= min + 0) }'; then
		echo "Coverage OK: ${total} >= ${min}%"
	else
		echo "Coverage ${total} is below minimum ${min}%"
		if [[ "$CHECK_ONLY" != true ]]; then
			echo "See ${HTML} for uncovered lines."
		else
			echo "Run 'make coverage' for the HTML report."
		fi
		exit 1
	fi
fi

if [[ "$CHECK_ONLY" == true ]]; then
	exit 0
fi

echo ""
echo "Done."
echo "  open ${HTML}           # interactive report"
echo "  ${COBERTURA}           # CI / SonarQube / GitHub Actions (with --cobertura)"
