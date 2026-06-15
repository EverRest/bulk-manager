.PHONY: help env up up-app down logs ps build test test-unit test-smoke test-smoke-wait \
	wait-infra wait-api test-e2e test-e2e-ci test-integration test-load test-load-wait test-load-ci \
	scale-workers scale-workers-load \
	dev-api dev-worker dev-stack smoke clean-volumes docker-build pre-commit \
	coverage coverage-html coverage-cobertura coverage-open coverage-check coverage-clean \
	lint lint-fix fmt fmt-check vet vuln install-hooks openapi-json swagger-ui swagger-down

SHELL := /bin/bash
ROOT := $(CURDIR)
COVERAGE_DIR := build/coverage
COVERAGE_HTML := $(COVERAGE_DIR)/coverage.html
COVERAGE_MIN ?= 100

help:
	@echo "Infrastructure"
	@echo "  make env              Copy .env.example → .env (no overwrite)"
	@echo "  make up               Start mysql, redis, rabbitmq (profile infra)"
	@echo "  make up-app           Start infra + api + worker + mock-wfa (profile app)"
	@echo "  make down             Stop compose stack"
	@echo "  make ps               Show compose status"
	@echo "  make logs             Follow compose logs (app profile)"
	@echo "  make wait-infra       Wait until infra containers are healthy"
	@echo "  make wait-api         Wait until HTTP /health/ responds"
	@echo ""
	@echo "Build & unit tests"
	@echo "  make build            go build ./..."
	@echo "  make docker-build     docker build -t m-bulk-manager-go:local ."
	@echo "  make test             Alias for test-unit"
	@echo "  make test-unit        go test ./... (excludes e2e tag)"
	@echo "  make lint             golangci-lint (auto-installs if missing)"
	@echo "  make lint-fix         golangci-lint --fix"
	@echo "  make fmt              gofmt + gofumpt + lint --fix"
	@echo "  make fmt-check        Fail if gofmt/gofumpt would change files"
	@echo "  make vet              go vet ./..."
	@echo "  make vuln             govulncheck ./..."
	@echo "  make install-hooks    Enable .githooks/pre-commit (fmt, vet, lint, test, coverage)"
	@echo "  make pre-commit       Run the same checks as the git pre-commit hook"
	@echo ""
	@echo "API documentation (OpenAPI / Swagger / Postman)"
	@echo "  make swagger-ui       Docker Swagger UI on :8081 (profile docs)"
	@echo "  make openapi-json     Export api/openapi.json from openapi.yaml"
	@echo "  (running API)         http://localhost:8012/api/documentation"
	@echo "  Postman               api/postman/m-bulk-manager.postman_collection.json"
	@echo "  make test-e2e         Go E2E tests (build tag e2e)"
	@echo "  make test-e2e-ci      up-app + wait-api + test-e2e"
	@echo "  make scale-workers N=3 Scale worker replicas"
	@echo ""
	@echo "Coverage (unit tests on internal/ + pkg/)"
	@echo "  make coverage         Run tests, print summary, write build/coverage/coverage.html"
	@echo "  make coverage-cobertura  Same + Cobertura XML for CI/SonarQube/GitHub Actions"
	@echo "  make coverage-open    Open HTML report in browser (macOS)"
	@echo "  make coverage-check   Fail if coverage < COVERAGE_MIN (default 80)"
	@echo "  make coverage-clean   Remove build/coverage/"
	@echo ""
	@echo "HTTP smoke tests (curl, API must be running on BASE_URL)"
	@echo "  make test-smoke       curl health + bulk lifecycle cases"
	@echo "  make test-smoke-wait  wait-api, then test-smoke"
	@echo "  make smoke            Alias for test-smoke-wait"
	@echo "  make test-integration up-app → wait-api → smoke"
	@echo ""
	@echo "Performance load (Go loadtest, stack must be running)"
	@echo "  make test-load        parallel bulk jobs via API + RabbitMQ"
	@echo "  make test-load-wait   wait-api, then test-load"
	@echo "  make test-load-ci     up-app → wait-api → test-load"
	@echo "  make test-load-scale  up-app → scale-workers → test-load-wait (N=3 default)"
	@echo "  make perf             Alias for test-load-ci"
	@echo ""
	@echo "Run on host (infra via docker compose, app via go run)"
	@echo "  make dev-api          go run ./cmd/api with localhost DB/Redis/RabbitMQ"
	@echo "  make dev-worker       go run ./cmd/worker"
	@echo "  make dev-stack        up + dev-api (run worker in another terminal)"
	@echo ""
	@echo "Variables"
	@echo "  BASE_URL=http://127.0.0.1:8012   API base for smoke tests"
	@echo "  API_PUBLISH_PORT=8012            Used when BASE_URL is unset"
	@echo "  LOAD_JOBS=2                      Parallel bulk processes"
	@echo "  LOAD_ITEMS=25                    Messages per job"
	@echo "  LOAD_CHUNK_SIZE=1                Item mode (mock-wfa); chunk needs real consumer"
	@echo "  LOAD_TIMEOUT=180                 Max wait per run (seconds)"
	@echo "  LOAD_MIN_ITEMS_PER_SEC=0         Fail if throughput below threshold (0=off)"
	@echo "  MOCK_WFA_URL=http://127.0.0.1:8090  WireMock stats (optional)"
	@echo "  WORKER_KEY_CONCURRENCY=4         Parallel bulk keys per worker (default 4)"

