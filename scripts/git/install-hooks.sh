#!/usr/bin/env bash
set -euo pipefail

ROOT="$(cd "$(dirname "${BASH_SOURCE[0]}")/../.." && pwd)"
cd "$ROOT"

if ! git rev-parse --git-dir >/dev/null 2>&1; then
	echo "Not a git repository. Run 'git init' in the project root first."
	exit 1
fi

chmod +x .githooks/pre-commit scripts/git/pre-commit.sh

git config core.hooksPath .githooks

echo "Git hooks installed (core.hooksPath=.githooks)"
echo ""
echo "Pre-commit runs:"
echo "  1. gofmt / gofumpt (fmt-check)"
echo "  2. go vet"
echo "  3. golangci-lint"
echo "  4. go test ./..."
echo "  5. coverage check (minimum from .coverage-min, currently $(tr -d '[:space:]' < .coverage-min)%)"
echo ""
echo "Run manually:  make pre-commit"
echo "Skip once:     git commit --no-verify"
echo "Skip coverage: SKIP_COVERAGE_CHECK=1 git commit"
