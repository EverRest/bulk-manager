# Sequence diagrams — m-bulk-manager-go

> **Stage 11 deliverable** — end-to-end flows for operators and integrators.  
> **Architecture:** [go-architecture.md](./go-architecture.md) · **ADR 001:** [adr/001-simplified-architecture.md](./adr/001-simplified-architecture.md)

---

## 1. Create bulk process (WFA → manager)

```mermaid
sequenceDiagram
    participant U as User / WFA UI
    participant W as WFA
    participant P as BulkProducer
    participant M as cmd/api
    participant DB as MySQL

    U->>W: Bulk action (e.g. reserve applicants)
    W->>P: create(key, items, client_id, ...)
    P->>M: POST /v1/bulkProcesses (status=created)
    M->>DB: INSERT bulk_processes
    M-->>P: 200 { key, status: created }
    P->>P: declare bulk.tmp-{key}
    loop each item
        P->>P: publish JSON to bulk.tmp-{key}
    end
    W->>M: PUT /v1/bulkProcesses/{key} (status=processing)
    M->>DB: UPDATE status=processing
    Note over M: No K8s Pod (Go diff)
    M-->>W: 200
```

---

## 2. Single-item consume (chunk_size ≤ 1)

```mermaid
sequenceDiagram
    participant Q as bulk.tmp-{key}
    participant W as cmd/worker
    participant L as Redis lease
    participant S as WFA /api/bulk/consume
    participant I as bulk.process
    participant A as cmd/api inform goroutine
    participant DB as MySQL

    W->>L: SET bulk:lease:{key} NX EX
    W->>Q: consume message
    Q-->>W: BulkMessage JSON
    W->>S: POST /api/bulk/consume (Bearer)
    S-->>W: { status: success }
    W->>I: publish inform { key, logs:[{status:0}] }
    I->>A: deliver message
    A->>DB: processed++, save
    A->>I: ACK
    Note over W,L: Lease renewed periodically
```

---

## 3. Chunk consume (chunk_size > 1)

```mermaid
sequenceDiagram
    participant Q as bulk.tmp-{key}
    participant W as cmd/worker
    participant R as Redis list {tag}
    participant S as WFA /consume/{tag}/tag
    participant I as bulk.process
    participant A as cmd/api

    loop until queue empty
        W->>Q: prefetch N messages
        loop each message
            W->>R: RPUSH {tag} body
        end
        W->>S: POST .../consume/{tag}/tag
        S->>R: LRANGE {tag}
        S-->>W: { logs: [...] }
        W->>I: inform logs batch
        I->>A: ProcessInform
        W->>R: DEL {tag}
        Note over W,Q: On HTTP fail: NACK, requeue
    end
```

---

## 4. Finish process

```mermaid
sequenceDiagram
    participant A as cmd/api inform
    participant UC as ProcessInformUseCase
    participant DB as MySQL
    participant RMQ as RabbitMQ admin
    participant C as StartEligibleChildren

    A->>UC: Execute(inform msg)
    UC->>DB: processed += len(logs)
    alt items === processed
        UC->>DB: status = finished
        UC->>RMQ: delete bulk.tmp-{key} queue+exchange
        UC->>C: start children (created/paused)
        loop each child
            C->>DB: child status = processing
        end
    end
```

---

## 5. Parent / child pipeline

```mermaid
sequenceDiagram
    participant W as WFA
    participant M as cmd/api
    participant DB as MySQL
    participant WK as cmd/worker

    W->>M: POST parent (items=100, status=created)
    W->>M: POST child (bulk_process_key=parent, status=created)
    W->>M: PUT parent status=processing
    WK->>WK: consume parent queue until finished
    Note over M: Inform sets parent finished
    M->>DB: child status → processing
    WK->>WK: lease + consume child queue
```

**Rule:** Child may enter `processing` only when parent is `finished`.

---

## 6. API process shutdown (graceful)

```mermaid
sequenceDiagram
    participant K as Kubernetes
    participant M as cmd/api
    participant H as HTTP server
    participant I as Inform consumer

    K->>M: SIGTERM
    M->>M: cancel context
    M->>H: Shutdown (10s timeout)
    M->>I: stop consume loop
    M->>M: close MySQL, Redis, RabbitMQ
```

Worker (`cmd/worker`) releases Redis lease on context cancel.

---

## 7. Cutover from PHP (dual-run avoidance)

```mermaid
flowchart TD
    A[Deploy Go API + Worker] --> B[Configure WFA bulkprocess URL]
    B --> C[Stop PHP rabbitmq:listen]
    C --> D[Stop PHP runner pods]
    D --> E[Verify single inform consumer]
    E --> F[Smoke bulk action]
    F --> G{processed counts OK?}
    G -->|yes| H[Decommission PHP manager/runner]
    G -->|no| I[Rollback WFA URL + restart PHP]
```

See [parity-report.md](./parity-report.md#cutover-checklist) for full checklist.

---

## Related

- [api-go.md](./api-go.md) — HTTP reference
- [deployment.md](./deployment.md) — runtime topology
- [integrations.md](./integrations.md) — queue/message contracts
