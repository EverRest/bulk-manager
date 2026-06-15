# Technical debt — m-bulk-manager-go

> **Оновлено:** 2026-06-12 (після debt sprint)  
> **Контекст:** міграція PHP `m-async-process-manager` + `m-async-process-runner` → Go (`cmd/api`, `cmd/worker`).

---

## Короткий статус

| Область | Стан |
|---------|------|
| Bulk API (`/v1/bulkProcesses*`) | ✅ |
| Worker pool + Redis lease | ✅ |
| Live notifications (create/update/delete/inform) | ✅ |
| Field projection (`?fields=`) | ✅ |
| Dev tooling (Docker, Compose, Makefile, pre-commit) | ✅ |
| OpenAPI + Postman | ✅ |
| Helm HPA skeleton (worker, opt-in) | ✅ |
| CI coverage gate (`.coverage-min`) | ✅ |
| **Prod cutover (staging → prod)** | ⬜ Ops |
| **Phase 2** (schedulables, cronjobs) | ⬜ 501 |

---

## Закрито в debt sprint (2026-06-12)

| Item | Деталі |
|------|--------|
| `fields` query projection | `mapper/fields.go`, GET list/show |
| Notifications HTTP client tests | `notifications/client_test.go` |
| Helm worker HPA | `templates/worker-hpa.yaml`, `worker.autoscaling.*` |
| CI coverage check | `.coverage-min` у job `coverage` |
| CI integration on `main` | auto; MR — manual |
| parity-report оновлено | gaps + live notifications + fields |
| Lease unit test | `memory/record_lease.go`, `supervisor_test` |

---

## P0 — блокери prod cutover (ops, не код)

| # | Debt | Дія |
|---|------|-----|
| 1 | Staging smoke з реальним WFA | `make up-app && make smoke` + один bulk на staging |
| 2 | Dual-run PHP `rabbitmq:listen` + Go API | Вимкнути PHP listener на cutover |
| 3 | Dual-run PHP pod + Go worker на одному `key` | Один consumer per key |
| 4 | Redis lease під load | Load test N workers × M keys |
| 5 | `LIVE_NOTIFICATION_URL` у prod | Helm secret `live-notification-url` |
| 6 | `SERVICE_WFA_URL` / `schedulable_services` | Env або MySQL для worker |

Checklist: [parity-report.md § Cutover](./parity-report.md#cutover-checklist).

---

## P1 — залишилось (функціональне)

| # | Gap | Severity | Статус |
|---|-----|----------|--------|
| 1 | Phase 2 schedulables/cronjobs | P2 scope | 501, потрібен ADR 006 |
| 2 | `inform_chunk` message type | N/A | Не використовується в PHP runner |
| 3 | Notification targets у тому ж PUT після notify | Low | Parity з PHP hook order |
| 4 | Pause/kill без миттєвого stop worker | Low | Lease TTL / drain |
| 5 | MySQL `busy` mirror при lease | Low | Observability only |

---

## P1 — ops / інфра (залишилось)

| # | Debt | Стан |
|---|------|------|
| 1 | HPA **custom metric** (queue depth) | Helm CPU HPA є; потрібен Prometheus adapter + metric |
| 2 | Helm secrets migration з PHP | Ручна ops |
| 3 | Ingress / TLS | Platform-level |
| 4 | Observability metrics | slog only → додати Prometheus |
| 5 | Deep readiness probe | Опційно |
| 6 | SonarQube / Snyk CI jobs | Немає |
| 7 | E2E CI на кожному MR | Лише manual на MR; auto на `main` |

---

## P2 — тести та coverage

| # | Debt | Поточний стан | Ціль |
|---|------|---------------|------|
| 1 | Total coverage | ~**33%** (CI gate **32%**) | 80% поступово |
| 2 | MySQL / RabbitMQ / Redis IT | Memory + e2e only | Compose integration tests |
| 3 | `internal/worker` supervisor loop | Partial | Poll + consume mock |
| 4 | Handler bulk CRUD edge cases | Router + fields test | Розширити |
| 5 | Idempotent inform | ACK always (PHP parity) | Optional dedup |

Команди: `make coverage`, `make coverage-check COVERAGE_MIN=80`, `go test -tags=e2e ./test/e2e/...`.

---

## Рекомендований порядок (далі)

1. **Staging cutover** — P0 checklist  
2. **Увімкнути HPA** — `worker.autoscaling.enabled=true` + metric  
3. **Підняти `.coverage-min`** — +5% за sprint  
4. **Phase 2** — лише якщо потрібні schedulers в Go  

---

## Пов’язані документи

| Doc | Роль |
|-----|------|
| [parity-report.md](./parity-report.md) | PHP vs Go audit |
| [orchestration-report.md](./orchestration-report.md) | Оркестрація |
| [deployment.md](./deployment.md) | Env, scale, cutover |
