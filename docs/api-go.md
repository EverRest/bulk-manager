# Go API reference — m-bulk-manager-go

> **Stage 11 deliverable** — HTTP surface of the Go manager (`cmd/api`).  
> **Base URL:** `http://{host}:8012` (default `HTTP_ADDR=:8012`)

---

## Overview

| Property | Value |
|----------|-------|
| Bulk prefix | `/v1/bulkProcesses` |
| Content-Type (POST/PUT) | `application/x-www-form-urlencoded` |
| JSON responses | `application/json` |
| Auth | None on manager API (same as PHP BPS in trusted network) |
| Inform consumer | Embedded in `cmd/api` (not HTTP) — consumes `bulk.process` |

Phase 2 routes (`/v1/schedulables`, `/v1/cronjobs`) return **501 Not Implemented**.

---

## Meta routes

| Method | Path | Status | Body |
|--------|------|--------|------|
| GET | `/` | 200 | Service info JSON |
| GET | `/health/` | 200 | Health OK |
| GET | `/version` | 200 | `{ "version": "..." }` |
| GET | `/hostname` | 200 | Hostname string |

---

## Error envelope

```json
{
  "message": "not found",
  "errors": {}
}
```

| Status | When |
|--------|------|
| 400 | Invalid transition, parent not finished, invalid tag/key |
| 404 | Process not found |
| 422 | Validation (e.g. missing `key` on create) |
| 501 | Phase 2 routes |
| 500 | Unexpected error |

---

## Bulk processes

### `GET /v1/bulkProcesses`

List processes, newest first.

**Query params**

| Param | Type | Default | Description |
|-------|------|---------|-------------|
| `page` | int | 1 | Page number |
| `per_page` | int | 15 | Page size |
| `name` | string | — | Exact name filter |
| `svc` | string | — | Service acronym |
| `client_id` | int | — | Client scope |
| `event_id` | int | — | Event scope |
| `tags` | CSV | — | Any matching tag |

**Response:** 200 — paginated envelope

```json
{
  "current_page": 1,
  "last_page": 1,
  "path": "/v1/bulkProcesses",
  "from": 1,
  "to": 10,
  "per_page": 15,
  "total": 10,
  "data": [ { "key": "...", "status": "created", ... } ]
}
```

**Not implemented vs PHP:** none for bulk list/show (nested relations included; `?fields=` projection supported).

---

### `GET /v1/bulkProcesses/{key}`

**Response:** 200 — single process

```json
{
  "key": "a1b2c3d4e5f6...",
  "name": "import-users",
  "status": "processing",
  "chunk_size": 1,
  "svc": "wfa",
  "client_id": 1,
  "event_id": 42,
  "items": 100,
  "processed": 37,
  "failed": 2,
  "busy": false,
  "user_id": 99,
  "user_name": "Jane Doe",
  "user_email": "jane@example.com",
  "created_at": "2026-06-12T10:00:00Z",
  "updated_at": "2026-06-12T10:05:00Z"
}
```

**404** if key does not exist.

---

### `POST /v1/bulkProcesses`

Create a bulk process.

**Body:** form-urlencoded

| Field | Required | Default | Notes |
|-------|----------|---------|-------|
| `key` | **yes** | — | Primary key (MD5-like from WFA producer) |
| `items` | no | 0 | Total expected inform count |
| `status` | no | `created` | See [domain.md](./domain.md) |
| `chunk_size` | no | 1 | `>1` enables chunk mode |
| `svc` | no | — | Target acronym for chunk HTTP |
| `bulk_process_key` | no | — | Parent key for child pipeline |
| `name` | no | — | Max 45 chars |
| `user_id`, `user_email`, `user_name` | no | — | Initiator |
| `client_id`, `event_id` | no | — | Tenancy |
| `tags` | no | — | Repeatable form field |
| `process_user_notifications` | no | — | Repeatable user IDs |

**Go diff:** No K8s Pod spawn when `status=processing` on create.

