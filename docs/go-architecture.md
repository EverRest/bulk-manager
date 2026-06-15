# Go Architecture — m-bulk-manager-go

> Design references: [ADR 001](./adr/001-simplified-architecture.md) (worker pool), [ADR 003](./adr/003-worker-lease.md) (Redis lease), [ADR 002](./adr/002-clean-architecture-layout.md) (layer layout).

## Overview

Single Go module with two binaries:

| Binary | Role |
|--------|------|
| `cmd/api` | REST API (`:8012`) + embedded `bulk.process` inform consumer |
| `cmd/worker` | Worker pool: lease → consume `bulk.tmp-{key}` → HTTP consume → inform |

v1 uses a **fixed worker pool** with **Redis leases** instead of spawning one Kubernetes pod per bulk job. RabbitMQ topology, MySQL schema, and the manager HTTP API stay compatible with existing producers.

```
Client (bulk producer)
        │ REST /v1/bulkProcesses
        ▼
   cmd/api ──────────────┬──────────────► MySQL (state)
        │               │
        │ inform        │ publish/consume
        ▼               ▼
   bulk.process     bulk.tmp-{key}
                          │
                          ▼
                    cmd/worker × N
                          │
                          ├── Redis (lease, chunk lists)
                          └── HTTP → target /api/bulk/consume
```

## Layer layout

Dependencies point inward. Domain code does not import infrastructure or transport packages.

```
cmd/api, cmd/worker
internal/
  bootstrap/       composition root (manual DI)
  config/          environment configuration
  domain/          entities, value objects, policies, repository interfaces
  application/     commands, queries, DTOs, ports
  infrastructure/  MySQL, Redis, RabbitMQ, HTTP clients, notifications, memory
  transport/       HTTP handlers, routing, middleware
  worker/          supervisor loop, lease acquisition, consume orchestration
pkg/
  bulkprocess/     queue naming helpers
  logger/          structured logging
  version/         build version
```

### Dependency rules

```
transport → application → domain
                ↓
         application/port ← infrastructure
```

| Package | May import |
|---------|------------|
| `domain/*` | stdlib, `context` |
| `application/*` | `domain`, `application/port`, `application/dto` |
| `infrastructure/*` | drivers, `domain/repository`, `application/port` |
| `transport/*` | `application`, HTTP libs |
| `bootstrap/*` | all internal packages |
| `cmd/*` | `bootstrap`, `config` |

## Use cases

| Use case | Trigger | Responsibility |
|----------|---------|----------------|
| `CreateBulkProcessUseCase` | `POST /v1/bulkProcesses` | Persist process, tags, notifications |
| `UpdateBulkProcessUseCase` | `PUT /v1/bulkProcesses/{key}` | Status transitions, lifecycle rules |
| `DeleteBulkProcessUseCase` | `DELETE /v1/bulkProcesses/{key}` | Remove process, cleanup tmp queue bindings |
| `GetBulkProcessUseCase` | `GET .../{key}` | Fetch single process |
| `ListBulkProcessesUseCase` | `GET /v1/bulkProcesses` | Filtered paginated list |
| `ListBulkProcessErrorsUseCase` | `GET .../errors` | Per-item error log |
| `ProcessInformUseCase` | AMQP `bulk.process` | Update counts, finish job, start children |
| `StartEligibleChildrenUseCase` | Parent finished | Auto-start child processes |
| `RunBulkItemUseCase` | Worker, `chunk_size ≤ 1` | One message → one HTTP consume |
| `RunBulkChunkUseCase` | Worker, `chunk_size > 1` | Redis batch → chunk HTTP consume |

### ADR 001 simplifications

| Event | Legacy behavior | Go v1 |
|-------|-----------------|-------|
| `status=processing` | Create K8s runner pod | Persist status only; worker pool picks up key |
| Process finished | Delete pod + queue bindings | Delete queue bindings only |
| Target URL resolution | K8s Service list | Env map → `schedulable_services` table |

## Worker pool (`cmd/worker`)

The supervisor (`internal/worker/supervisor.go`) runs a polling loop:

1. **Discover** keys with `status=processing` in MySQL (or fixed `BULK_PROCESS_KEY` in dev).
2. **Acquire** Redis lease `bulk:lease:{key}` with `SET NX EX` ([ADR 003](./adr/003-worker-lease.md)).
3. **Consume** messages from `bulk.tmp-{key}`.
4. **Dispatch** via `RunBulkItemUseCase` or `RunBulkChunkUseCase` depending on `chunk_size`.
5. **Inform** progress on `bulk.process` after each item/chunk.
6. **Release** lease when the queue is drained or the context is cancelled.

