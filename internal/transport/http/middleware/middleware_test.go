package middleware_test

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"m-bulk-manager-go/internal/transport/http/middleware"
)

func TestLoggingPassesThrough(t *testing.T) {
	t.Parallel()
	next := http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusAccepted)
		_, _ = w.Write([]byte("ok"))
	})
	h := middleware.Logging(next)

	rec := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodGet, "/v1/bulkProcesses", nil)
	h.ServeHTTP(rec, req)

	if rec.Code != http.StatusAccepted {
		t.Fatalf("status: %d", rec.Code)
	}
	if rec.Body.String() != "ok" {
		t.Fatalf("body: %s", rec.Body.String())
	}
}

func TestRecoveryFromPanic(t *testing.T) {
	t.Parallel()
	next := http.HandlerFunc(func(http.ResponseWriter, *http.Request) {
		panic("boom")
	})
	h := middleware.Recovery(next)

	rec := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodGet, "/", nil)
	h.ServeHTTP(rec, req)

	if rec.Code != http.StatusInternalServerError {
		t.Fatalf("status: %d", rec.Code)
	}
	if body := rec.Body.String(); !strings.Contains(body, http.StatusText(http.StatusInternalServerError)) {
		t.Fatalf("body: %s", body)
	}
}

func TestRecoveryNormalRequest(t *testing.T) {
	t.Parallel()
	next := http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusOK)
	})
	h := middleware.Recovery(next)

	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/", nil))
	if rec.Code != http.StatusOK {
		t.Fatalf("status: %d", rec.Code)
	}
}
