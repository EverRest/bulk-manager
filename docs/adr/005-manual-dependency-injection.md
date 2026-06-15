# ADR 005: Manual constructor injection in bootstrap

**Status:** Accepted  
**Date:** 2026-06-11

## Context

The service has two entrypoints (API, runner) sharing infrastructure adapters (MySQL, Redis, RabbitMQ, Kubernetes). Dependencies must be explicit for testing and to avoid global state.

## Decision

Use **manual wiring** in `internal/bootstrap/`:

- `bootstrap.NewAPI(cfg)` builds infra via `infrastructure.New(cfg)`, constructs use cases, passes them to HTTP handlers and inform consumer
- `bootstrap.NewRunner(cfg)` builds runner consume loop and target-service HTTP client
- Use cases receive interfaces (`repository.BulkProcessRepository`, `port.PodOrchestrator`, etc.)

No DI framework at launch. Optional future: `google/wire` if the graph exceeds ~15 constructors.

## Consequences

**Positive**

- Compile-time visibility of dependency graph
- Tests inject stubs without framework magic (`internal/application/stub/`)
- No code generation step in CI for wiring

**Negative**

- Bootstrap files grow with each new port
- Refactoring constructor signatures touches bootstrap + tests

**Rejected alternatives**

- Service locator / global singletons — rejected (hard to test, hides dependencies)
- Full framework (Fx, dig) — rejected for initial migration scope
