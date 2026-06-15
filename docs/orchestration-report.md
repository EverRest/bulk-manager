# Звіт: архітектура та оркестрація m-bulk-manager-go

> **Дата:** 2026-06-12  
> **Статус:** Go v1 — міграція завершена (Stages 0–12)  
> **PHP reference:** `m-async-process-manager` + `m-async-process-runner`  
> **Пов’язані документи:** [go-architecture.md](./go-architecture.md) · [sequences.md](./sequences.md) · [parity-report.md](./parity-report.md) · [ADR 001](./adr/001-simplified-architecture.md)

---

## 1. Короткий висновок

**m-bulk-manager-go** — це перепис PHP-сервісів bulk/async orchestration в один Go-модуль з **двома бінарниками**:

| Бінарник | Роль (PHP аналог) | Що робить |
|----------|-------------------|-----------|
| `cmd/api` | m-async-process-manager | REST API, збереження стану в MySQL, consumer черги `bulk.process` |
| `cmd/worker` | m-async-process-runner (pool) | Споживає `bulk.tmp-{key}`, викликає WFA `/api/bulk/consume`, публікує progress |

**Головна зміна оркестрації (ADR 001):** замість **1 K8s Pod на кожен bulk job** — **фіксований пул worker-реплік** + **Redis lease** на ключ процесу. RabbitMQ-топологія, MySQL-схема та контракт з WFA збережені.

---

## 2. Топологія runtime

```
                         ┌──────────────────────────────────┐
                         │  WFA (BulkProducer + consume API) │
                         └────────────┬───────────────┬──────┘
                                      │               │
                         POST/PUT     │               │ POST /api/bulk/consume
                         /v1/bulkProcesses           │ (Bearer secret)
                                      ▼               ▲
┌─────────────────────────────────────────────────────────────────────────┐
│  cmd/api (Deployment)                                                    │
│  • HTTP :8012 — CRUD bulk processes                                      │
│  • Goroutine — consumer bulk.process (inform → ProcessInform)            │
└───────────────┬─────────────────────────────────────────────────────────┘
                │ read/write
                ▼
         ┌─────────────┐         publish inform          ┌─────────────┐
         │   MySQL     │◄────────────────────────────────│  RabbitMQ   │
         │ bulk_*      │                                 │ bulk.process│
         └─────────────┘                                 └──────▲──────┘
                ▲                                               │
                │ poll status=processing                      │
         ┌──────┴──────────────────────────────────────────────┴──────┐
         │  cmd/worker × N (Deployment / HPA)                          │
         │  • Supervisor: discover keys → Redis lease → consume tmp Q  │
         │  • RunBulkItem / RunBulkChunk → WFA → BulkInformer          │
         └──────┬──────────────────────────────────────────────────────┘
                │ lease + chunk lists
                ▼
         ┌─────────────┐              per-key queues
         │   Redis     │         bulk.tmp-{processKey}
         └─────────────┘
```

**Один Docker-образ**, два entrypoint: `/usr/local/bin/m-bulk-manager-api` та `m-bulk-manager-worker`.

---

## 3. Як працює оркестрація (повний lifecycle)

### 3.1. Реєстрація job (WFA → manager)

1. Користувач запускає bulk-дію в WFA.
2. **BulkProducer** (PHP у WFA):
   - `POST /v1/bulkProcesses` з `status=created`, `key`, `items`, `svc`, …
   - Декларує exchange/queue `bulk.tmp-{key}`.
   - Публікує N JSON-повідомлень у tmp-чергу.
3. WFA робить `PUT /v1/bulkProcesses/{key}` з `status=processing`.

**Go API (`CreateBulkProcess` / `UpdateBulkProcess`):**

- Записує/оновлює рядок у `bulk_processes`.
- Зберігає tags, notifications (якщо передані).
- **Не створює K8s Pod** — на відміну від PHP `BulkProcess::process()`.

### 3.2. Хто споживає чергу (worker pool)

**Supervisor** (`internal/worker/supervisor.go`) у циклі (default кожні 5 с):

1. **Discover keys:**
   - Prod: `FindProcessingKeys()` — усі процеси з `status=processing` у MySQL.
   - Dev: фіксований `BULK_PROCESS_KEY` з env (як PHP pod env).
