package httpclient_test

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/DATA-DOG/go-sqlmock"
	"m-bulk-manager-go/internal/application/dto"
	domainerrors "m-bulk-manager-go/internal/domain/errors"
	"m-bulk-manager-go/internal/infrastructure/httpclient"
	"m-bulk-manager-go/pkg/bulkprocess"
)

func TestTargetClient_ConsumeItem(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/api/bulk/consume" {
			t.Fatalf("path: %s", r.URL.Path)
		}
		if auth := r.Header.Get("Authorization"); auth != "Bearer secret" {
			t.Fatalf("auth: %s", auth)
		}
		_ = json.NewEncoder(w).Encode(map[string]string{"status": "success"})
	}))
	defer srv.Close()

	client := httpclient.NewTargetClient("secret")
	log, err := client.ConsumeItem(context.Background(), srv.URL, dto.BulkMessage{Prefix: "wfa"})
	if err != nil {
		t.Fatal(err)
	}
	if log.Status != bulkprocess.InformStatusSuccess {
		t.Fatalf("status: %d", log.Status)
	}
}

func TestTargetClient_ConsumeItem_HTTPErrorStatus(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusBadRequest)
		_, _ = w.Write([]byte(`{"message":"bad request"}`))
	}))
	defer srv.Close()

	client := httpclient.NewTargetClient("secret")
	log, err := client.ConsumeItem(context.Background(), srv.URL, dto.BulkMessage{Prefix: "wfa"})
	if err != nil {
		t.Fatal(err)
	}
	if log.Status != bulkprocess.InformStatusFail {
		t.Fatalf("status: %d", log.Status)
	}
	if log.Message == nil {
		t.Fatal("expected message")
	}
}

func TestTargetClient_ConsumeItem_NonSuccessBody(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		_ = json.NewEncoder(w).Encode(map[string]string{"status": "failed", "message": "nope"})
	}))
	defer srv.Close()

	client := httpclient.NewTargetClient("secret")
	log, err := client.ConsumeItem(context.Background(), srv.URL, dto.BulkMessage{Prefix: "wfa"})
	if err != nil {
		t.Fatal(err)
	}
	if log.Status != bulkprocess.InformStatusFail {
		t.Fatalf("status: %d", log.Status)
	}
}

func TestTargetClient_ConsumeItem_TransportError(t *testing.T) {
	client := httpclient.NewTargetClient("secret")
	client.HTTP = &http.Client{Transport: roundTripperFunc(func(*http.Request) (*http.Response, error) {
		return nil, errors.New("connection refused")
	})}

	log, err := client.ConsumeItem(context.Background(), "http://example.test", dto.BulkMessage{Prefix: "wfa"})
	if err != nil {
		t.Fatal(err)
	}
	if log.Status != bulkprocess.InformStatusFail {
		t.Fatalf("status: %d", log.Status)
	}
	if msg, ok := log.Message.(string); !ok || !strings.Contains(msg, "connection refused") {
		t.Fatalf("message: %v", log.Message)
	}
}

func TestTargetClient_ConsumeChunk_Success(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/api/bulk/consume/tag-1/tag" {
			t.Fatalf("path: %s", r.URL.Path)
		}
		_ = json.NewEncoder(w).Encode(map[string]any{
			"logs": []dto.ConsumeLog{{Status: bulkprocess.InformStatusSuccess}},
		})
	}))
	defer srv.Close()

	client := httpclient.NewTargetClient("secret")
	logs, err := client.ConsumeChunk(context.Background(), srv.URL, "tag-1")
	if err != nil {
		t.Fatal(err)
	}
	if len(logs) != 1 || logs[0].Status != bulkprocess.InformStatusSuccess {
		t.Fatalf("logs: %+v", logs)
	}
}

func TestTargetClient_ConsumeChunk_HTTPError(t *testing.T) {
	longBody := strings.Repeat("x", 600)
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusInternalServerError)
		_, _ = w.Write([]byte(longBody))
	}))
	defer srv.Close()

	client := httpclient.NewTargetClient("secret")
	_, err := client.ConsumeChunk(context.Background(), srv.URL, "tag-1")
	if err == nil {
		t.Fatal("expected error")
	}
	if !strings.Contains(err.Error(), "chunk consume HTTP 500:") {
		t.Fatalf("err: %v", err)
	}
	if len(err.Error()) > 600 {
		t.Fatal("error body should be truncated")
	}
}

