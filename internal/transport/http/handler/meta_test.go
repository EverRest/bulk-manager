package handler_test

import (
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"

	"m-bulk-manager-go/internal/transport/http/handler"
	"m-bulk-manager-go/pkg/version"
)

func TestMetaRoot(t *testing.T) {
	host, _ := os.Hostname()
	rec := httptest.NewRecorder()
	handler.Meta{}.Root(rec, httptest.NewRequest(http.MethodGet, "/", nil))
	if rec.Code != http.StatusOK {
		t.Fatalf("status: %d", rec.Code)
	}
	body := rec.Body.String()
	if !strings.Contains(body, host) || !strings.Contains(body, version.Version) {
		t.Fatalf("body: %s", body)
	}
}

func TestMetaHostname(t *testing.T) {
	host, _ := os.Hostname()
	rec := httptest.NewRecorder()
	handler.Meta{}.Hostname(rec, httptest.NewRequest(http.MethodGet, "/hostname", nil))
	if rec.Body.String() != host {
		t.Fatalf("hostname: %q", rec.Body.String())
	}
}

func TestMetaVersion(t *testing.T) {
	rec := httptest.NewRecorder()
	handler.Meta{}.Version(rec, httptest.NewRequest(http.MethodGet, "/version", nil))
	want := "VERSION=" + version.Version
	if rec.Body.String() != want {
		t.Fatalf("version: %q want %q", rec.Body.String(), want)
	}
}

func TestMetaHealth(t *testing.T) {
	rec := httptest.NewRecorder()
	handler.Meta{}.Health(rec, httptest.NewRequest(http.MethodGet, "/health/", nil))
	if rec.Code != http.StatusOK {
		t.Fatalf("status: %d", rec.Code)
	}
	if ct := rec.Header().Get("Content-Type"); ct != "application/json" {
		t.Fatalf("content-type: %q", ct)
	}
	if rec.Body.String() != `{"status":"ok"}` {
		t.Fatalf("body: %s", rec.Body.String())
	}
}

func TestMetaNotImplementedPhase2(t *testing.T) {
	rec := httptest.NewRecorder()
	handler.Meta{}.NotImplementedPhase2(rec, httptest.NewRequest(http.MethodGet, "/v1/schedulables", nil))
	if rec.Code != http.StatusNotImplemented {
		t.Fatalf("status: %d", rec.Code)
	}
	if !strings.Contains(rec.Body.String(), "phase 2") {
		t.Fatalf("body: %s", rec.Body.String())
	}
}

func TestMetaOpenAPIYAML(t *testing.T) {
	rec := httptest.NewRecorder()
	handler.Meta{}.OpenAPIYAML(rec, httptest.NewRequest(http.MethodGet, "/docs/openapi.yaml", nil))
	if rec.Code != http.StatusOK {
		t.Fatalf("status: %d", rec.Code)
	}
	if ct := rec.Header().Get("Content-Type"); !strings.Contains(ct, "yaml") {
		t.Fatalf("content-type %q", ct)
	}
	if !strings.Contains(rec.Body.String(), "openapi:") {
		t.Fatal("expected openapi yaml body")
	}
}

func TestMetaSwaggerUI(t *testing.T) {
	rec := httptest.NewRecorder()
	handler.Meta{}.SwaggerUI(rec, httptest.NewRequest(http.MethodGet, "/api/documentation", nil))
	if rec.Code != http.StatusOK {
		t.Fatalf("status: %d", rec.Code)
	}
	if !strings.Contains(rec.Body.String(), "swagger-ui") {
		t.Fatal("expected swagger-ui html")
	}
}
