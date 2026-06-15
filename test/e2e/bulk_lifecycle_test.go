//go:build e2e

package e2e_test

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"

	"m-bulk-manager-go/internal/application/command"
	"m-bulk-manager-go/internal/application/dto"
	"m-bulk-manager-go/internal/bootstrap"
	"m-bulk-manager-go/internal/domain/valueobject"
	"m-bulk-manager-go/internal/infrastructure/memory"
	httptransport "m-bulk-manager-go/internal/transport/http"
	"m-bulk-manager-go/internal/transport/http/handler"
	"m-bulk-manager-go/pkg/bulkprocess"
)

// directInformer routes worker inform calls into ProcessInform (simulates bulk.process → API consumer).
type directInformer struct {
	uc command.ProcessInform
}

func (d directInformer) Inform(ctx context.Context, key valueobject.ProcessKey, logs []dto.ConsumeLog) error {
	return d.uc.Execute(ctx, dto.InformMessage{
		Key:  key.String(),
		Type: bulkprocess.InformTypeStandard,
		Logs: logs,
	})
}

func newTestHarness(t *testing.T) (bootstrap.Memory, http.Handler) {
	t.Helper()
	mem := bootstrap.NewMemory()
	router := httptransport.NewRouter(handler.Deps{
		CreateBulkProcess: mem.Create,
		UpdateBulkProcess: mem.Update,
		DeleteBulkProcess: mem.Delete,
		GetBulkProcess:    mem.GetBulkProcess,
		ListBulkProcesses: mem.ListBulkProcesses,
		ListErrors:        mem.ListErrors,
	})
	return mem, router
}

func formBody(kvs ...string) string {
	v := url.Values{}
	for i := 0; i+1 < len(kvs); i += 2 {
		v.Set(kvs[i], kvs[i+1])
	}
	return v.Encode()
}

func TestE2E_CreateProcessingInformFinished(t *testing.T) {
	mem, router := newTestHarness(t)
	ctx := context.Background()
	key := "e2e-job-1"

	rec := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodPost, "/v1/bulkProcesses", strings.NewReader(formBody(
		"key", key, "items", "2", "svc", "wfa",
	)))
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	router.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("create: %d %s", rec.Code, rec.Body.String())
	}

	rec = httptest.NewRecorder()
	req = httptest.NewRequest(http.MethodPut, "/v1/bulkProcesses/"+key, strings.NewReader(formBody("status", "processing")))
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	router.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("update: %d %s", rec.Code, rec.Body.String())
	}

	err := mem.ProcessInform.Execute(ctx, dto.InformMessage{
		Key:  key,
		Logs: []dto.ConsumeLog{{Status: bulkprocess.InformStatusSuccess, Payload: `{}`}},
	})
	if err != nil {
		t.Fatal(err)
	}

	got, err := mem.GetBulkProcess.Execute(ctx, mustKey(t, key))
	if err != nil {
		t.Fatal(err)
	}
	if got.Processed != 1 || got.Status != valueobject.StatusProcessing.String() {
		t.Fatalf("after first inform: status=%s processed=%d", got.Status, got.Processed)
	}

	err = mem.ProcessInform.Execute(ctx, dto.InformMessage{
		Key:  key,
		Logs: []dto.ConsumeLog{{Status: bulkprocess.InformStatusSuccess, Payload: `{}`}},
	})
	if err != nil {
		t.Fatal(err)
	}

	got, err = mem.GetBulkProcess.Execute(ctx, mustKey(t, key))
	if err != nil {
		t.Fatal(err)
	}
	if got.Status != valueobject.StatusFinished.String() {
		t.Fatalf("expected finished, got %s processed=%d", got.Status, got.Processed)
	}
}

func TestE2E_InformFailureAppearsInErrors(t *testing.T) {
	mem, router := newTestHarness(t)
	ctx := context.Background()
	key := "e2e-fail-1"

	rec := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodPost, "/v1/bulkProcesses", strings.NewReader(formBody(
		"key", key, "items", "1",
	)))
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	router.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatal(rec.Body.String())
	}

	err := mem.ProcessInform.Execute(ctx, dto.InformMessage{
		Key: key,
		Logs: []dto.ConsumeLog{{
			Status:  bulkprocess.InformStatusFail,
			Message: "boom",
			Payload: `{"id":1}`,
		}},
	})
	if err != nil {
		t.Fatal(err)
	}

	rec = httptest.NewRecorder()
	req = httptest.NewRequest(http.MethodGet, "/v1/bulkProcesses/"+key+"/errors", nil)
	router.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("errors: %d %s", rec.Code, rec.Body.String())
	}

	var page struct {
		Total int `json:"total"`
		Data  []struct {
			Status  string `json:"status"`
			Message string `json:"message"`
		} `json:"data"`
	}
	if err := json.NewDecoder(rec.Body).Decode(&page); err != nil {
		t.Fatal(err)
	}
	if page.Total != 1 || page.Data[0].Status != "failed" {
		t.Fatalf("errors page: %+v", page)
	}

	got, _ := mem.GetBulkProcess.Execute(ctx, mustKey(t, key))
	if got.Failed != 1 || got.Processed != 1 {
		t.Fatalf("counters: processed=%d failed=%d", got.Processed, got.Failed)
	}
}

