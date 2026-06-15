# Deployment guide — m-bulk-manager-go

> Build, Compose, Helm, and CI tooling.
> **Parity / cutover:** [parity-report.md](./parity-report.md)

---

## Runtime topology

```
                    ┌─────────────────────────────────────┐
                    │  Deployment: m-bulk-manager-api     │
                    │  cmd/api                              │
                    │  • HTTP :8012                         │
                    │  • bulk.process consumer (goroutine)  │
                    └──────────┬────────────────────────────┘
                               │ MySQL, RabbitMQ publish (inform)
                               ▼
┌──────────┐    bulk.tmp-{key}    ┌─────────────────────────────────────┐
│   WFA    │ ──────────────────► │  Deployment: m-bulk-manager-worker   │
│ producer │                      │  cmd/worker (replicas N, HPA)       │
└──────────┘                      │  • Redis lease per key              │
       ▲                          │  • POST WFA /api/bulk/consume       │
       └──────────────────────────┘
                               │
                    bulk.process (inform)
                               │
                               ▼
                    API inform goroutine → MySQL
```

**One container image, two commands** (Stage 12 Dockerfile):

| Binary | K8s Deployment | Command |
|--------|----------------|---------|
| API | `m-bulk-manager-api` | `/usr/local/bin/m-bulk-manager-api` |
| Worker | `m-bulk-manager-worker` | `/usr/local/bin/m-bulk-manager-worker` |

**Not used in Go path:** per-job runner Pods, K8s Service list on consume path.

---

## Build (local)

```bash
make build              # go build ./...
make docker-build       # docker build -t m-bulk-manager-go:local .
make test               # unit tests
make test-e2e           # build tag e2e
make coverage           # HTML report in build/coverage/
```

---

## Make targets (quick reference)

| Target | Description |
|--------|-------------|
| `make env` | Copy `.env.example` → `.env` |
| `make up` | Infra only (mysql, redis, rabbitmq) |
| `make up-app` | Infra + api + worker + mock-wfa |
| `make down` | Stop compose stack |
| `make wait-infra` | Wait for infra healthchecks |
| `make wait-api` | Wait for `GET /health/` |
| `make smoke` | wait-api + curl smoke tests |
| `make test-integration` | up-app → wait-api → smoke |
| `make dev-api` | Infra up + `go run ./cmd/api` on host |
| `make dev-worker` | `go run ./cmd/worker` on host |
| `make scale-workers N=3` | Scale worker replicas in compose |
| `make coverage-cobertura` | Cobertura XML for CI/Sonar/Codecov |
| `make install-hooks` | Enable `.githooks/pre-commit` |

Compose profiles: `infra` (default with `make up`), `app` (API + worker). Schema is applied automatically via `docker/init/mysql/01-schema.sql`.

---

## Environment variables

Copy [.env.example](../.env.example). All vars read at startup via `config.Load()`.

### App

| Variable | Default | Used by | Description |
|----------|---------|---------|-------------|
| `APP_NAME` | `m-bulk-manager-go` | both | Service name in logs |
| `APP_ENV` | `local` | both | Environment label |
| `HTTP_ADDR` | `:8012` | api | Listen address |
| `LOG_LEVEL` | `info` | both | `debug`, `info`, `warn`, `error` |
| `APP_USE_MEMORY` | `false` | api | `true` = in-memory (dev/tests only) |

### MySQL

| Variable | Default | Used by |
|----------|---------|---------|
| `DB_HOST` | `127.0.0.1` | api, worker |
| `DB_PORT` | `3306` | api, worker |
| `DB_DATABASE` | `bulk` | api, worker |
| `DB_USERNAME` | `root` | api, worker |
| `DB_PASSWORD` | `` | api, worker |

Schema: unchanged from legacy manager migrations (see [domain.md](./domain.md)).

### Redis

