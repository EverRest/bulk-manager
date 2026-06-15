# ADR 001: Simplified architecture — worker pool, no runtime K8s API

**Status:** Accepted (target for v1 Go rewrite)  
**Date:** 2026-06-12  
**Context:** Worker pool simplification for v1 Go rewrite (see [go-architecture.md](../go-architecture.md)).

## Context

PHP bulk platform uses:

- Manager creating **one Kubernetes Pod per bulk process key**
- Runner resolving target services via **Kubernetes API list** on the consume path
- Two repositories sharing `bulk-process-library`

This adds apiserver load, RBAC complexity, and pod lifecycle coupling to business state.

## Decision

For **m-bulk-manager-go v1**:

1. **Single repository** with `cmd/api` (manager) and `cmd/worker` (runner pool).
2. **No Kubernetes client** in the worker; target URLs from config and/or MySQL `schedulable_services`.
3. **No Pod create/delete** in the API on status transitions — workers consume existing `bulk.tmp-{key}` queues.
4. **Fixed worker Deployment** scaled by queue depth (HPA), with **lease** per key to avoid duplicate consumers.
5. **Schedulables and CronJobs** deferred to phase 2 (may remain on PHP or move to GitOps).

**Unchanged:** RabbitMQ per-key topology, MySQL schema, Redis chunk mode, WFA HTTP consume contract, manager REST API for bulk processes.

## Consequences

**Positive**

- Removes hot-path K8s list and pod scheduling from bulk throughput
- Simpler security model for worker pods
- Aligns with m-communication-sender-go pattern (fewer moving parts than PHP)
- One module for shared queue/client code (`pkg/bulkprocess`)

**Negative**

- Weaker per-job isolation (shared worker process)
- Breaking change vs PHP if ops relied on pod-per-job resource limits
- Requires lease design so two workers never consume the same key
- Schedulers not in v1 scope

**Rejected alternatives**

- **Full PHP parity** (pod-per-job + K8s discovery) — rejected as default; document in parity-report if needed for transition
- **Two Go repositories** — rejected; deployment split does not require repo split

## Supersedes

Nothing yet. If pod-per-job is required for a specific client, add ADR 00X with exception scope.
