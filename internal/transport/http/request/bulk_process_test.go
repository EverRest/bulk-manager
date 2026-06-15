package request_test

import (
	"errors"
	"io"
	"net/http"
	"net/url"
	"strings"
	"testing"

	domainerrors "m-bulk-manager-go/internal/domain/errors"
	"m-bulk-manager-go/internal/domain/valueobject"
	"m-bulk-manager-go/internal/transport/http/request"
)

func formRequest(method, path, body string) *http.Request {
	req := httptestNewRequest(method, path, body)
	if body != "" {
		req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	}
	return req
}

func httptestNewRequest(method, path, body string) *http.Request {
	var r io.Reader
	if body != "" {
		r = strings.NewReader(body)
	}
	req, _ := http.NewRequest(method, path, r)
	return req
}

func formBody(kvs ...string) string {
	v := url.Values{}
	for i := 0; i+1 < len(kvs); i += 2 {
		v.Set(kvs[i], kvs[i+1])
	}
	return v.Encode()
}

func TestParseCreateBulkProcessForm(t *testing.T) {
	t.Parallel()
	v := url.Values{}
	v.Set("key", "job-1")
	v.Set("name", " import ")
	v.Set("bulk_process_key", "parent-1")
	v.Set("status", "processing")
	v.Set("chunk_size", "5")
	v.Set("svc", "wfa")
	v.Set("items", "42")
	v.Set("client_id", "10")
	v.Set("event_id", "20")
	v.Set("user_id", "30")
	v.Set("user_email", "a@b.c")
	v.Set("user_name", "Alice")
	v.Add("tags", "t1")
	v.Add("tags", "t2")
	v.Add("process_user_notifications", "1")
	v.Add("process_user_notifications", "bad")
	v.Add("process_user_notifications", "2")
	req := formRequest(http.MethodPost, "/v1/bulkProcesses", v.Encode())

	got, err := request.ParseCreateBulkProcess(req)
	if err != nil {
		t.Fatal(err)
	}
	if got.Key != "job-1" || got.Name != "import" || got.ParentKey != "parent-1" {
		t.Fatalf("identity: %+v", got)
	}
	if got.Status != valueobject.StatusProcessing || got.ChunkSize != 5 || got.Items != 42 {
		t.Fatalf("process: %+v", got)
	}
	if got.SVC != "wfa" || got.ClientID == nil || *got.ClientID != 10 {
		t.Fatalf("svc/client: %+v", got)
	}
	if got.EventID == nil || *got.EventID != 20 || got.UserID == nil || *got.UserID != 30 {
		t.Fatalf("ids: %+v", got)
	}
	if got.UserEmail != "a@b.c" || got.UserName != "Alice" {
		t.Fatalf("user: %+v", got)
	}
	if len(got.Tags) != 2 || len(got.ProcessUserNotifications) != 2 {
		t.Fatalf("tags/notifications: %+v", got)
	}
}

func TestParseCreateBulkProcessDefaults(t *testing.T) {
	t.Parallel()
	req := formRequest(http.MethodPost, "/v1/bulkProcesses", formBody("key", "k1", "items", "1"))
	got, err := request.ParseCreateBulkProcess(req)
	if err != nil {
		t.Fatal(err)
	}
	if got.Status != valueobject.StatusCreated || got.ChunkSize != 1 {
		t.Fatalf("defaults: %+v", got)
	}
}

func TestParseCreateBulkProcessMissingKey(t *testing.T) {
	t.Parallel()
	req := formRequest(http.MethodPost, "/v1/bulkProcesses", formBody("items", "1"))
	_, err := request.ParseCreateBulkProcess(req)
	if err == nil || err.Error() != "The key field is required." {
		t.Fatalf("err: %v", err)
	}
}

func TestParseCreateBulkProcessOptionalInt64Invalid(t *testing.T) {
	t.Parallel()
	req := formRequest(http.MethodPost, "/v1/bulkProcesses", formBody("key", "k1", "client_id", "nope"))
	got, err := request.ParseCreateBulkProcess(req)
	if err != nil {
		t.Fatal(err)
	}
	if got.ClientID != nil {
		t.Fatalf("client_id should be nil for invalid input: %+v", got)
	}
}

