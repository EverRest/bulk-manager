package httptransport_test

import (
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"

	"m-bulk-manager-go/internal/bootstrap"
	httptransport "m-bulk-manager-go/internal/transport/http"
	"m-bulk-manager-go/internal/transport/http/handler"
)

func testRouter() http.Handler {
	mem := bootstrap.NewMemory()
	return httptransport.NewRouter(handler.Deps{
		CreateBulkProcess: mem.Create,
		UpdateBulkProcess: mem.Update,
		DeleteBulkProcess: mem.Delete,
		GetBulkProcess:    mem.GetBulkProcess,
		ListBulkProcesses: mem.ListBulkProcesses,
		ListErrors:        mem.ListErrors,
	})
}

func TestBulkProcessRoutesExist(t *testing.T) {
	tests := []struct {
		method string
		path   string
		body   string
		want   int
	}{
		{"GET", "/v1/bulkProcesses", "", http.StatusOK},
		{"POST", "/v1/bulkProcesses", "", http.StatusUnprocessableEntity},
		{"POST", "/v1/bulkProcesses", formBody("key", "abc", "items", "1"), http.StatusOK},
		{"GET", "/v1/bulkProcesses/abc", "", http.StatusNotFound},
		{"PUT", "/v1/bulkProcesses/abc", formBody("status", "processing"), http.StatusNotFound},
		{"DELETE", "/v1/bulkProcesses/abc", "", http.StatusNotFound},
		{"GET", "/v1/bulkProcesses/abc/errors", "", http.StatusNotFound},
		{"GET", "/v1/schedulables", "", http.StatusNotImplemented},
		{"GET", "/v1/cronjobs", "", http.StatusNotImplemented},
		{"GET", "/health/", "", http.StatusOK},
		{"GET", "/docs/openapi.yaml", "", http.StatusOK},
		{"GET", "/api/documentation", "", http.StatusOK},
	}

	for _, tc := range tests {
		t.Run(tc.method+" "+tc.path, func(t *testing.T) {
			h := testRouter()
			var req *http.Request
			if tc.body != "" {
				req = httptest.NewRequest(tc.method, tc.path, strings.NewReader(tc.body))
				req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
			} else {
				req = httptest.NewRequest(tc.method, tc.path, nil)
			}
			rec := httptest.NewRecorder()
			h.ServeHTTP(rec, req)
			if rec.Code != tc.want {
				t.Fatalf("status %d want %d body=%s", rec.Code, tc.want, rec.Body.String())
			}
		})
	}
}

func TestBulkProcessFieldsProjection(t *testing.T) {
	h := testRouter()
	create := httptest.NewRequest(http.MethodPost, "/v1/bulkProcesses", strings.NewReader(formBody("key", "fld-1", "items", "1")))
	create.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, create)
	if rec.Code != http.StatusOK {
		t.Fatalf("create: %d %s", rec.Code, rec.Body.String())
	}

	req := httptest.NewRequest(http.MethodGet, "/v1/bulkProcesses/fld-1?fields=key,status,processed", nil)
	rec = httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("show: %d %s", rec.Code, rec.Body.String())
	}
	body := rec.Body.String()
	if !strings.Contains(body, `"key":"fld-1"`) || !strings.Contains(body, `"processed"`) {
		t.Fatalf("body: %s", body)
	}
	if strings.Contains(body, `"items"`) {
		t.Fatalf("items should be omitted: %s", body)
	}

	bad := httptest.NewRequest(http.MethodGet, "/v1/bulkProcesses/fld-1?fields=not_allowed", nil)
	rec = httptest.NewRecorder()
	h.ServeHTTP(rec, bad)
	if rec.Code != http.StatusUnprocessableEntity {
		t.Fatalf("invalid fields: %d", rec.Code)
	}
}

func formBody(kvs ...string) string {
	v := url.Values{}
	for i := 0; i+1 < len(kvs); i += 2 {
		v.Set(kvs[i], kvs[i+1])
	}
	return v.Encode()
}
