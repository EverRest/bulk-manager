#!/usr/bin/env bash
set -euo pipefail

ROOT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
cd "$ROOT_DIR"

GOLANGCI_LINT="${GOLANGCI_LINT:-$(go env GOPATH)/bin/golangci-lint}"
GOFUMPT="${GOFUMPT:-$(go env GOPATH)/bin/gofumpt}"

ensure_golangci_lint() {
  if [[ -x "$GOLANGCI_LINT" ]]; then
    return 0
  fi
  echo "Installing golangci-lint..."
  go install github.com/golangci/golangci-lint/cmd/golangci-lint@v1.61.0
  GOLANGCI_LINT="$(go env GOPATH)/bin/golangci-lint"
}

cmd="${1:-lint}"

case "$cmd" in
  lint)
    ensure_golangci_lint
    "$GOLANGCI_LINT" run ./...
    ;;
  fix)
    ensure_golangci_lint
    "$GOLANGCI_LINT" run --fix ./...
    ;;
  fmt-check)
    unformatted="$(gofmt -l .)"
    if [[ -n "$unformatted" ]]; then
      echo "gofmt needed on:"
      echo "$unformatted"
      exit 1
    fi
    if [[ -x "$GOFUMPT" ]] || command -v gofumpt >/dev/null 2>&1; then
      if [[ ! -x "$GOFUMPT" ]]; then
        GOFUMPT="$(command -v gofumpt)"
      fi
      unfumpt="$("$GOFUMPT" -l .)"
      if [[ -n "$unfumpt" ]]; then
        echo "gofumpt needed on:"
        echo "$unfumpt"
        exit 1
      fi
    fi
    ;;
  fmt)
    gofmt -w .
    if command -v gofumpt >/dev/null 2>&1 || [[ -x "$GOFUMPT" ]]; then
      if [[ ! -x "$GOFUMPT" ]]; then
        go install mvdan.cc/gofumpt@v0.7.0
        GOFUMPT="$(go env GOPATH)/bin/gofumpt"
      fi
      "$GOFUMPT" -w .
    fi
    ensure_golangci_lint
    "$GOLANGCI_LINT" run --fix ./...
    ;;
  vet)
    go vet ./...
    ;;
  vuln)
    if ! command -v govulncheck >/dev/null 2>&1; then
      go install golang.org/x/vuln/cmd/govulncheck@v1.1.3
    fi
    govulncheck ./...
    ;;
  *)
    echo "usage: $0 {lint|fix|fmt|fmt-check|vet|vuln}"
    exit 1
    ;;
esac
