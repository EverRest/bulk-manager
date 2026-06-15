package request_test

import (
	"errors"
	"io"
	"net/http"
	"strings"
	"testing"

	domainerrors "m-bulk-manager-go/internal/domain/errors"
	"m-bulk-manager-go/internal/domain/valueobject"
	"m-bulk-manager-go/internal/transport/http/request"
)

func jsonRequest(method, path, body string) *http.Request {
	req, _ := http.NewRequest(method, path, strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	return req
}

func TestParseCreateBulkProcessJSONFlexibleUserIDs(t *testing.T) {
	t.Parallel()
	got, err := request.ParseCreateBulkProcess(jsonRequest(http.MethodPost, "/v1/bulkProcesses", `{
		"key":"k1",
		"process_user_notifications":[{"user_id":21},{"user_id":24}]
	}`))
	if err != nil {
		t.Fatal(err)
	}
	if len(got.ProcessUserNotifications) != 2 || got.ProcessUserNotifications[0] != 21 {
		t.Fatalf("object ids: %v", got.ProcessUserNotifications)
	}

	got, err = request.ParseCreateBulkProcess(jsonRequest(http.MethodPost, "/v1/bulkProcesses", `{
		"key":"k2",
		"process_user_notifications":[21,24]
	}`))
	if err != nil {
		t.Fatal(err)
	}
	if len(got.ProcessUserNotifications) != 2 || got.ProcessUserNotifications[1] != 24 {
		t.Fatalf("array ids: %v", got.ProcessUserNotifications)
	}

	_, err = request.ParseCreateBulkProcess(jsonRequest(http.MethodPost, "/v1/bulkProcesses", `{
		"key":"k3",
		"process_user_notifications":"bad"
	}`))
	if err == nil {
		t.Fatal("expected unmarshal error for invalid process_user_notifications")
	}
}

func TestParseCreateBulkProcessJSON(t *testing.T) {
	t.Parallel()
	body := `{
		"key":"json-job",
		"name":"n",
		"bulk_process_key":"parent",
		"status":"processing",
		"chunk_size":4,
		"svc":"svc",
		"items":10,
		"client_id":1,
		"event_id":2,
		"user_id":3,
		"user_email":"e@x.com",
		"user_name":"Bob",
		"tags":["t1"],
		"process_user_notifications":[5,6],
		"process_notifications":[{"type":"uri","value":"/x"}]
	}`
	got, err := request.ParseCreateBulkProcess(jsonRequest(http.MethodPost, "/v1/bulkProcesses", body))
	if err != nil {
		t.Fatal(err)
	}
	if got.Key != "json-job" || got.ParentKey != "parent" || got.Status != valueobject.StatusProcessing {
		t.Fatalf("core: %+v", got)
	}
	if got.ChunkSize != 4 || got.Items != 10 || got.SVC != "svc" {
		t.Fatalf("numbers: %+v", got)
	}
	if got.ClientID == nil || *got.ClientID != 1 || len(got.Tags) != 1 {
		t.Fatalf("meta: %+v", got)
	}
	if len(got.ProcessUserNotifications) != 2 || len(got.NotificationTargets) != 1 {
		t.Fatalf("notifications: %+v", got)
	}
}

func TestParseCreateBulkProcessJSONMissingKey(t *testing.T) {
	t.Parallel()
	_, err := request.ParseCreateBulkProcess(jsonRequest(http.MethodPost, "/v1/bulkProcesses", `{"items":1}`))
	if err == nil || err.Error() != "The key field is required." {
		t.Fatalf("err: %v", err)
	}
}

func TestParseCreateBulkProcessJSONInvalidBody(t *testing.T) {
	t.Parallel()
	_, err := request.ParseCreateBulkProcess(jsonRequest(http.MethodPost, "/v1/bulkProcesses", `{`))
	if err == nil {
		t.Fatal("expected json error")
	}
}

func TestParseCreateBulkProcessJSONReadError(t *testing.T) {
	t.Parallel()
	req := jsonRequest(http.MethodPost, "/v1/bulkProcesses", "")
	req.Body = io.NopCloser(errReader{})
	_, err := request.ParseCreateBulkProcess(req)
	if err == nil {
		t.Fatal("expected read error")
	}
}

type errReader struct{}

func (errReader) Read([]byte) (int, error) { return 0, errors.New("read failed") }

func TestParseUpdateBulkProcessJSON(t *testing.T) {
	t.Parallel()
	body := `{
		"status":"finished",
		"name":"done",
		"chunk_size":2,
		"svc":"s",
		"items":99,
		"tags":["x"],
		"process_user_notifications":[{"user_id":9}],
		"process_notifications":[{"type":"email","value":"a@b.c"}]
	}`
	got, err := request.ParseUpdateBulkProcess(jsonRequest(http.MethodPut, "/v1/bulkProcesses/up-1", body), "up-1")
	if err != nil {
		t.Fatal(err)
	}
	if got.Key.String() != "up-1" || got.Status == nil || *got.Status != valueobject.StatusFinished {
		t.Fatalf("status: %+v", got)
	}
	if got.Name == nil || *got.Name != "done" || got.Items == nil || *got.Items != 99 {
		t.Fatalf("fields: %+v", got)
	}
	if len(got.ProcessUserNotifications) != 1 || len(got.NotificationTargets) != 1 {
		t.Fatalf("notifications: %+v", got)
	}
}

func TestParseUpdateBulkProcessJSONInvalidKey(t *testing.T) {
	t.Parallel()
	_, err := request.ParseUpdateBulkProcess(jsonRequest(http.MethodPut, "/v1/bulkProcesses/", `{}`), " ")
	if !errors.Is(err, domainerrors.ErrInvalidProcessKey) {
		t.Fatalf("err: %v", err)
	}
}

func TestParseUpdateBulkProcessJSONInvalidJSON(t *testing.T) {
	t.Parallel()
	_, err := request.ParseUpdateBulkProcess(jsonRequest(http.MethodPut, "/v1/bulkProcesses/k", `not-json`), "k")
	if err == nil {
		t.Fatal("expected json error")
	}
}

func TestParseUpdateBulkProcessJSONReadError(t *testing.T) {
	t.Parallel()
	req := jsonRequest(http.MethodPut, "/v1/bulkProcesses/k", "")
	req.Body = io.NopCloser(errReader{})
	_, err := request.ParseUpdateBulkProcess(req, "k")
	if err == nil {
		t.Fatal("expected read error")
	}
}

func TestParseCreateBulkProcessJSONDefaults(t *testing.T) {
	t.Parallel()
	got, err := request.ParseCreateBulkProcess(jsonRequest(http.MethodPost, "/v1/bulkProcesses", `{"key":"k","chunk_size":0}`))
	if err != nil {
		t.Fatal(err)
	}
	if got.Status != valueobject.StatusCreated || got.ChunkSize != 1 {
		t.Fatalf("defaults: %+v", got)
	}
}