func TestTargetClient_ConsumeChunk_InvalidJSON(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		_, _ = w.Write([]byte(`not-json`))
	}))
	defer srv.Close()

	client := httpclient.NewTargetClient("secret")
	_, err := client.ConsumeChunk(context.Background(), srv.URL, "tag-1")
	if err == nil || !strings.Contains(err.Error(), "chunk consume response missing logs") {
		t.Fatalf("err: %v", err)
	}
}

func TestTargetClient_ConsumeChunk_MissingLogsField(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		_, _ = w.Write([]byte(`{"logs":null}`))
	}))
	defer srv.Close()

	client := httpclient.NewTargetClient("secret")
	_, err := client.ConsumeChunk(context.Background(), srv.URL, "tag-1")
	if err == nil || !strings.Contains(err.Error(), "missing logs field") {
		t.Fatalf("err: %v", err)
	}
}

func TestTargetClient_ConsumeItem_HTTPErrorStatusEmptyMessage(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusBadRequest)
	}))
	defer srv.Close()

	client := httpclient.NewTargetClient("secret")
	log, err := client.ConsumeItem(context.Background(), srv.URL, dto.BulkMessage{Prefix: "wfa"})
	if err != nil {
		t.Fatal(err)
	}
	if log.Status != bulkprocess.InformStatusFail {
		t.Fatalf("status: %d", log.Status)
	}
	if log.Message != nil {
		t.Fatalf("expected nil message for empty body, got %v", log.Message)
	}
}

func TestTargetClient_ConsumeChunk_ShortErrorBody(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusInternalServerError)
		_, _ = w.Write([]byte("short"))
	}))
	defer srv.Close()

	client := httpclient.NewTargetClient("secret")
	_, err := client.ConsumeChunk(context.Background(), srv.URL, "tag-1")
	if err == nil || !strings.Contains(err.Error(), "short") {
		t.Fatalf("err: %v", err)
	}
}

func TestTargetClient_ConsumeItem_HTTPErrorPlainTextBody(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusBadRequest)
		_, _ = w.Write([]byte("plain error text"))
	}))
	defer srv.Close()

	client := httpclient.NewTargetClient("secret")
	log, err := client.ConsumeItem(context.Background(), srv.URL, dto.BulkMessage{Prefix: "wfa"})
	if err != nil {
		t.Fatal(err)
	}
	if log.Message != "plain error text" {
		t.Fatalf("message: %v", log.Message)
	}
}

func TestTargetClient_ConsumeItem_NonSuccessWithRawBody(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		_ = json.NewEncoder(w).Encode(map[string]string{"status": "failed"})
	}))
	defer srv.Close()

	client := httpclient.NewTargetClient("secret")
	log, err := client.ConsumeItem(context.Background(), srv.URL, dto.BulkMessage{Prefix: "wfa"})
	if err != nil {
		t.Fatal(err)
	}
	if log.Status != bulkprocess.InformStatusFail {
		t.Fatalf("status: %d", log.Status)
	}
}

func TestTargetClient_ConsumeChunk_TransportError(t *testing.T) {
	client := httpclient.NewTargetClient("secret")
	client.HTTP = &http.Client{Transport: roundTripperFunc(func(*http.Request) (*http.Response, error) {
		return nil, errors.New("network down")
	})}
	_, err := client.ConsumeChunk(context.Background(), "http://example.test", "tag-1")
	if err == nil || !strings.Contains(err.Error(), "network down") {
		t.Fatalf("err: %v", err)
	}
}

func TestTargetClient_ConsumeItem_JSONMarshalUsesMessageField(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusBadRequest)
		_, _ = w.Write([]byte(`{"message":"from json"}`))
	}))
	defer srv.Close()

	client := httpclient.NewTargetClient("secret")
	log, err := client.ConsumeItem(context.Background(), srv.URL, dto.BulkMessage{Prefix: "wfa"})
	if err != nil {
		t.Fatal(err)
	}
	if log.Message != "from json" {
		t.Fatalf("message: %v", log.Message)
	}
}

func TestServiceRegistry_DB_QueryError(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()

	reg := httpclient.NewServiceRegistry(db, nil)
	mock.ExpectQuery("SELECT scheme, host, port, active FROM schedulable_services").
		WithArgs("wfa").
		WillReturnError(errors.New("db down"))

	_, err = reg.Resolve(context.Background(), "wfa")
	if err == nil || err.Error() != "db down" {
		t.Fatalf("err: %v", err)
	}
}

