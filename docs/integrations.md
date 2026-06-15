# External integrations — bulk platform

> **Stage 1 deliverable** — RabbitMQ, Redis, MySQL, Kubernetes, WFA, notifications.  
> **Go diffs:** 

---

## Integration map

```mermaid
flowchart LR
    WFA -->|BulkProducer HTTP| BPS
    WFA -->|publish| RMQ_TMP[bulk.tmp-key]
    BPS -->|MySQL| DB[(bulk DB)]
    BPS -->|inform consume| RMQ_INF[bulk.process]
    BPS -->|Pod CRUD| K8S[Kubernetes API]
    BPS -->|POST /submit| LIVE[m-live-notifications]
    TMPS -->|consume| RMQ_TMP
    TMPS -->|inform publish| RMQ_INF
    TMPS -->|Bearer POST| WFA
    TMPS -->|chunk batch| REDIS[(Redis)]
    TMPS -->|list Services| K8S
```

---

## RabbitMQ

### Connections (manager `config/rabbitmq.php`)

| Instance | Env queue | Env exchange | Declare at boot |
|----------|-----------|--------------|---------------|
| `default` | `RABBITMQ_QUEUE` = `bulk.process` | `RABBITMQ_EXCHANGE` = `bulk.process.topic` | yes (`rabbitmq:declare`) |
| `bulktmp` | `RABBITMQ_BULKTMP_QUEUE` = `bulk.tmp` | `RABBITMQ_BULKTMP_EXCHANGE` = `bulk.tmp.topic` | **skipped** (`options.skip=true`) |

Shared: `RABBITMQ_HOST`, `PORT`, `USER`, `PASSWORD`, `VHOST`, `RABBITMQ_WORKER`.

WFA uses same `bulktmp` config (`config/rabbitmq.php` in WFA) when producing.

### Per-key tmp topology

Created by `BulkProducer::createRabbitMQ()` / `BulkTmpRabbitMQ`:

```
Exchange: bulk.tmp.topic-{key}  (topic)
Queue:    bulk.tmp-{key}
Binding:  routing key = key (via library)
```

