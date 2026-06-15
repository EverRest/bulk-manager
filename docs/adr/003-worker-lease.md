# ADR 003: Worker lease — Redis `SET NX` with TTL

**Status:** Accepted (v1 Go implementation)  
**Date:** 2026-06-12  
**Context:** [go-architecture.md](../go-architecture.md), [ADR 001](./001-simplified-architecture.md)

## Context

PHP guarantees **one consumer per bulk `key`** by spawning a dedicated Kubernetes Pod per process. Go v1 uses a **worker pool** (`cmd/worker` replicas). Without coordination, two workers could consume the same `bulk.tmp-{key}` queue and duplicate WFA side effects.

Alternatives considered:

| Option | Pros | Cons |
|--------|------|------|
| **Redis `SET bulk:lease:{key} NX EX`** | Fast, TTL auto-release on crash, already required for chunk mode | Extra Redis dependency for single-item mode |
| **MySQL `busy` column** | No new infra; column exists in schema | Row lock contention; stale `busy=true` if worker dies without cleanup |
| **RabbitMQ exclusive consumer** | Built-in | One consumer per queue — conflicts with reconnect; harder to match PHP semantics |

## Decision

Use **Redis lease** as the primary mechanism:

```
Key:    bulk:lease:{processKey}
Value:  {workerID}          # hostname + pid or pod UID
TTL:    LEASE_TTL (default 300s, renewed every LEASE_RENEW/2)
Acquire: SET key value NX EX TTL
Renew:   EXPIRE key TTL if GET key == workerID
Release: DEL key if GET key == workerID
```

**Worker loop:**

1. Poll MySQL for `status = processing` (or consume fixed `BULK_PROCESS_KEY` from env for dev).
2. For each candidate key, try `Acquire`. Skip if held by another worker.
3. Run tmp-queue consume loop while renewing lease.
4. On queue drained or context cancel, `Release`.

**MySQL `busy` column:** optional mirror for observability (`busy=true` while lease held) — **not** the source of truth in v1.

## Consequences

**Positive**

- Crash-safe via TTL (lease expires, another worker can take over)
- Aligns with existing Redis usage for chunk mode
- No K8s pod isolation needed

**Negative**

- Brief duplicate window if TTL expires while worker is still processing (mitigate: renew interval ≪ TTL, extend TTL on activity)
- Requires Redis even for `chunk_size=1` deployments

**Rejected**

- MySQL-only lock — rejected as primary due to stale `busy` risk without heartbeat
- Pod-per-job — rejected per ADR 001

## Configuration

| Env | Default | Purpose |
|-----|---------|---------|
| `LEASE_TTL` | `300` | Seconds |
| `LEASE_RENEW_INTERVAL` | `60` | Heartbeat |
| `WORKER_ID` | `{hostname}-{pid}` | Lease value |

## Related

- Dual-run: do not run legacy pod + Go worker on the same key without cutover (see [deployment.md](../deployment.md))
