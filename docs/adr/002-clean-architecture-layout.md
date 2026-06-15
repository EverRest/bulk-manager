# ADR 002: Clean Architecture folder layout

**Status:** Accepted  
**Date:** 2026-06-11

## Context

The PHP codebase mixes HTTP controllers, Laravel events, Eloquent/DB facades, and domain logic across `app/`. The rewrite target is a long-lived microservice that must stay testable without booting infra.

## Decision

Organize code under `internal/` with dependency rule **transport → application → domain ← infrastructure**:

```
cmd/                  # entrypoints only
internal/
  bootstrap/          # composition root (wiring)
  config/
  domain/             # entities, value objects, domain services, repository interfaces
  application/        # use cases, ports, DTOs
  infrastructure/     # mysql, redis, rabbitmq, kubernetes adapters
  transport/          # http handlers, messaging consumer
pkg/                  # shared utilities (version, sanitize)
```

Business rules live in `domain/service` and `application/command`. Handlers decode JSON and call use cases — no business logic in transport.

## Consequences

**Positive**

- Domain and application layers are unit-testable with stubs (see Stage 9 tests)
- Layer layout documented in [go-architecture.md](../go-architecture.md)
- New integrations add adapters under `infrastructure/` without touching handlers

**Negative**

- More packages and files than a flat Go layout
- Bootstrap file grows as features are added; acceptable until graph warrants codegen (e.g. wire)

**Rejected alternatives**

- Single `internal/service` package mirroring Laravel — rejected (no layer enforcement)
- Microservices split (register API vs send API) — rejected (same deploy unit, unnecessary network hop)
