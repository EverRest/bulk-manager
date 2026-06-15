#!/usr/bin/env bash
set -euo pipefail

ROOT="$(cd "$(dirname "${BASH_SOURCE[0]}")/../.." && pwd)"
cd "$ROOT"

step() {
	echo ""
	echo "pre-commit: $1"
}

step "gofmt / gofumpt (fmt-check)"
bash scripts/lint.sh fmt-check

step "go vet"
bash scripts/lint.sh vet

step "golangci-lint"
bash scripts/lint.sh lint

step "unit tests"
go test ./...

if [[ "${SKIP_COVERAGE_CHECK:-}" == "1" ]]; then
	echo ""
	echo "pre-commit: coverage check skipped (SKIP_COVERAGE_CHECK=1)"
else
	min="${PRE_COMMIT_COVERAGE_MIN:-}"
	if [[ -z "$min" && -f .coverage-min ]]; then
		min="$(tr -d '[:space:]' < .coverage-min)"
	fi
	min="${min:-32}"
	step "coverage check (minimum ${min}%, raise via .coverage-min)"
	COVERAGE_MIN="$min" bash scripts/test/coverage.sh --check-only
fi

echo ""
echo "pre-commit: OK"