func TestParseCreateBulkProcessParseFormError(t *testing.T) {
	t.Parallel()
	req := httptestNewRequest(http.MethodPost, "/v1/bulkProcesses", "key=%")
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	_, err := request.ParseCreateBulkProcess(req)
	if err == nil {
		t.Fatal("expected parse form error")
	}
}

func TestParseUpdateBulkProcessForm(t *testing.T) {
	t.Parallel()
	v := url.Values{}
	v.Set("status", "processing")
	v.Set("name", "renamed")
	v.Set("chunk_size", "3")
	v.Set("svc", "x")
	v.Set("items", "9")
	v.Add("tags", "a")
	v.Add("process_user_notifications", "7")
	req := formRequest(http.MethodPut, "/v1/bulkProcesses/job-1", v.Encode())

	got, err := request.ParseUpdateBulkProcess(req, "job-1")
	if err != nil {
		t.Fatal(err)
	}
	if got.Key.String() != "job-1" {
		t.Fatalf("key: %s", got.Key)
	}
	if got.Status == nil || *got.Status != valueobject.StatusProcessing {
		t.Fatalf("status: %+v", got)
	}
	if got.Name == nil || *got.Name != "renamed" {
		t.Fatalf("name: %+v", got)
	}
	if got.ChunkSize == nil || *got.ChunkSize != 3 || got.Items == nil || *got.Items != 9 {
		t.Fatalf("chunk/items: %+v", got)
	}
	if got.SVC == nil || *got.SVC != "x" || len(got.Tags) != 1 {
		t.Fatalf("svc/tags: %+v", got)
	}
}

func TestParseUpdateBulkProcessFormParseFormError(t *testing.T) {
	t.Parallel()
	req := formRequest(http.MethodPut, "/v1/bulkProcesses/job-1", "status=%")
	_, err := request.ParseUpdateBulkProcess(req, "job-1")
	if err == nil {
		t.Fatal("expected parse form error")
	}
}

func TestParseUpdateBulkProcessInvalidKeyForm(t *testing.T) {
	t.Parallel()
	req := formRequest(http.MethodPut, "/v1/bulkProcesses/", formBody("status", "processing"))
	_, err := request.ParseUpdateBulkProcess(req, "  ")
	if !errors.Is(err, domainerrors.ErrInvalidProcessKey) {
		t.Fatalf("err: %v", err)
	}
}

func TestParseUpdateBulkProcessPartial(t *testing.T) {
	t.Parallel()
	req := jsonRequest(http.MethodPut, "/v1/bulkProcesses/job-1", `{}`)
	got, err := request.ParseUpdateBulkProcess(req, "job-1")
	if err != nil {
		t.Fatal(err)
	}
	if got.Status != nil || got.Name != nil || got.ChunkSize != nil {
		t.Fatalf("expected empty optional fields: %+v", got)
	}
}

func TestParseUpdateBulkProcessInvalidKey(t *testing.T) {
	t.Parallel()
	req := jsonRequest(http.MethodPut, "/v1/bulkProcesses/", `{}`)
	_, err := request.ParseUpdateBulkProcess(req, "  ")
	if !errors.Is(err, domainerrors.ErrInvalidProcessKey) {
		t.Fatalf("err: %v", err)
	}
}

func TestParseListBulkProcesses(t *testing.T) {
	t.Parallel()
	req := httptestNewRequest(http.MethodGet, "/v1/bulkProcesses?name=job&svc=wfa&client_id=1&event_id=2&tags=a,b&page=2&per_page=5&fields=key,status", "")
	got, err := request.ParseListBulkProcesses(req)
	if err != nil {
		t.Fatal(err)
	}
	if got.Name != "job" || got.SVC != "wfa" || got.ClientID != 1 || got.EventID != 2 {
		t.Fatalf("filters: %+v", got)
	}
	if len(got.Tags) != 2 || got.Page != 2 || got.PerPage != 5 {
		t.Fatalf("pagination/tags: %+v", got)
	}
	if got.Path != "/v1/bulkProcesses" || len(got.Fields) != 2 {
		t.Fatalf("path/fields: %+v", got)
	}
}