func TestServiceRegistry_StaticEmptyURLNoDB(t *testing.T) {
	reg := httpclient.NewServiceRegistry(nil, map[string]string{"wfa": ""})
	_, err := reg.Resolve(context.Background(), "wfa")
	if !errors.Is(err, domainerrors.ErrNotFound) {
		t.Fatalf("err: %v", err)
	}
}

func TestServiceRegistry_StaticEmptyURLFallsThrough(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()

	reg := httpclient.NewServiceRegistry(db, map[string]string{"wfa": ""})
	mock.ExpectQuery("SELECT scheme, host, port, active FROM schedulable_services").
		WithArgs("wfa").
		WillReturnRows(sqlmock.NewRows([]string{"scheme", "host", "port", "active"}).
			AddRow("http", "svc.local", 8080, true))

	u, err := reg.Resolve(context.Background(), "wfa")
	if err != nil {
		t.Fatal(err)
	}
	if u != "http://svc.local:8080" {
		t.Fatalf("url: %s", u)
	}
}

func TestServiceRegistry_Static(t *testing.T) {
	reg := httpclient.NewServiceRegistry(nil, map[string]string{"wfa": "http://wfa.test"})
	u, err := reg.Resolve(context.Background(), "wfa")
	if err != nil {
		t.Fatal(err)
	}
	if u != "http://wfa.test" {
		t.Fatalf("url: %s", u)
	}
}

func TestServiceRegistry_StaticTrimAndCase(t *testing.T) {
	reg := httpclient.NewServiceRegistry(nil, map[string]string{"wfa": "http://wfa.test/"})
	u, err := reg.Resolve(context.Background(), " WFA ")
	if err != nil {
		t.Fatal(err)
	}
	if u != "http://wfa.test" {
		t.Fatalf("url: %s", u)
	}
}

func TestServiceRegistry_EmptyAcronym(t *testing.T) {
	reg := httpclient.NewServiceRegistry(nil, nil)
	_, err := reg.Resolve(context.Background(), "  ")
	if !errors.Is(err, domainerrors.ErrNotFound) {
		t.Fatalf("err: %v", err)
	}
}

func TestServiceRegistry_DB(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()

	reg := httpclient.NewServiceRegistry(db, nil)
	mock.ExpectQuery("SELECT scheme, host, port, active FROM schedulable_services").
		WithArgs("wfa").
		WillReturnRows(sqlmock.NewRows([]string{"scheme", "host", "port", "active"}).
			AddRow("https", "svc.internal", 8443, true))

	u, err := reg.Resolve(context.Background(), "wfa")
	if err != nil {
		t.Fatal(err)
	}
	if u != "https://svc.internal:8443" {
		t.Fatalf("url: %s", u)
	}
}

func TestServiceRegistry_DB_DefaultScheme(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()

	reg := httpclient.NewServiceRegistry(db, nil)
	mock.ExpectQuery("SELECT scheme, host, port, active FROM schedulable_services").
		WithArgs("svc").
		WillReturnRows(sqlmock.NewRows([]string{"scheme", "host", "port", "active"}).
			AddRow("", "localhost", 8080, true))

	u, err := reg.Resolve(context.Background(), "svc")
	if err != nil {
		t.Fatal(err)
	}
	if u != "http://localhost:8080" {
		t.Fatalf("url: %s", u)
	}
}

func TestServiceRegistry_DB_NotFound(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()

	reg := httpclient.NewServiceRegistry(db, nil)
	mock.ExpectQuery("SELECT scheme, host, port, active FROM schedulable_services").
		WithArgs("missing").
		WillReturnError(sql.ErrNoRows)

	_, err = reg.Resolve(context.Background(), "missing")
	if !errors.Is(err, domainerrors.ErrNotFound) {
		t.Fatalf("err: %v", err)
	}
}

func TestServiceRegistry_DB_Inactive(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()

	reg := httpclient.NewServiceRegistry(db, nil)
	mock.ExpectQuery("SELECT scheme, host, port, active FROM schedulable_services").
		WithArgs("off").
		WillReturnRows(sqlmock.NewRows([]string{"scheme", "host", "port", "active"}).
			AddRow("http", "localhost", 80, false))

	_, err = reg.Resolve(context.Background(), "off")
	if !errors.Is(err, domainerrors.ErrNotFound) {
		t.Fatalf("err: %v", err)
	}
}

type roundTripperFunc func(*http.Request) (*http.Response, error)

func (f roundTripperFunc) RoundTrip(r *http.Request) (*http.Response, error) {
	return f(r)
}