| Variable | Default | Used by | Purpose |
|----------|---------|---------|---------|
| `REDIS_HOST` | `127.0.0.1` | api*, worker | Chunk lists + lease |
| `REDIS_PORT` | `6379` | api*, worker | |
| `REDIS_PASSWORD` | `` | api*, worker | |

\*API connects to Redis when `APP_USE_MEMORY=false` (shared infra bootstrap).

### RabbitMQ

| Variable | Default | Purpose |
|----------|---------|---------|
| `RABBITMQ_HOST` | `127.0.0.1` | Broker host |
| `RABBITMQ_PORT` | `5672` | Broker port |
| `RABBITMQ_USER` / `RABBITMQ_PASSWORD` | `guest` | Credentials |
| `RABBITMQ_VHOST` | `/` | VHost |
| `RABBITMQ_QUEUE` | `bulk.process` | Inform queue (API consumer) |
| `RABBITMQ_EXCHANGE` | `bulk.process.topic` | Inform exchange |
| `RABBITMQ_BULKTMP_QUEUE` | `bulk.tmp` | Tmp queue prefix |
| `RABBITMQ_BULKTMP_EXCHANGE` | `bulk.tmp.topic` | Tmp exchange prefix |

Per-key suffix: `bulk.tmp-{key}`, `bulk.tmp.topic-{key}` — see 

### Worker / WFA outbound

| Variable | Default | Used by | Description |
|----------|---------|---------|-------------|
| `WORKER_ID` | `{hostname}-{pid}` | worker | Redis lease value |
| `BULK_PROCESS_KEY` | `` | worker | Fixed key dev mode; empty = poll DB |
| `BULK_PROCESS_CHUNK` | `1` | worker | Dev mode chunk size |
| `BULK_PROCESS_SVC` | `wfa` | worker | Dev mode svc acronym |
| `BULK_PROCESS_SECRET` | `` | worker | Bearer token for WFA consume |
| `BULK_PROCESS_THINKING_TIME` | `0` | worker | Seconds sleep before each HTTP call |
| `WORKER_POLL_INTERVAL_SEC` | `5` | worker | Pool mode poll interval |
| `SERVICE_{ACRONYM}_URL` | — | worker | Static URL map, e.g. `SERVICE_WFA_URL=http://wfa:8000` |

### Lease (ADR 003)

| Variable | Default | Description |
|----------|---------|-------------|
| `LEASE_TTL` | `300` | Lease TTL seconds |
| `LEASE_RENEW_INTERVAL` | `60` | Renew heartbeat seconds |
| `LEASE_KEY_PREFIX` | `bulk:lease:` | Redis key prefix |

### Notifications

| Variable | Default | Used by |
|----------|---------|---------|
| `LIVE_NOTIFICATION_URL` | `` | api | m-live-notifications base URL; empty = disabled |

---

## Local development

### One-command stack

```bash
cp .env.example .env
make up-app          # build image + start full stack
make smoke           # curl health + bulk lifecycle
```

### Infra only + host binaries

```bash
make up              # mysql, redis, rabbitmq
make wait-infra
make dev-api         # terminal 1
make dev-worker      # terminal 2
```

MySQL schema is auto-loaded from `docker/init/mysql/01-schema.sql` on first volume init. For an existing volume, run migrations manually or `make clean-volumes` then `make up`.

### Memory mode (no docker)

```bash
APP_USE_MEMORY=true go run ./cmd/api
```

Worker requires real infra (`APP_USE_MEMORY=false`).

---

## Kubernetes

### Helm chart

Chart skeleton: `helm/m-bulk-manager-go/` — API Deployment, Worker Deployment, Service, Secret. Adjust `values.yaml` image registry and secrets before deploy.

```bash
helm upgrade --install bulk-manager ./helm/m-bulk-manager-go \
  --set secrets.dbPassword=... \
  --set secrets.rabbitmqPassword=...
```

### API Deployment (sketch)

