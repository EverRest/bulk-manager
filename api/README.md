# OpenAPI / Swagger / Postman

Machine-readable API contract for m-bulk-manager-go. Aligned with PHP manager [`v1.json`](../../m-async-process-manager/storage/app/documentation/v1.json) and [api-go.md](../docs/api-go.md).

| File | Purpose |
|------|---------|
| [openapi.yaml](./openapi.yaml) | OpenAPI 3.0 source of truth |
| [openapi.json](./openapi.json) | JSON export (optional, `make openapi-json`) |
| [postman/m-bulk-manager.postman_collection.json](./postman/m-bulk-manager.postman_collection.json) | Postman collection |
| [postman/local.postman_environment.json](./postman/local.postman_environment.json) | Local environment (`baseUrl`, `bulkProcessKey`) |

## View documentation

### From a running API (PHP parity routes)

| URL | Description |
|-----|-------------|
| [http://localhost:8012/api/documentation](http://localhost:8012/api/documentation) | Swagger UI (embedded in API) |
| [http://localhost:8012/docs/openapi.yaml](http://localhost:8012/docs/openapi.yaml) | Raw OpenAPI spec |

```bash
make dev-api
open http://localhost:8012/api/documentation
```

### Standalone Swagger UI (Docker)

```bash
make swagger-ui
open http://localhost:${SWAGGER_UI_PORT:-8081}
```

## Postman

1. Import **Collection**: `api/postman/m-bulk-manager.postman_collection.json`
2. Import **Environment**: `api/postman/local.postman_environment.json`
3. Run **Bulk processes → Create bulk process** — saves `bulkProcessKey` for follow-up requests
4. With full stack: `make up-app`, then run **Start processing**

## Export JSON

```bash
make openapi-json   # requires PyYAML (pip install pyyaml)
```

## Validate

- `go test ./api/...` — OpenAPI covers all router routes
- [Swagger Editor](https://editor.swagger.io/) — paste `openapi.yaml`

Go-specific differences are documented in the spec `info.description` and [parity-report.md](../docs/parity-report.md).

**PHP parity:** List/show/create responses include `tags`, `process_notifications`, and `process_notification_users` (aligned with PHP `ProcessResource`). POST/PUT accept `application/json` as in PHP Swagger — see Postman folder **PHP parity (JSON body)**.