func TestParseListBulkProcessesDefaults(t *testing.T) {
	t.Parallel()
	req := httptestNewRequest(http.MethodGet, "/v1/bulkProcesses", "")
	got, err := request.ParseListBulkProcesses(req)
	if err != nil {
		t.Fatal(err)
	}
	if got.Page != 1 || got.PerPage != 15 || got.Tags != nil {
		t.Fatalf("defaults: %+v", got)
	}
}

func TestParseListBulkProcessesInvalidFields(t *testing.T) {
	t.Parallel()
	req := httptestNewRequest(http.MethodGet, "/v1/bulkProcesses?fields=bad", "")
	_, err := request.ParseListBulkProcesses(req)
	if err == nil {
		t.Fatal("expected fields validation error")
	}
}

func TestParseBulkProcessFields(t *testing.T) {
	t.Parallel()
	req := httptestNewRequest(http.MethodGet, "/v1/bulkProcesses/k?fields=key", "")
	fields, err := request.ParseBulkProcessFields(req)
	if err != nil {
		t.Fatal(err)
	}
	if len(fields) != 1 || fields[0] != "key" {
		t.Fatalf("fields: %v", fields)
	}
}

func TestParseListErrors(t *testing.T) {
	t.Parallel()
	req := httptestNewRequest(http.MethodGet, "/v1/bulkProcesses/job-1/errors?page=3&per_page=20", "")
	got, err := request.ParseListErrors(req, "job-1")
	if err != nil {
		t.Fatal(err)
	}
	if got.Key.String() != "job-1" || got.Page != 3 || got.PerPage != 20 {
		t.Fatalf("pagination: %+v", got)
	}
	if got.Path != "/v1/bulkProcesses/job-1/errors" {
		t.Fatalf("path: %s", got.Path)
	}
}

func TestParseListErrorsDefaults(t *testing.T) {
	t.Parallel()
	req := httptestNewRequest(http.MethodGet, "/v1/bulkProcesses/job-1/errors", "")
	got, err := request.ParseListErrors(req, "job-1")
	if err != nil {
		t.Fatal(err)
	}
	if got.Page != 1 || got.PerPage != 15 {
		t.Fatalf("defaults: %+v", got)
	}
}

func TestParseListErrorsInvalidKey(t *testing.T) {
	t.Parallel()
	req := httptestNewRequest(http.MethodGet, "/v1/bulkProcesses//errors", "")
	_, err := request.ParseListErrors(req, "")
	if !errors.Is(err, domainerrors.ErrInvalidProcessKey) {
		t.Fatalf("err: %v", err)
	}
}

func TestSplitCSVViaListInput(t *testing.T) {
	t.Parallel()
	req := httptestNewRequest(http.MethodGet, "/v1/bulkProcesses?tags=+a+,+,b", "")
	got, err := request.ParseListBulkProcesses(req)
	if err != nil {
		t.Fatal(err)
	}
	if len(got.Tags) != 2 || got.Tags[0] != "a" || got.Tags[1] != "b" {
		t.Fatalf("tags: %v", got.Tags)
	}

	emptyTags, err := request.ParseListBulkProcesses(httptestNewRequest(http.MethodGet, "/v1/bulkProcesses?tags=", ""))
	if err != nil {
		t.Fatal(err)
	}
	if emptyTags.Tags != nil {
		t.Fatalf("empty tags: %v", emptyTags.Tags)
	}
}

func TestParseCreateBulkProcessJSONDispatch(t *testing.T) {
	t.Parallel()
	req := httptestNewRequest(http.MethodPost, "/v1/bulkProcesses", `{"key":"json-1","items":2}`)
	req.Header.Set("Content-Type", "application/json")
	got, err := request.ParseCreateBulkProcess(req)
	if err != nil {
		t.Fatal(err)
	}
	if got.Key != "json-1" || got.Items != 2 {
		t.Fatalf("got: %+v", got)
	}
}