env:
	@cp -n .env.example .env 2>/dev/null || true
	@test -f .env || cp .env.example .env

up: env
	docker compose --profile infra up -d

up-app: env
	docker compose --profile infra --profile app up -d --build

down:
	docker compose --profile app --profile infra --profile docs down

logs:
	docker compose --profile infra --profile app logs -f

ps:
	docker compose --profile infra --profile app ps

docker-build:
	docker build -t m-bulk-manager-go:local .

build:
	go build ./...

test: test-unit

test-unit:
	go test ./...

lint:
	bash scripts/lint.sh lint

lint-fix:
	bash scripts/lint.sh fix

fmt:
	bash scripts/lint.sh fmt

fmt-check:
	bash scripts/lint.sh fmt-check

vet:
	bash scripts/lint.sh vet

vuln:
	bash scripts/lint.sh vuln

install-hooks:
	bash scripts/git/install-hooks.sh

pre-commit:
	bash scripts/git/pre-commit.sh

test-e2e:
	go test -tags=e2e -count=1 -v ./test/e2e/...

test-e2e-ci: env up-app wait-api test-e2e

scale-workers: env
	@test -n "$(N)" || (echo "Usage: make scale-workers N=3" && exit 1)
	docker compose --profile infra --profile app up -d --scale worker=$(N) --no-recreate worker
	@echo "Scaled worker to $(N) replicas"

wait-infra:
	bash scripts/test/wait-infra.sh

wait-api:
	bash scripts/test/wait-api.sh 60

test-smoke:
	bash scripts/test/smoke.sh

test-smoke-wait: wait-api test-smoke

smoke: test-smoke-wait

test-integration: env up-app wait-api test-smoke
	@echo ""
	@echo "Integration test finished OK (compose stack still running; use 'make down' to stop)"

test-load:
	bash scripts/test/load.sh

test-load-wait: wait-api test-load

test-load-ci: env up-app wait-api test-load

scale-workers-load: env up-app wait-api
	@$(MAKE) scale-workers N=$${N:-3}
	@$(MAKE) test-load-wait

perf: test-load-ci

dev-api: env up wait-infra
	bash scripts/dev/run-api-host.sh

dev-worker: env
	bash scripts/dev/run-worker-host.sh

dev-stack: env up wait-infra
	@echo "Infra is up. Starting API on host (Ctrl+C to stop)."
	@echo "Run 'make dev-worker' in another terminal for the worker."
	bash scripts/dev/run-api-host.sh

clean-volumes:
	docker compose --profile app --profile infra down -v

coverage:
	bash scripts/test/coverage.sh

coverage-html: coverage

coverage-cobertura:
	bash scripts/test/coverage.sh --cobertura

coverage-open: coverage
	@open "$(COVERAGE_HTML)"

coverage-check:
	COVERAGE_MIN=$(COVERAGE_MIN) bash scripts/test/coverage.sh --check

coverage-clean:
	rm -rf "$(COVERAGE_DIR)"

openapi-json:
	bash scripts/openapi/export-json.sh

swagger-ui:
	docker compose --profile docs up -d swagger-ui
	@echo "Swagger UI: http://localhost:$${SWAGGER_UI_PORT:-8081}"

swagger-down:
	docker compose --profile docs down
