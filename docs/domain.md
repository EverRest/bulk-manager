# Domain model — bulk process lifecycle

> **Stage 1 deliverable** — business rules in PHP manager + shared library constants.  
> **Source of truth:** `BulkInterface`, `BulkProcess` model, `RabbitMQListenCommand`, WFA `BulkController`.

---

## Core aggregate: BulkProcess

**Identity:** `key` (string, client-assigned or MD5 from producer)

**Counters:**

- `items` — set at creation (= messages published to tmp queue)
- `processed` — incremented by inform listener (one per log entry)
- `failed` — incremented for each log with status ≠ success

**Completion rule:** `status → finished` when `items === processed` (strict equality after inform batch applied).

**Execution context:**

- `chunk_size` — 1 = one message per HTTP call; >1 = Redis batch mode
- `svc` — service acronym for chunk mode (runner resolves URL once)
- Per-message `prefix` in chunk=1 mode (from RabbitMQ payload)

**Tenancy / audit:** `client_id`, `event_id`, `user_id`, `user_email`, `user_name`

**Optional:** `name`, `tags[]`, notification configs

---

## Status enum

From `BulkProcessLibrary\BulkInterface`:

| Status | Meaning |
|--------|---------|
| `created` | Row exists; tmp queue may have messages; runner not started |
| `processing` | Runner Pod active; consuming tmp queue |
| `paused` | Explicit pause (can resume to processing) |
| `finished` | All items processed (`items === processed`) |
| `failed` | Terminal failure (set externally — not auto-set by inform listener) |
| `killed` | Terminal cancel (set externally) |

Default on create: `created`.

---

## State machine (orchestration)

```mermaid
stateDiagram-v2
    [*] --> created: POST /bulkProcesses
    created --> processing: PUT status=processing\n(spawn Pod)
    paused --> processing: PUT status=processing\n(spawn Pod)
    processing --> paused: PUT status=paused\n(delete Pod)
    processing --> created: PUT status=created\n(delete Pod)
    processing --> killed: PUT status=killed\n(delete Pod)
    processing --> failed: PUT status=failed\n(delete Pod)
    processing --> finished: inform: items===processed\n(delete Pod, delete bindings)
    finished --> [*]
    failed --> [*]
    killed --> [*]
```

### Transition: → `processing`

**Preconditions:**

- Old status must be `null`, `created`, or `paused` to spawn Pod
- If `bulk_process_key` set (child): parent.status must be `finished` else HTTP 400

**Actions (`BulkProcess::process()`):**

1. `Kubernetes::newPod(key, chunk_size, svc)`
2. On K8s failure: revert status to old (or `created`), rethrow

**Invalid:** transition to `processing` from other states without valid old status → status reverted, saved.

### Transition: away from `processing`

When new status ≠ `processing` and old was `processing`:

1. `Kubernetes::getPod(key)` → delete if exists

Applies to pause, kill, fail, manual finish, etc.

### Transition: → `finished`

**Automatic** in `rabbitmq:listen` when after applying inform batch:

```php
if ($bulkProcess->items === $bulkProcess->processed) {
    $bulkProcess->status = STATUS_FINISHED;
    // delete tmp queue bindings
    // delete runner Pod (throws if Pod missing)
}
```

**Note:** `failed` count does not block finish — only `processed` total vs `items`.

---

## Parent / child pipelines

**Modeling:**

- Child row: `bulk_process_key` = parent's `key`
- Relations: `bulkProcess()` belongsTo, `bulkProcesses()` hasMany

**Auto-start (model `updated` hook):**

When parent transitions to `finished`:

1. Find children where status ∈ (`created`, `paused`)
2. For each child: `update(['status' => 'processing'])` then `process($oldStatus)` → spawns Pod

**Ordering:** sequential foreach — not parallel in PHP.

**Delete cascade:** `deleteChildren()` recursive before parent delete.

**Use case:** multi-stage bulk workflows (e.g. WFA simulation) where stage B waits for stage A completion.

---

## Inform log semantics

Runner publishes batches to `bulk.process`. Manager listener processes each message:

| Log status | Code | DB effect | Audit |
|------------|------|-----------|-------|
| Success | 0 | `processed++` only | Audit::success |
| Fail | 1 | `processed++`, `failed++`, insert `bulk_process_errors` (status=`failed`) | Audit::error |
| Skipped | 2 | `processed++`, `failed++`, insert error (status=`skipped`) | Audit::skip |

Each inform message may contain **multiple** logs (chunk mode).

**Ack behavior:** message always acked even on handler exception (errors logged, not retried).

---

## Side effects on persistence events

### `creating` boot

Defaults: `status=created`, `busy=false`, `chunk_size=1`, counters 0.

### `updating` boot

Calls `Notifications::bulkProcessNotification($model, 'updating')` → HTTP POST live notifications.

Phases also supported: `created`, `deleting` (called from elsewhere on those operations).

### `updated` boot

If status became `finished` → start eligible children (see above).

---

## Tags domain rules

Validated on POST (`ProcessRequestValidator`):

- Max length 45 characters
- No spaces
- Stored as separate rows in `bulk_process_tags`

Create/update **append** tags via `createMany` — no replacement semantics.

---

## Schedulable domain (Phase 2)

**SchedulableService:** unique `name`, HTTP endpoint parts (`scheme`, `host`, `port`), `active` flag.

**SchedulableEndpoint:** path under a service for cron HTTP calls.

**CronJob:** cron schedule + suspend + optional JSON payload → mirrored to K8s CronJob executing curl.

**K8s sync command (`services:polling`):**

- Lists cluster Services with labels `wiz-name-id`, `wiz-schedulable`
- Upserts into MySQL; deactivates services no longer in cluster

Not part of bulk process aggregate — separate bounded context.

---

## Runner domain (execution)

Not persisted in runner DB — behavioral rules:

1. **Resolve target URL** via K8s (PHP) or registry (Go)
2. **Consume** tmp queue until empty (chunk consumer loops recursively)
3. **Rate limit:** thinking_time sleep before HTTP
4. **Inform** after each item/chunk regardless of HTTP outcome (chunk=1 builds single log)
5. **Chunk failure:** return false from callback → Rabbit nack/requeue; Redis list deleted

---

## Invariants & edge cases

| Rule | Detail |
|------|--------|
| Pod name | `m-async-process-runner-{key}` |
| Finish requires Pod | PHP throws if Pod missing on finish cleanup |
| `items` vs publishes | WFA sets `items = count(messages)` at create; must match consumed count |
| Status `failed`/`killed` | Set via API only; no automatic transition from inform errors |
| `busy` flag | In schema; minimal business logic in PHP reviewed |
| Concurrent bulks | One Pod per key; multiple keys = multiple Pods |

---

## Go mapping (preview)

| Domain concept | Go layer (Stage 3+) |
|----------------|---------------------|
| BulkProcess aggregate | `domain/bulkprocess` |
| Status transitions | Application use cases (no K8s in v1) |
| Inform handling | `InformConsumer` in cmd/api |
| Parent/child | Same rules; child start without Pod spawn |
| Service resolution | `ServiceRegistry` port |

See [go-architecture.md](./go-architecture.md) and [adr/001-simplified-architecture.md](./adr/001-simplified-architecture.md).