**Response:** 200 — created entity  
**422** if `key` missing

**Example**

```bash
curl -s -X POST http://localhost:8012/v1/bulkProcesses \
  -H 'Content-Type: application/x-www-form-urlencoded' \
  -d 'key=abc123&items=10&svc=wfa&status=created'
```

---

### `PUT /v1/bulkProcesses/{key}`

Partial update. Only sent fields are applied.

**Body:** same fields as POST (form-urlencoded)

**Status transitions**

| Transition | Go behavior |
|------------|-------------|
| → `processing` from `created`/`paused` | Persist status; worker pool picks up queue |
| → `processing` with unfinished parent | **400** parent not finished |
| → `processing` from other states | Status reverted (no-op) |
| Other updates | Persist fields; live notification if configured |

**Go diff:** No Pod create/delete.

**Response:** 200 — updated entity  
**404** if key not found

**WFA typical flow**

```bash
# 1. Create
curl ... -d 'key=abc123&items=2&status=created'
# 2. Start (after messages published to bulk.tmp-{key})
curl ... -X PUT http://localhost:8012/v1/bulkProcesses/abc123 \
  -d 'status=processing'
```

---

### `DELETE /v1/bulkProcesses/{key}`

Delete process, cascade children, tags, notifications; delete tmp RabbitMQ bindings.

**Go diff:** No K8s Pod delete.

**Response:** 204  
**404** if not found

---

### `GET /v1/bulkProcesses/{key}/errors`

Paginated error/skipped logs from inform handler.

**Query:** `page`, `per_page` (default 15)

**Response:** 200

```json
{
  "current_page": 1,
  "total": 2,
  "data": [
    {
      "id": 1,
      "payload": "{\"id\":123}",
      "status": "failed",
      "message": "Validation error",
      "created_at": "...",
      "updated_at": "..."
    }
  ]
}
```

---

## Process status values

| Status | Meaning |
|--------|---------|
| `created` | Registered, not consuming |
| `processing` | Worker should consume `bulk.tmp-{key}` |
| `paused` | Can resume to `processing` |
| `finished` | All items reported via inform |
| `failed` | Terminal (reserved) |
| `killed` | Terminal (reserved) |

---

## Phase 2 (501)

All routes under `/v1/schedulables` and `/v1/cronjobs` return:

```json
{ "message": "not implemented", "errors": {} }
```

---

## WFA integration (downstream, not this service)

| Method | Service | Purpose |
|--------|---------|---------|
| POST | WFA | `/api/bulk/process/...` — starts bulk via `BulkProducer` |
| POST | WFA | `/api/bulk/consume` — single item (worker calls) |
| POST | WFA | `/api/bulk/consume/{tag}/tag` — chunk batch |

Configure WFA `config/services.php` → `bulkprocess.url` to point at this API.

---

## Local smoke test

```bash
APP_USE_MEMORY=true go run ./cmd/api   # no MySQL/RabbitMQ

curl -s http://localhost:8012/health/
curl -s -X POST http://localhost:8012/v1/bulkProcesses \
  -H 'Content-Type: application/x-www-form-urlencoded' \
  -d 'key=test1&items=1'
```

Production: `APP_USE_MEMORY=false` + MySQL, Redis, RabbitMQ — see [deployment.md](./deployment.md).

---

## OpenAPI / Swagger / Postman

See [api/README.md](../api/README.md).

| URL | Description |
|-----|-------------|
| `/api/documentation` | Swagger UI (embedded in API) |
| `/docs/openapi.yaml` | OpenAPI 3 YAML spec |

Postman: import `api/postman/m-bulk-manager.postman_collection.json` and `api/postman/local.postman_environment.json`.

---

## Related

- [sequences.md](./sequences.md) — end-to-end flows
- [deployment.md](./deployment.md) — env vars, K8s, cutover
- [parity-report.md](./parity-report.md) — behavioral gaps