| Env | Default | Purpose |
|-----|---------|---------|
| `LEASE_TTL` | `300` | Lease expiry (seconds) |
| `LEASE_RENEW_INTERVAL` | `60` | Heartbeat renew interval |
| `WORKER_ID` | hostname-pid | Lease owner identity |

Scaling: increase worker Deployment replicas; HPA can target aggregate tmp-queue depth. Only one worker holds the lease per process key at a time.

## Inform consumer (inside `cmd/api`)

The API binary runs the `bulk.process` consumer in a background goroutine (equivalent to a separate `rabbitmq:listen` process):

- Reconnect with backoff on connection loss
- Always ACK after `ProcessInformUseCase` (success or handled failure)
- Shares the MySQL pool with HTTP handlers
- Only one active inform consumer per vhost during cutover

## Service URL resolution

`ServiceRegistry` resolves the target base URL for HTTP consume calls:

1. `SERVICE_{ACRONYM}_URL` environment variable (e.g. `SERVICE_WFA_URL`)
2. `schedulable_services` row where `name` matches the acronym
3. Optional DNS convention when enabled in config

Chunk mode resolves once using process `svc`. Item mode resolves per message `prefix`. No Kubernetes API calls on the consume path.

## HTTP transport

| Property | Value |
|----------|-------|
| Base path | `/v1/bulkProcesses` |
| Write content type | `application/x-www-form-urlencoded` |
| List response | Laravel-style pagination JSON |
| Phase 2 routes | `/v1/schedulables/*`, `/v1/cronjobs/*` → `501` |

Handlers live in `internal/transport/http/handler`. They parse form/query input, call application use cases, and map JSON responses. No business rules in handlers.

## Infrastructure adapters

| Adapter | Package | Purpose |
|---------|---------|---------|
| MySQL | `infrastructure/mysql` | `bulk_processes`, errors, tags, notifications |
| Redis | `infrastructure/redis` | Leases, chunk lists |
| RabbitMQ | `infrastructure/rabbitmq` | Tmp consume, inform publish/consume, binding admin |
| HTTP client | `infrastructure/httpclient` | Bulk consume calls, service registry |
| Notifications | `infrastructure/notifications` | Live notification webhooks |
| Memory | `infrastructure/memory` | In-memory repos for tests and `APP_USE_MEMORY` mode |

## `pkg/bulkprocess`

Shared queue naming helpers:

```go
// bulk.tmp-{processKey}
func TmpQueueName(baseQueue, processKey string) string

// bulk.tmp.topic-{processKey}
func TmpExchangeName(baseExchange, processKey string) string
```

Also exports process status constants and inform payload helpers used across API and worker.

## End-to-end sequence

```mermaid
sequenceDiagram
    participant Client
    participant RMQ as RabbitMQ
    participant API as cmd/api
    participant DB as MySQL
    participant W as cmd/worker
    participant Target as consume API

    Client->>RMQ: publish → bulk.tmp-{key}
    Client->>API: POST /v1/bulkProcesses (created)
    Client->>API: PUT .../{key} status=processing
    API->>DB: UPDATE status

    W->>DB: poll processing keys
    W->>W: Redis lease NX
    loop each message
        W->>RMQ: consume bulk.tmp-{key}
        W->>Target: POST /api/bulk/consume
        W->>RMQ: inform → bulk.process
    end

    API->>RMQ: consume bulk.process
    API->>DB: processed/failed += 1
    alt items === processed
        API->>DB: status=finished
        API->>RMQ: delete tmp bindings
        API->>API: start eligible children
    end
    W->>W: release lease
```

## Observability

| Endpoint | Purpose |
|----------|---------|
| `GET /health/` | Liveness |
| `GET /version` | Build version |
| `GET /hostname` | Pod hostname |

Structured JSON logs via `pkg/logger` (`slog`). Correlate with `bulk_process_key` on worker/inform paths and request ID on HTTP paths.

## Deployment

One Docker image, two entrypoints:

```
Deployment m-bulk-manager-api     (replicas ≥ 2, inform consumer inside)
Deployment m-bulk-manager-worker  (replicas N, HPA on queue depth)
Service :8012 → api
```

See [deployment.md](./deployment.md) for env vars, Compose, and Helm.

## Related documents

| Document | Contents |
|----------|----------|
| [integrations.md](./integrations.md) | Queue names, message contracts, Redis keys |
| [domain.md](./domain.md) | Lifecycle rules and status transitions |
| [sequences.md](./sequences.md) | Additional sequence diagrams |
| [api-go.md](./api-go.md) | HTTP API reference |
| [orchestration-report.md](./orchestration-report.md) | Full lifecycle walkthrough |
| [adr/](./adr/) | Architecture decision records |
