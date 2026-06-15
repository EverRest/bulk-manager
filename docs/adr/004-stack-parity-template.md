# ADR 004: Keep PHP infrastructure stack unchanged (template)

**Status:** Template — fill in for m-bulk-manager-go  
**Date:** 2026-06-12

## Context

`m-async-process-manager` and `m-async-process-runner` integrate with RabbitMQ, Redis, MySQL, Kubernetes, and downstream HTTP services (e.g. WFA `/api/bulk/consume`). Platform teams operate shared clusters with existing credentials, Helm secrets, and monitoring.

## Decision

The Go service **must not** introduce replacement infrastructure unless explicitly approved in a new ADR:

| Component | PHP (current) | Go (target) | Change? |
|-----------|---------------|-------------|---------|
| HTTP API | Lumen + Apache | Go HTTP server | Implementation only |
| Async messaging | RabbitMQ (`bulk.process`, `bulk.tmp-{key}`) | RabbitMQ | Same queues & per-key topology |
| Progress inform | `bulk.process` queue | Same | — |
| Chunk staging | Redis lists (chunk mode) | Redis | Same key semantics |
| State DB | MySQL (`bulk` database) | MySQL | Same schema |
| Job execution | K8s Pod per process key | K8s Pod (or ADR-approved alternative) | TBD |
| Service discovery | K8s labels `wiz-name-id` | Same | — |
| Scheduled jobs | K8s CronJob + MySQL registry | Deferred (Phase 2) | TBD |
| Notifications | HTTP → live notifications | Same URL contract | — |
| Logging | stdout / audit | stdout JSON (`slog`) | — |

Integration contracts are documented in [integrations.md](../integrations.md).

## Consequences

**Positive**

- Dual-run and blue/green cutover without new infra provisioning
- WFA and other producers keep using `BulkProducer` / same manager API during migration
- Existing runbooks (queue names, pod naming `m-async-process-runner-{key}`) largely apply

**Negative**

- K8s pod-per-job complexity carries into Go unless explicitly simplified (separate ADR)
- Must port `bulk-process-library` behavior exactly for per-key RabbitMQ bindings

**Rejected alternatives**

- Replace RabbitMQ with Kafka/BullMQ — requires platform approval and WFA client changes
- Replace K8s pods with long-running worker pool — breaking change for resource isolation per job