func TestE2E_WorkerItemToInformPipeline(t *testing.T) {
	mem := bootstrap.NewMemory()
	ctx := context.Background()
	key := "e2e-worker-1"

	_, err := mem.Create.Execute(ctx, dto.CreateBulkProcessInput{
		Key: key, Items: 1, Status: valueobject.StatusProcessing, SVC: "wfa",
	})
	if err != nil {
		t.Fatal(err)
	}

	wfa := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/api/bulk/consume" {
			t.Errorf("path: %s", r.URL.Path)
		}
		_ = json.NewEncoder(w).Encode(map[string]string{"status": "success"})
	}))
	defer wfa.Close()

	reg := memory.StaticRegistry{"wfa": wfa.URL}
	informer := directInformer{uc: mem.ProcessInform}
	runItem := command.NewRunBulkItemUseCase(reg, memInfraConsumeClient{baseURL: wfa.URL}, informer)

	err = runItem.Execute(ctx, mustKey(t, key), dto.BulkMessage{
		Prefix: "wfa", Group: "core", Entity: "test", Action: "noop",
	})
	if err != nil {
		t.Fatal(err)
	}

	got, err := mem.GetBulkProcess.Execute(ctx, mustKey(t, key))
	if err != nil {
		t.Fatal(err)
	}
	if got.Status != valueobject.StatusFinished.String() {
		t.Fatalf("expected finished after worker pipeline, got %s processed=%d", got.Status, got.Processed)
	}
}

func TestE2E_ParentChildAutoStart(t *testing.T) {
	mem, _ := newTestHarness(t)
	ctx := context.Background()

	_, err := mem.Create.Execute(ctx, dto.CreateBulkProcessInput{
		Key: "parent-e2e", Items: 1, Status: valueobject.StatusProcessing,
	})
	if err != nil {
		t.Fatal(err)
	}
	_, err = mem.Create.Execute(ctx, dto.CreateBulkProcessInput{
		Key: "child-e2e", ParentKey: "parent-e2e", Items: 1,
	})
	if err != nil {
		t.Fatal(err)
	}

	err = mem.ProcessInform.Execute(ctx, dto.InformMessage{
		Key:  "parent-e2e",
		Logs: []dto.ConsumeLog{{Status: bulkprocess.InformStatusSuccess, Payload: `{}`}},
	})
	if err != nil {
		t.Fatal(err)
	}

	child, err := mem.GetBulkProcess.Execute(ctx, mustKey(t, "child-e2e"))
	if err != nil {
		t.Fatal(err)
	}
	if child.Status != valueobject.StatusProcessing.String() {
		t.Fatalf("child should auto-start: %s", child.Status)
	}
}

// memInfraConsumeClient posts to a fixed test server (avoids noop client).
type memInfraConsumeClient struct {
	baseURL string
}

func (c memInfraConsumeClient) ConsumeItem(ctx context.Context, baseURL string, msg dto.BulkMessage) (dto.ConsumeLog, error) {
	_ = baseURL
	body, _ := json.Marshal(msg)
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, c.baseURL+"/api/bulk/consume", bytes.NewReader(body))
	if err != nil {
		return dto.ConsumeLog{}, err
	}
	req.Header.Set("Content-Type", "application/json")
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return dto.ConsumeLog{}, err
	}
	defer resp.Body.Close()
	return dto.ConsumeLog{Status: bulkprocess.InformStatusSuccess, Payload: string(body)}, nil
}

func (memInfraConsumeClient) ConsumeChunk(_ context.Context, _, _ string) ([]dto.ConsumeLog, error) {
	return nil, nil
}

func mustKey(t *testing.T, s string) valueobject.ProcessKey {
	t.Helper()
	k, err := valueobject.NewProcessKey(s)
	if err != nil {
		t.Fatal(err)
	}
	return k
}