Messages: JSON bulk action payloads (see 

**Cleanup:** on job finish, manager runs `BulkConsumer($key)->getRabbitMQ()->deleteBindings()`.

### Inform queue (`bulk.process`)

**Publisher:** runner `BulkInformer`

**Consumer:** manager `rabbitmq:listen` via `RabbitMQService::listen()`

**Payload:**

```json
{
  "key": "<process_key>",
  "type": "inform",
  "logs": [{ "status": 0|1|2, "message": "...", "payload": "..." }]
}
```

**Alternative (library only, unused by runner today):**

```json
{
  "key": "...",
  "type": "inform_chunk",
  "processed": 10,
  "errors": [...]
}
```

**Consumer behavior:**

- Reconnect loop with 5s delay on failure
- Always ACK inform messages
- Updates MySQL counters + optional error rows

### Health check

Manager `scripts/checkHealth.sh` queries RabbitMQ management API for consumer on `RABBITMQ_QUEUE`.

---

## Redis

**Used by:** runner only (chunk mode)

**Config:** `config/redis.php` in runner — `REDIS_HOST`, password from K8s secret in Pod.

**Pattern (`BulkCallback`):**

1. Each AMQP message body pushed to Redis list named `{consumerTag}`
2. When chunk limit reached, callback invoked with `($tag, $redis)`
3. On success: HTTP chunk consume, inform, `redis->del($tag)`
4. On failure: delete Redis list, return false → messages requeued

**WFA chunk endpoint:** reads same list via `Redis::lrange($tag, 0, -1)` in `BulkController::consumeByTag`.

**Go v1:** preserve chunk+Redis semantics for parity when `chunk_size > 1`.

---

## MySQL

Manager sole owner. See 

Runner: **no database connection**.

---

## Kubernetes

### Manager operations

| Operation | Trigger | Resource |
|-----------|---------|----------|
| Create runner | status → `processing` | Pod from `pod.yaml` |
| Delete runner | status leaves `processing`, finish, DELETE process | Pod `m-async-process-runner-{key}` |
| Cron sync | CronJob CRUD | CronJob from `cronJob.yaml` |
| Service poll | `services:polling` | List Services → MySQL |

**Connection:** in-cluster default, or `kubeconfig` path + context.

**Pod env injection:** key, chunk, svc, thinking time, RabbitMQ/Redis secrets.

**Service account:** `m-async-process-manager` (Pod template).

### Runner operations

| Operation | When | Method |
|-----------|------|--------|
| List all Services | Every chunk=1 message | `getAllServices()` |
| Resolve URI | Match label `wiz-name-id` | `getUriByAcronym($prefix)` |

**Service label contract:**

| Label | Purpose |
|-------|---------|
| `wiz-name-id` | Acronym (e.g. `wfa`) — matches message `prefix` or process `svc` |
| `wiz-schedulable` | `true`/`false` — used by manager polling only |

**Port selection:** first port named `http` or `https` in Service spec.

**URI format:** `{scheme}://{serviceName}.{namespace}:{port}`

### Go v1 change

- **No** Pod create/delete in Go manager
- **No** K8s client in Go worker
- URL resolution: env map `SERVICE_wfa_URL=http://...` and/or `schedulable_services` table ([ADR 001](./adr/001-simplified-architecture.md))

---

## WFA (primary downstream)

### Producer side

**Config** (`wfa/config/services.php`):

| Key | Env | Default |
|-----|-----|---------|
| `url` | `BULK_PROCESS_URL` | manager base |
| `secret` | `BULK_PROCESS_SECRET` | Bearer for consume |
| `chunk` | `BULK_PROCESS_CHUNK_SIZE` | 1 |
| `svc` | `BULK_PROCESS_SVC` | `wfa` |
| `memory_limit` | `BULK_PROCESS_MEMORY_LIMIT` | 512M |

**Flow:** `BulkController::action` → `BulkProducer::create(bulktmp, messages, params)` → `updateProcess(processing)`.

**RabbitMQ:** WFA `config/rabbitmq.bulktmp` mirrors manager tmp naming.

### Consumer side (called by runner)

| Endpoint | Middleware | Body |
|----------|------------|------|
| `POST /api/bulk/consume` | `bulkprocess` | Single message JSON |
| `POST /api/bulk/consume/{tag}/tag` | Bearer | Empty; data in Redis |

**Auth:** `Authorization: Bearer {BULK_PROCESS_SECRET}`

**Processing:** `BulkService::processConsumeRequest` — entity/action strategy dispatch.

**Rate limit:** WFA `bulk.time_between_tasks` (ms) between items in chunk response loop.

### Error proxy

WFA `BulkController::getErrors` / `BulkManager` — HTTP GET to manager `/v1/bulkProcesses/{key}/errors`.

---

## Live notifications

**Config:** `LIVE_NOTIFICATION_URL` (manager)

**Trigger:** `BulkProcess` model `updating` event → `Notifications::bulkProcessNotification`

**Protocol:** POST `{LIVE_NOTIFICATION_URL}/submit`

**Headers:** `Content-Type: application/json`

**Expected response:** 201 Created

**Payload:** `BulkProcessMessage` — process metadata + phase (`created`|`updating`|`deleting`)

**Go v1:** port as HTTP client integration; same URL env.

---

## bulk-process-library (Composer)

Shared between WFA, manager, runner.

| Integration point | Package class |
|-------------------|---------------|
| WFA produce | `BulkProducer` |
| Runner consume | `BulkConsumer`, `BulkChunkConsumer` |
| Runner inform | `BulkInformer` |
| Status constants | `BulkInterface` |

**Go v1:** reimplement behavior in Go module; no PHP library dependency. Contract parity via 

---

## Environment variable reference

### Manager (BPS)

| Variable | Integration |
|----------|-------------|
| `DB_*` | MySQL |
| `RABBITMQ_*` | Inform queue |
| `RABBITMQ_BULKTMP_*` | Tmp queue template |
| `LIVE_NOTIFICATION_URL` | Notifications |
| `RUNNER_*`, `CRONJOB_IMAGE` | K8s templates |
| K8s config | Pod/CronJob/Services |

### Runner (TMPS)

| Variable | Integration |
|----------|-------------|
| `BULK_PROCESS_KEY` | Queue suffix |
| `BULK_PROCESS_CHUNK` | Mode selection |
| `BULK_PROCESS_SVC` | Chunk URL acronym |
| `BULK_PROCESS_THINKING_TIME` | Rate limit |
| `BULK_PROCESS_SECRET` | WFA Bearer |
| `RABBITMQ_*`, `RABBITMQ_BULKTMP_*` | Queues |
| `REDIS_*` | Chunk staging |

### WFA

| Variable | Integration |
|----------|-------------|
| `BULK_PROCESS_URL` | Manager API |
| `BULK_PROCESS_SECRET` | Shared with runner |
| `BULK_PROCESS_CHUNK_SIZE`, `BULK_PROCESS_SVC` | Process params |

---

## Failure modes (PHP)

| Failure | Behavior |
|---------|----------|
| K8s Pod create fails | Status reverted; exception to client |
| Service acronym not found | Runner logs error; chunk=1 inform with fail status |
| WFA consume HTTP error | Log status 1; still informed |
| Inform handler exception | Logged; message acked; counters may be inconsistent |
| Pod missing on finish | Exception in listener (PHP strict) |
| RabbitMQ disconnect | Manager listener reconnects after 5s |

**Go v1 improvements (non-parity):** optional idempotent inform handling, no Pod-missing failure on finish.

---

## Related

- [domain.md](./domain.md) — lifecycle rules
- [adr/001-simplified-architecture.md](./adr/001-simplified-architecture.md) — accepted integration changes
