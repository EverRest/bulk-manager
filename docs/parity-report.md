# Parity report — PHP bulk platform vs m-bulk-manager-go

> **Stage 10 deliverable** — behavioral audit for cutover decisions.  
> **Date:** 2026-06-12

---

## Executive summary

| Area | Verdict | Notes |
|------|---------|-------|
| Bulk REST API (`/v1/bulkProcesses`) | **Match** | Same paths, form body, pagination envelope |
| MySQL schema | **Match** | Unchanged tables/columns |
| RabbitMQ topology | **Match** | `bulk.process`, per-key `bulk.tmp-{key}` |
| Inform JSON | **Match** | `key`, `type`, `logs[]` with status 0/1/2 |
| WFA consume HTTP | **Match** | Bearer auth, single + chunk endpoints |
| Redis chunk staging | **Match** | RPUSH by consumer tag, DEL on success |
| Progress / finish logic | **Match** | Counters, errors, finish, child start, queue cleanup |
| Runtime orchestration | **Intentional diff** | Worker pool + Redis lease vs K8s pod-per-job |
| Service discovery | **Intentional diff** | Env + `schedulable_services` vs K8s Service list |
| Schedulables / CronJobs API | **Deferred (P2)** | Routes return 501 |
| Pod delete on finish/inform | **Intentional diff** | Removed per ADR 001 |
| Live notifications | **Match** | POST `/submit` on create, update, delete, inform (progress + finished) |
| Health / meta routes | **Match** | `/health/`, `/version`, `/hostname` |

**Recommendation:** Safe for bulk-only cutover after Stage 12 CI/deploy tooling and manual WFA smoke test on staging.

---

## Intentional diffs (ADR 001)

| PHP behavior | Go v1 behavior | Severity |
|--------------|----------------|----------|
| `BulkProcess::process()` spawns K8s Pod on `processing` | Status persisted only; worker pool consumes queue | **Expected** — ops must run `cmd/worker` Deployment |
| Runner `Kubernetes::getUriByAcronym()` | `ServiceRegistry`: `SERVICE_*_URL` → MySQL `schedulable_services` | **Expected** — configure env or DB rows |
| Inform handler deletes runner Pod | No pod delete | **Expected** |
| Update away from `processing` kills Pod | Not implemented (no pod) | **Low** — worker stops via lease TTL / queue drain |
| One runner pod per key (isolation) | Shared worker replicas + Redis lease | **Medium** — verify lease under load before prod |
| `rabbitmq:listen` separate supervisord process | Embedded goroutine in `cmd/api` | **Expected** — disable PHP listener on cutover |
| `busy` column | Not used as lock source (Redis lease) | **Low** — column unused in PHP too |

---

## API route parity

| Route | PHP | Go | Status |
|-------|-----|-----|--------|
| `GET /v1/bulkProcesses` | List + filters | List + filters | Match |
| `POST /v1/bulkProcesses` | Create | Create | Match |
| `GET /v1/bulkProcesses/{key}` | Show | Show | Match |
| `PUT /v1/bulkProcesses/{key}` | Update + `process()` | Update (no K8s) | Match* |
| `DELETE /v1/bulkProcesses/{key}` | Destroy + cascade | Destroy + cascade | Match* |
| `GET /v1/bulkProcesses/{key}/errors` | Paginated errors | Paginated errors | Match |
| `GET /health/` | Health script | 200 OK | Match |
| Schedulables / CronJobs | Full CRUD | 501 Not Implemented | Gap (P2) |

\*Intentional: no Pod side effects.

### Request/response notes

- **Content-Type:** `application/x-www-form-urlencoded` on POST/PUT (WFA `BulkProducer` parity).
- **Validation:** missing `key` on create → 422.
- **Error envelope:** `{ "message", "errors" }`.
- **Field projection (`fields` query):** implemented — comma-separated whitelist (PHP parity).

---

## Inform message parity

| Field | PHP | Go | Status |
|-------|-----|-----|--------|
| `key` | process key | process key | Match |
| `type` | `inform` | `inform` | Match |
| `logs[].status` | 0 / 1 / 2 | 0 / 1 / 2 | Match |
| `logs[].message` | truncated 255 | truncated 255 | Match |
| `logs[].payload` | string/JSON | string/JSON | Match |
| `inform_chunk` type | Library only, unused | Not implemented | N/A |
| Always ACK | Yes | Yes | Match |
| Reconnect delay | 5s | 5s | Match |

