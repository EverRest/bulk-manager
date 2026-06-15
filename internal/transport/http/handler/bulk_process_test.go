package handler_test

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"

	"m-bulk-manager-go/internal/application/dto"
	"m-bulk-manager-go/internal/bootstrap"
	"m-bulk-manager-go/internal/domain/valueobject"
	"m-bulk-manager-go/internal/transport/http/handler"
)

func bulkHandler() handler.BulkProcess {
	mem := bootstrap.NewMemory()
	return handler.BulkProcess{Deps: handler.Deps{
		CreateBulkProcess: mem.Create,
		UpdateBulkProcess: mem.Update,
		DeleteBulkProcess: mem.Delete,
		GetBulkProcess:    mem.GetBulkProcess,
		ListBulkProcesses: mem.ListBulkProcesses,
		ListErrors:        mem.ListErrors,
	}}
}

func formBody(kvs ...string) string {
	v := url.Values{}
	for i := 0; i+1 < len(kvs); i += 2 {
		v.Set(kvs[i], kvs[i+1])
	}
	return v.Encode()
}

func createProcess(t *testing.T, h handler.BulkProcess, key string) {
	t.Helper()
	rec := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodPost, "/v1/bulkProcesses", strings.NewReader(formBody("key", key, "items", "5")))
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	h.Create(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("create %s: %d %s", key, rec.Code, rec.Body.String())
	}
}

func TestBulkProcessList(t *testing.T) {
	h := bulkHandler()
	createProcess(t, h, "list-1")

	rec := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodGet, "/v1/bulkProcesses?page=1&per_page=10&fields=key,status", nil)
	h.List(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("status: %d %s", rec.Code, rec.Body.String())
	}
	if !strings.Contains(rec.Body.String(), `"key":"list-1"`) {
		t.Fatalf("body: %s", rec.Body.String())
	}

	bad := httptest.NewRecorder()
	h.List(bad, httptest.NewRequest(http.MethodGet, "/v1/bulkProcesses?fields=unknown", nil))
	if bad.Code != http.StatusUnprocessableEntity {
		t.Fatalf("invalid fields: %d", bad.Code)
	}
}

func TestBulkProcessListExecuteError(t *testing.T) {
	h := handler.BulkProcess{Deps: handler.Deps{
		ListBulkProcesses: stubListErr{},
	}}
	rec := httptest.NewRecorder()
	h.List(rec, httptest.NewRequest(http.MethodGet, "/v1/bulkProcesses", nil))
	if rec.Code != http.StatusInternalServerError {
		t.Fatalf("status: %d %s", rec.Code, rec.Body.String())
	}
}

type stubListErr struct{}

func (stubListErr) Execute(context.Context, dto.ListBulkProcessesInput) (dto.PaginatedBulkProcesses, error) {
	return dto.PaginatedBulkProcesses{}, errors.New("list failed")
}

func TestBulkProcessCreate(t *testing.T) {
	h := bulkHandler()

	rec := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodPost, "/v1/bulkProcesses", strings.NewReader(formBody("key", "create-1", "items", "3", "name", "job")))
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	h.Create(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("form create: %d %s", rec.Code, rec.Body.String())
	}

	jsonRec := httptest.NewRecorder()
	jsonReq := httptest.NewRequest(http.MethodPost, "/v1/bulkProcesses", strings.NewReader(`{"key":"create-2","items":1}`))
	jsonReq.Header.Set("Content-Type", "application/json")
	h.Create(jsonRec, jsonReq)
	if jsonRec.Code != http.StatusOK {
		t.Fatalf("json create: %d %s", jsonRec.Code, jsonRec.Body.String())
	}

	missing := httptest.NewRecorder()
	h.Create(missing, httptest.NewRequest(http.MethodPost, "/v1/bulkProcesses", strings.NewReader(formBody("items", "1"))))
	if missing.Code != http.StatusUnprocessableEntity {
		t.Fatalf("missing key: %d", missing.Code)
	}

	badTag := httptest.NewRecorder()
	badTagReq := httptest.NewRequest(http.MethodPost, "/v1/bulkProcesses", strings.NewReader(formBody("key", "create-bad-tag", "items", "1", "tags", "")))
	badTagReq.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	h.Create(badTag, badTagReq)
	if badTag.Code != http.StatusBadRequest {
		t.Fatalf("invalid tag: %d %s", badTag.Code, badTag.Body.String())
	}
}

func TestBulkProcessShow(t *testing.T) {
	h := bulkHandler()
	createProcess(t, h, "show-1")

	rec := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodGet, "/v1/bulkProcesses/show-1?fields=key,items", nil)
	req.SetPathValue("key", "show-1")
	h.Show(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("show: %d %s", rec.Code, rec.Body.String())
	}
	if strings.Contains(rec.Body.String(), `"processed"`) {
		t.Fatalf("fields projection failed: %s", rec.Body.String())
	}

	notFound := httptest.NewRecorder()
	notFoundReq := httptest.NewRequest(http.MethodGet, "/v1/bulkProcesses/missing", nil)
	notFoundReq.SetPathValue("key", "missing")
	h.Show(notFound, notFoundReq)
	if notFound.Code != http.StatusNotFound {
		t.Fatalf("not found: %d", notFound.Code)
	}

	invalidKey := httptest.NewRecorder()
	invalidKeyReq := httptest.NewRequest(http.MethodGet, "/v1/bulkProcesses/", nil)
	invalidKeyReq.SetPathValue("key", " ")
	h.Show(invalidKey, invalidKeyReq)
	if invalidKey.Code != http.StatusUnprocessableEntity {
		t.Fatalf("invalid key: %d", invalidKey.Code)
	}

	badFields := httptest.NewRecorder()
	badFieldsReq := httptest.NewRequest(http.MethodGet, "/v1/bulkProcesses/show-1?fields=nope", nil)
	badFieldsReq.SetPathValue("key", "show-1")
	h.Show(badFields, badFieldsReq)
	if badFields.Code != http.StatusUnprocessableEntity {
		t.Fatalf("bad fields: %d", badFields.Code)
	}
}