```yaml
spec:
  replicas: 2
  template:
    spec:
      containers:
        - name: api
          image: registry/m-bulk-manager-go:latest
          command: ["/usr/local/bin/m-bulk-manager-api"]
          ports:
            - containerPort: 8012
          envFrom:
            - secretRef: { name: bulk-manager-env }
          livenessProbe:
            httpGet: { path: /health/, port: 8012 }
            initialDelaySeconds: 10
            periodSeconds: 15
          readinessProbe:
            httpGet: { path: /health/, port: 8012 }
            initialDelaySeconds: 5
            periodSeconds: 10
          lifecycle:
            preStop:
              exec:
                command: ["/bin/sh", "-c", "sleep 5"]
```

**Graceful shutdown:** SIGTERM → cancel inform goroutine → HTTP `Shutdown` (10s) → close pools.

**Important:** Only **one active inform consumer per RabbitMQ vhost** (or use competing consumer with idempotent inform — not recommended during cutover).

### Worker Deployment

```yaml
spec:
  replicas: 3   # HPA on queue depth (Stage 12)
  template:
    spec:
      containers:
        - name: worker
          image: registry/m-bulk-manager-go:latest
          command: ["/usr/local/bin/m-bulk-manager-worker"]
          env:
            - name: BULK_PROCESS_SECRET
              valueFrom: { secretKeyRef: { name: bulk-secrets, key: wfa-bulk-secret } }
            - name: SERVICE_WFA_URL
              value: "http://wfa.default.svc.cluster.local:80"
          # No HTTP probes — process is long-running; use logs + lease metrics
```

**HPA suggestion:** scale on RabbitMQ queue depth (sum of `bulk.tmp-*` messages) or custom metric `bulk_processing_keys_count`.

**No** `pod.yaml` / per-key Job template in Go path.

---

## Health checks

| Check | Endpoint | Notes |
|-------|----------|-------|
| Liveness | `GET /health/` | API only |
| Readiness | `GET /health/` | Does not verify MySQL/RabbitMQ (Stage 12 may add deep check) |
| Inform consumer | RabbitMQ mgmt | Consumer on `bulk.process` — same as PHP `checkHealth.sh` |
| Worker | Redis `KEYS bulk:lease:*` | Optional ops metric |

---

## Scaling guidelines

| Component | Scale when | Max risk |
|-----------|------------|----------|
| API | HTTP latency, CPU | Duplicate inform if >1 consumer same queue without coordination |
| Worker | Tmp queue depth, processing keys | Duplicate consume if lease fails — monitor `LEASE_TTL` |

**Lease:** One worker per key at a time ([ADR 003](./adr/003-worker-lease.md)).

---

## Dual-run / cutover checklist

1. Deploy Go API + Worker to staging with production-like env.
2. Set `SERVICE_WFA_URL` or populate `schedulable_services`.
3. Match `BULK_PROCESS_SECRET` with WFA `config/services.php`.
4. Point WFA `bulkprocess.url` to Go API.
5. **Stop** PHP `rabbitmq:listen` (supervisord).
6. **Stop** PHP runner pods / prevent new Pod spawns.
7. Verify only Go worker holds `bulk:lease:{key}` keys.
8. Run small bulk job; confirm MySQL `processed` / `finished`.
9. Production cutover; keep PHP manager read-only rollback path for 24h.

Full detail: [parity-report.md#cutover-checklist](./parity-report.md#cutover-checklist).

---

## Observability

- **Logs:** structured JSON/text to stdout (`slog`); include `bulk_process_key` in worker/inform paths.
- **Metrics (recommended):** inform lag, lease count, tmp queue depth, WFA consume latency.
- **Tracing:** optional OpenTelemetry (not in v1).

---

## Related

- [api-go.md](./api-go.md) — HTTP reference
- [sequences.md](./sequences.md) — flow diagrams
- [parity-report.md](./parity-report.md) — cutover checklist
