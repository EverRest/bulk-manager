package api_test

import (
	"os"
	"regexp"
	"strings"
	"testing"

	"m-bulk-manager-go/api"
)

// Routes registered in internal/transport/http/router.go (method + path pattern).
var routerRoutes = []string{
	"GET /",
	"GET /hostname",
	"GET /version",
	"GET /health/",
	"GET /docs/openapi.yaml",
	"GET /api/documentation",
	"GET /v1/bulkProcesses",
	"POST /v1/bulkProcesses",
	"GET /v1/bulkProcesses/{key}",
	"PUT /v1/bulkProcesses/{key}",
	"DELETE /v1/bulkProcesses/{key}",
	"GET /v1/bulkProcesses/{key}/errors",
	"GET /v1/schedulables",
	"GET /v1/schedulables/{id}",
	"POST /v1/schedulables",
	"PUT /v1/schedulables/{id}",
	"PATCH /v1/schedulables/{id}",
	"DELETE /v1/schedulables/{id}",
	"GET /v1/schedulables/{schedulableServiceId}/endpoints",
	"GET /v1/schedulables/{schedulableServiceId}/endpoints/{id}",
	"POST /v1/schedulables/{schedulableServiceId}/endpoints",
	"PUT /v1/schedulables/{schedulableServiceId}/endpoints/{id}",
	"PATCH /v1/schedulables/{schedulableServiceId}/endpoints/{id}",
	"DELETE /v1/schedulables/{schedulableServiceId}/endpoints/{id}",
	"GET /v1/cronjobs",
	"GET /v1/cronjobs/{id}",
	"POST /v1/cronjobs",
	"PUT /v1/cronjobs/{id}",
	"PATCH /v1/cronjobs/{id}",
	"DELETE /v1/cronjobs/{id}",
}

func TestOpenAPICoversAllRouterRoutes(t *testing.T) {
	t.Parallel()

	spec := string(api.OpenAPIYAML)
	if spec == "" {
		t.Fatal("embedded OpenAPI spec is empty")
	}

	pathBlocks := extractYAMLPathBlocks(spec)
	if len(pathBlocks) == 0 {
		t.Fatal("no paths found in openapi.yaml")
	}

	for _, route := range routerRoutes {
		method, path, ok := strings.Cut(route, " ")
		if !ok {
			t.Fatalf("invalid route %q", route)
		}
		block, found := pathBlocks[path]
		if !found {
			t.Errorf("openapi.yaml missing path %q (router has %s)", path, route)
			continue
		}
		if !strings.Contains(block, strings.ToLower(method)+":") {
			t.Errorf("openapi.yaml path %q missing %s method (router has %s)", path, method, route)
		}
	}
}

func extractYAMLPathBlocks(spec string) map[string]string {
	pathLine := regexp.MustCompile(`(?m)^  (/[^\n]*):`)
	matches := pathLine.FindAllStringSubmatchIndex(spec, -1)
	if len(matches) == 0 {
		return nil
	}

	out := make(map[string]string, len(matches))
	for i, m := range matches {
		path := spec[m[2]:m[3]]
		start := m[1]
		end := len(spec)
		if i+1 < len(matches) {
			end = matches[i+1][0]
		}
		out[path] = spec[start:end]
	}
	return out
}

func TestMain(m *testing.M) {
	if len(api.OpenAPIYAML) == 0 {
		os.Exit(1)
	}
	os.Exit(m.Run())
}
