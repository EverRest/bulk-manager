package httptransport

import (
	"net/http"

	"m-bulk-manager-go/internal/transport/http/handler"
	"m-bulk-manager-go/internal/transport/http/middleware"
)

func NewRouter(deps handler.Deps) http.Handler {
	mux := http.NewServeMux()

	meta := handler.Meta{}
	bulk := handler.BulkProcess{Deps: deps}
	phase2 := meta.NotImplementedPhase2

	mux.HandleFunc("GET /{$}", meta.Root)
	mux.HandleFunc("GET /hostname", meta.Hostname)
	mux.HandleFunc("GET /version", meta.Version)
	mux.HandleFunc("GET /health/", meta.Health)
	mux.HandleFunc("GET /docs/openapi.yaml", meta.OpenAPIYAML)
	mux.HandleFunc("GET /api/documentation", meta.SwaggerUI)

	mux.HandleFunc("GET /v1/bulkProcesses", bulk.List)
	mux.HandleFunc("POST /v1/bulkProcesses", bulk.Create)
	mux.HandleFunc("GET /v1/bulkProcesses/{key}", bulk.Show)
	mux.HandleFunc("PUT /v1/bulkProcesses/{key}", bulk.Update)
	mux.HandleFunc("DELETE /v1/bulkProcesses/{key}", bulk.Destroy)
	mux.HandleFunc("GET /v1/bulkProcesses/{key}/errors", bulk.Errors)

	// Phase 2 — schedulables
	mux.HandleFunc("GET /v1/schedulables", phase2)
	mux.HandleFunc("GET /v1/schedulables/{id}", phase2)
	mux.HandleFunc("POST /v1/schedulables", phase2)
	mux.HandleFunc("PUT /v1/schedulables/{id}", phase2)
	mux.HandleFunc("PATCH /v1/schedulables/{id}", phase2)
	mux.HandleFunc("DELETE /v1/schedulables/{id}", phase2)
	mux.HandleFunc("GET /v1/schedulables/{schedulableServiceId}/endpoints", phase2)
	mux.HandleFunc("GET /v1/schedulables/{schedulableServiceId}/endpoints/{id}", phase2)
	mux.HandleFunc("POST /v1/schedulables/{schedulableServiceId}/endpoints", phase2)
	mux.HandleFunc("PUT /v1/schedulables/{schedulableServiceId}/endpoints/{id}", phase2)
	mux.HandleFunc("PATCH /v1/schedulables/{schedulableServiceId}/endpoints/{id}", phase2)
	mux.HandleFunc("DELETE /v1/schedulables/{schedulableServiceId}/endpoints/{id}", phase2)

	// Phase 2 — cronjobs
	mux.HandleFunc("GET /v1/cronjobs", phase2)
	mux.HandleFunc("GET /v1/cronjobs/{id}", phase2)
	mux.HandleFunc("POST /v1/cronjobs", phase2)
	mux.HandleFunc("PUT /v1/cronjobs/{id}", phase2)
	mux.HandleFunc("PATCH /v1/cronjobs/{id}", phase2)
	mux.HandleFunc("DELETE /v1/cronjobs/{id}", phase2)

	var h http.Handler = mux
	h = middleware.Logging(h)
	h = middleware.Recovery(h)
	return h
}