func TestBulkProcessUpdate(t *testing.T) {
	h := bulkHandler()
	createProcess(t, h, "upd-1")

	rec := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodPut, "/v1/bulkProcesses/upd-1", strings.NewReader(formBody("status", "processing", "name", "updated")))
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	req.SetPathValue("key", "upd-1")
	h.Update(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("update: %d %s", rec.Code, rec.Body.String())
	}

	notFound := httptest.NewRecorder()
	notFoundReq := httptest.NewRequest(http.MethodPut, "/v1/bulkProcesses/missing", strings.NewReader(formBody("status", "processing")))
	notFoundReq.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	notFoundReq.SetPathValue("key", "missing")
	h.Update(notFound, notFoundReq)
	if notFound.Code != http.StatusNotFound {
		t.Fatalf("not found: %d", notFound.Code)
	}

	invalid := httptest.NewRecorder()
	invalidReq := httptest.NewRequest(http.MethodPut, "/v1/bulkProcesses/", strings.NewReader(formBody("status", "processing")))
	invalidReq.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	invalidReq.SetPathValue("key", " ")
	h.Update(invalid, invalidReq)
	if invalid.Code != http.StatusUnprocessableEntity {
		t.Fatalf("invalid key: %d", invalid.Code)
	}
}

func TestBulkProcessUpdateParentNotFinished(t *testing.T) {
	mem := bootstrap.NewMemory()
	h := handler.BulkProcess{Deps: handler.Deps{
		CreateBulkProcess: mem.Create,
		UpdateBulkProcess: mem.Update,
		DeleteBulkProcess: mem.Delete,
		GetBulkProcess:    mem.GetBulkProcess,
		ListBulkProcesses: mem.ListBulkProcesses,
		ListErrors:        mem.ListErrors,
	}}
	ctx := context.Background()

	_, err := mem.Create.Execute(ctx, dto.CreateBulkProcessInput{
		Key: "parent-nf", Items: 1, Status: valueobject.StatusProcessing,
	})
	if err != nil {
		t.Fatal(err)
	}
	_, err = mem.Create.Execute(ctx, dto.CreateBulkProcessInput{
		Key: "child-nf", ParentKey: "parent-nf", Items: 1,
	})
	if err != nil {
		t.Fatal(err)
	}

	rec := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodPut, "/v1/bulkProcesses/child-nf", strings.NewReader(formBody("status", "processing")))
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	req.SetPathValue("key", "child-nf")
	h.Update(rec, req)
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("parent not finished: %d %s", rec.Code, rec.Body.String())
	}
}

func TestBulkProcessDestroy(t *testing.T) {
	h := bulkHandler()
	createProcess(t, h, "del-1")

	rec := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodDelete, "/v1/bulkProcesses/del-1", nil)
	req.SetPathValue("key", "del-1")
	h.Destroy(rec, req)
	if rec.Code != http.StatusNoContent {
		t.Fatalf("destroy: %d", rec.Code)
	}

	notFound := httptest.NewRecorder()
	notFoundReq := httptest.NewRequest(http.MethodDelete, "/v1/bulkProcesses/missing", nil)
	notFoundReq.SetPathValue("key", "missing")
	h.Destroy(notFound, notFoundReq)
	if notFound.Code != http.StatusNotFound {
		t.Fatalf("not found: %d", notFound.Code)
	}

	invalid := httptest.NewRecorder()
	invalidReq := httptest.NewRequest(http.MethodDelete, "/v1/bulkProcesses/", nil)
	invalidReq.SetPathValue("key", "")
	h.Destroy(invalid, invalidReq)
	if invalid.Code != http.StatusUnprocessableEntity {
		t.Fatalf("invalid key: %d", invalid.Code)
	}
}

func TestBulkProcessErrors(t *testing.T) {
	h := bulkHandler()
	createProcess(t, h, "err-1")

	rec := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodGet, "/v1/bulkProcesses/err-1/errors?page=1", nil)
	req.SetPathValue("key", "err-1")
	h.Errors(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("errors: %d %s", rec.Code, rec.Body.String())
	}
	var envelope map[string]any
	if err := json.Unmarshal(rec.Body.Bytes(), &envelope); err != nil {
		t.Fatal(err)
	}

	notFound := httptest.NewRecorder()
	notFoundReq := httptest.NewRequest(http.MethodGet, "/v1/bulkProcesses/missing/errors", nil)
	notFoundReq.SetPathValue("key", "missing")
	h.Errors(notFound, notFoundReq)
	if notFound.Code != http.StatusNotFound {
		t.Fatalf("not found: %d", notFound.Code)
	}

	invalid := httptest.NewRecorder()
	invalidReq := httptest.NewRequest(http.MethodGet, "/v1/bulkProcesses//errors", nil)
	invalidReq.SetPathValue("key", " ")
	h.Errors(invalid, invalidReq)
	if invalid.Code != http.StatusUnprocessableEntity {
		t.Fatalf("invalid key: %d", invalid.Code)
	}
}

func mustKey(t *testing.T, s string) valueobject.ProcessKey {
	t.Helper()
	k, err := valueobject.NewProcessKey(s)
	if err != nil {
		t.Fatal(err)
	}
	return k
}