2. **Lease (ADR 003):** `SET bulk:lease:{key}` NX у Redis — лише один worker обробляє ключ.
3. **Consume loop** до опустошення черги або cancel:
   - `chunk_size ≤ 1` → **ItemListener** — по одному повідомленню.
   - `chunk_size > 1` → **ChunkListener** — batch у Redis list, потім один HTTP chunk call.
4. **Release lease** після завершення циклу по ключу.

Lease оновлюється goroutine-ом (`LEASE_RENEW_INTERVAL`, default 60 с); TTL — `LEASE_TTL` (default 300 с).

### 3.3. Виклик цільового сервісу (WFA consume)

**RunBulkItem** / **RunBulkChunk**:

1. **ServiceRegistry** резолвить URL:
   - Спочатку `SERVICE_{ACRONYM}_URL` з env (напр. `SERVICE_WFA_URL`).
   - Інакше рядок у `schedulable_services` (name = svc acronym).
   - **Без K8s Service list** (PHP runner робив list Services на кожне повідомлення).
2. **TargetClient** → `POST {base}/api/bulk/consume` (+ chunk endpoint для tag).
3. Bearer token: `BULK_PROCESS_SECRET`.
4. Результат упаковується в `ConsumeLog` і відправляється через **BulkInformer** у `bulk.process`.

### 3.4. Оновлення прогресу (inform → API)

**cmd/api** тримає goroutine **InformConsumer** (`bulk.process`):

1. Отримує JSON: `{ key, type: "inform", logs: [{status, message, payload}] }`.
2. **ProcessInformUseCase:**
   - `processed` / `failed` += згідно з status (0=success, 1=fail, 2=skipped).
   - Fail → INSERT у `bulk_process_errors`.
   - Зберігає процес у MySQL.
3. Якщо `processed >= items` → **CompletionPolicy** → `status=finished`:
   - Видаляє tmp queue/exchange через **BindingManager** (RabbitMQ admin).
   - **StartEligibleChildren** — дочірні процеси з `bulk_process_key` переходять у `processing`.

Consumer завжди ACK (як PHP), reconnect delay 5 с.

### 3.5. Parent / child pipeline

- Child створюється з `bulk_process_key` = parent key, `status=created`.
- Worker **не стартує** child, поки parent не `finished` (ParentChildPolicy на update → processing).
- Після finish parent — **StartEligibleChildren** автоматично переводить eligible children у `processing`; worker pool підхоплює їхні tmp-черги.

---

## 4. Шари коду (Clean Architecture)

```
cmd/api, cmd/worker          ← entrypoints, signal handling, graceful shutdown
internal/bootstrap/        ← composition root (manual DI)
internal/transport/http/   ← routes, handlers, form/json parsing
internal/application/      ← use cases (command / query)
internal/domain/           ← entities, policies, repository interfaces
internal/infrastructure/   ← mysql, redis, rabbitmq, httpclient
pkg/bulkprocess/           ← константи, імена черг (parity з PHP library)
```

**Правило залежностей:** `domain` не імпортує infra. Use cases залежать від інтерфейсів (`repository.*`, `port.*`).

### Ключові use cases

| Use case | Шар | Призначення |
|----------|-----|-------------|
| `CreateBulkProcess` | command | POST — новий job |
| `UpdateBulkProcess` | command | PUT — status, tags, notifications |
| `DeleteBulkProcess` | command | DELETE + cascade + tmp binding cleanup |
| `GetBulkProcess` / `ListBulkProcesses` | query | Read + PHP-parity nested fields |
| `ProcessInform` | command | Progress з RabbitMQ |
| `StartEligibleChildren` | command | Auto-start children після finish |
| `RunBulkItem` / `RunBulkChunk` | command | Worker → WFA HTTP |
| Supervisor | worker | Poll + lease + dispatch listeners |

---

## 5. Зовнішні інтеграції

| Система | Роль у оркестрації |
|---------|-------------------|
| **MySQL** | Source of truth: status, counters, errors, tags, notifications, schedulable_services |
| **RabbitMQ** | `bulk.tmp-{key}` — work queue; `bulk.process` — inform channel |
| **Redis** | Lease `bulk:lease:{key}`; chunk mode — lists `{consumerTag}` |
| **WFA HTTP** | Target для consume; BulkProducer — клієнт manager API |
| **Live notifications** | Optional POST після update (як PHP) |