### Finish side effects (when `items === processed`)

| Step | PHP | Go |
|------|-----|-----|
| Set `status = finished` | Yes | Yes |
| `deleteBindings()` tmp queue | Yes | Yes |
| Start child processes | Yes (`booted` hook) | Yes (`StartEligibleChildren`) |
| Delete runner Pod | Yes | **No** (ADR 001) |

---

## Worker / runner parity

| Behavior | PHP runner | Go worker | Status |
|----------|------------|-----------|--------|
| Tmp queue name | `bulk.tmp-{key}` | `pkg/bulkprocess.TmpQueueName` | Match |
| Single-item consume | `BulkConsumer::listen` | `ItemListener` | Match |
| Chunk consume | `BulkChunkConsumer` + Redis | `ChunkListener` + `ChunkStore.Push` | Match |
| Chunk HTTP | `POST .../consume/{tag}/tag` | Same | Match |
| Item HTTP | `POST .../consume` + JSON body | Same | Match |
| Bearer secret | `BULK_PROCESS_SECRET` | `BULK_PROCESS_SECRET` | Match |
| Thinking time | `usleep` before HTTP | `BULK_PROCESS_THINKING_TIME` | Match |
| Item ack | Always after inform | Always after handler | Match |
| Chunk ack on HTTP fail | Nack + requeue | Nack + requeue | Match |
| Chunk ack on success | Multiple ack | Multiple ack | Match |
| Request timeout | 10800s | 10800s | Match |
| Single-key dev mode | Pod env `BULK_PROCESS_KEY` | Env `BULK_PROCESS_KEY` | Match |
| Duplicate consumer guard | One pod per key | Redis lease NX | Match (different mechanism) |

---

## Gaps before production

> **See also:** [debt.md](./debt.md) — living tracker (updated 2026-06-12).

| Gap | Severity | Mitigation |
|-----|----------|------------|
| Staging WFA smoke not recorded in repo | **High** | `make up-app && make smoke`; real bulk on staging |
| Dual-run same key (PHP pod + Go worker) | **High** | Cutover checklist: one consumer per key |
| Dual inform consumer (PHP + Go API) | **High** | Disable PHP `rabbitmq:listen` when Go API live |
| Redis lease under load not verified | **Medium** | Load test; monitor `bulk:lease:*` |
| No automated docker-compose E2E in CI (default) | **Medium** | `integration` job on main; manual on MR |
| Test coverage below 80% target | **Medium** | Raise `.coverage-min` incrementally (CI gate at 32%) |
| Schedulables API + K8s polling | **Low (P2)** | Keep PHP manager or GitOps for cron |
| MySQL `busy` observability | **Low** | Optional mirror in future ADR |
| Worker HPA | **Low** | Helm template added (`worker.autoscaling.enabled`); wire custom metric in prod |

---

## Automated test coverage (Stage 10)

| Test suite | Command | Scope |
|------------|---------|-------|
| Unit + HTTP router | `go test ./...` | Domain, use cases, routes (memory) |
| E2E pipeline | `go test -tags=e2e ./test/e2e/...` | Create → processing → inform → finished; errors; parent/child; HTTP + worker inform bridge |

Manual staging checklist: see [parity-report.md](./parity-report.md#cutover-checklist).

---

## Cutover checklist

1. Deploy Go API + Worker with same MySQL/RabbitMQ/Redis as PHP manager.
2. Set `SERVICE_WFA_URL` (or populate `schedulable_services`).
3. Set `BULK_PROCESS_SECRET` to match WFA config.
4. Scale worker Deployment; verify lease in Redis (`bulk:lease:*`).
5. **Stop** PHP `rabbitmq:listen` and runner pods for migrated keys.
6. Point WFA `bulkprocess` URL to Go API.
7. Run small bulk action; verify `processed`/`failed` and `finished` in MySQL.
8. Monitor duplicate processing (should not occur with lease).

---

## Related

- [go-architecture.md](./go-architecture.md) — target design