---

## 6. Порівняння з PHP (що змінилось / що лишилось)

### Збережено (stack parity)

- Шляхи API `/v1/bulkProcesses*`
- Form body (+ JSON для parity)
- MySQL таблиці без змін
- Імена черг `bulk.tmp-{key}`, `bulk.process`
- Inform JSON та статуси log
- WFA consume endpoints + Bearer
- Redis chunk staging (RPUSH / DEL)
- Finish logic, errors, child auto-start, tmp queue cleanup

### Свідомо спрощено (ADR 001)

| PHP | Go v1 |
|-----|-------|
| K8s Pod create на `processing` | Worker pool poll + lease |
| K8s Pod delete на finish | Lease TTL / drain queue |
| Runner list K8s Services | `SERVICE_*_URL` + `schedulable_services` |
| Окремий `rabbitmq:listen` process | Goroutine в `cmd/api` |
| 2 PHP repos | 1 Go module, 2 binaries |

### Відкладено (Phase 2)

- `/v1/schedulables`, `/v1/cronjobs` — **501 Not Implemented**
- K8s CronJob CRUD, dynamic service discovery через K8s API

### Дрібні gaps

- Query `fields` (projection) — PHP middleware, Go ігнорує
- Колонка `busy` — не використовується як lock (замість неї Redis lease)

---

## 7. Масштабування та надійність

| Механізм | Поведінка |
|----------|-----------|
| **Worker HPA** | N реплік `cmd/worker`; масштаб по глибині черги (ops metric) |
| **Redis lease** | Exclusivity на ключ; інший worker skip якщо lease зайнятий |
| **Lease renew** | Heartbeat поки триває consume |
| **Graceful shutdown** | SIGTERM → cancel context → HTTP Shutdown 10s (API) |
| **Inform consumer** | Один active consumer per vhost рекомендовано на cutover |

**Ризик при cutover:** кілька worker без lease або подвійний inform consumer (PHP + Go одночасно) → duplicate processing. На prod: вимкнути PHP listener і runner Pod creation перед перемиканням.

---

## 8. Локальний та production запуск

```bash
make up-app          # MySQL, Redis, RabbitMQ, mock-wfa, api, worker
make smoke           # health + bulk CRUD
```

| Режим | API | Worker |
|-------|-----|--------|
| `APP_USE_MEMORY=true` | In-memory (tests) | **Не підтримується** — потрібна infra |
| Production wiring | MySQL + RabbitMQ inform goroutine | MySQL + Redis lease + tmp consumer |

Документація API: `/api/documentation`, Postman: `api/postman/`.

---

## 9. Діаграма станів процесу

```
created ──PUT processing──► processing ──inform (processed=items)──► finished
   ▲                            │
   │                            ├── paused (resume → processing)
   └── child (bulk_process_key) │
                                └── failed / killed (terminal, reserved)
```

Перехід у `processing` з `created`/`paused` дозволений **ProcessLifecyclePolicy**. Worker poll бачить лише `processing`.

---

## 10. Підсумок для stakeholders

**m-bulk-manager-go** реалізує ту саму **бізнес-оркестрацію bulk jobs**, що й PHP stack:

1. WFA реєструє job і публікує повідомлення.
2. Manager зберігає стан.
3. Runner споживає tmp-чергу, викликає WFA consume.
4. Inform оновлює прогрес і закриває job.

**Відмінність лише в runtime:** замість динамічних K8s Pod-ів — **статичний worker pool** з **Redis lease**, що зменшує навантаження на apiserver і спрощує deploy. Контракти для WFA та дані в MySQL залишаються сумісними.

**Готовність:** bulk-only cutover можливий після staging smoke (див. [parity-report.md](./parity-report.md) checklist). Schedulers/cronjobs залишаються на PHP або Phase 2.

---

## Додаткові матеріали

| Документ | Зміст |
|----------|-------|
| [sequences.md](./sequences.md) | Mermaid sequence diagrams |
| [deployment.md](./deployment.md) | Env vars, K8s, probes, make targets |
| [api-go.md](./api-go.md) | HTTP API reference |
| [adr/003-worker-lease.md](./adr/003-worker-lease.md) | Redis lease design |
