package notifications_test

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"m-bulk-manager-go/internal/domain/entity"
	"m-bulk-manager-go/internal/domain/valueobject"
	mysqlrepo "m-bulk-manager-go/internal/infrastructure/mysql"
	"m-bulk-manager-go/internal/infrastructure/notifications"
)

type stubLoader struct {
	data mysqlrepo.NotificationData
	err  error
}

func (s stubLoader) LoadByProcessKey(_ context.Context, _ valueobject.ProcessKey) (mysqlrepo.NotificationData, error) {
	return s.data, s.err
}

func TestNotifyBulkProcess_Submit(t *testing.T) {
	t.Parallel()
	var got map[string]any
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/submit" || r.Method != http.MethodPost {
			t.Fatalf("path=%s method=%s", r.URL.Path, r.Method)
		}
		body, _ := io.ReadAll(r.Body)
		_ = json.Unmarshal(body, &got)
		w.WriteHeader(http.StatusCreated)
	}))
	defer srv.Close()

	key, _ := valueobject.NewProcessKey("job-1")
	client := notifications.NewClient(notifications.TestConfig(srv.URL), stubLoader{
		data: mysqlrepo.NotificationData{
			Roles:   []string{"ADMIN"},
			UserIDs: []int64{42},
		},
	})

	process := &entity.BulkProcess{
		Key:       key,
		Status:    valueobject.StatusProcessing,
		Items:     5,
		Processed: 2,
	}
	if err := client.NotifyBulkProcess(context.Background(), process, "updating"); err != nil {
		t.Fatal(err)
	}
	if got["source"] != "m-bulk-manager-go" {
		t.Fatalf("source: %v", got["source"])
	}
	extra, _ := got["extra"].(map[string]any)
	if extra["event"] != "updating" || extra["key"] != "job-1" {
		t.Fatalf("extra: %v", extra)
	}
}

func TestNotifyBulkProcess_EmptyURLNoOp(t *testing.T) {
	t.Parallel()
	client := notifications.NewClient(notifications.TestConfig(""), stubLoader{})
	key, _ := valueobject.NewProcessKey("x")
	if err := client.NotifyBulkProcess(context.Background(), &entity.BulkProcess{Key: key}, "created"); err != nil {
		t.Fatal(err)
	}
}

func TestNotifyBulkProcess_CreatedPhase(t *testing.T) {
	t.Parallel()
	var got map[string]any
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		body, _ := io.ReadAll(r.Body)
		_ = json.Unmarshal(body, &got)
		w.WriteHeader(http.StatusCreated)
	}))
	defer srv.Close()

	key, _ := valueobject.NewProcessKey("new-job")
	client := notifications.NewClient(notifications.TestConfig(srv.URL), stubLoader{
		data: mysqlrepo.NotificationData{URIs: []string{"/app"}},
	})
	process := &entity.BulkProcess{Key: key, Status: valueobject.StatusCreated}

	if err := client.NotifyBulkProcess(context.Background(), process, "created"); err != nil {
		t.Fatal(err)
	}
	if got["title"] != "Creation of Bulk process entity" {
		t.Fatalf("title: %v", got["title"])
	}
	extra, _ := got["extra"].(map[string]any)
	if extra["event"] != "created" {
		t.Fatalf("extra: %v", extra)
	}
}

func TestNotifyBulkProcess_DeletingPhase(t *testing.T) {
	t.Parallel()
	var got map[string]any
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		body, _ := io.ReadAll(r.Body)
		_ = json.Unmarshal(body, &got)
		w.WriteHeader(http.StatusCreated)
	}))
	defer srv.Close()

	key, _ := valueobject.NewProcessKey("gone")
	client := notifications.NewClient(notifications.TestConfig(srv.URL), stubLoader{})
	process := &entity.BulkProcess{Key: key, Status: valueobject.StatusFinished}

	if err := client.NotifyBulkProcess(context.Background(), process, "deleting"); err != nil {
		t.Fatal(err)
	}
	if got["title"] != "Removing Bulk process entity" {
		t.Fatalf("title: %v", got["title"])
	}
}

func TestNotifyBulkProcess_UnknownPhaseNoOp(t *testing.T) {
	t.Parallel()
	called := false
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		called = true
		w.WriteHeader(http.StatusCreated)
	}))
	defer srv.Close()

	key, _ := valueobject.NewProcessKey("k")
	client := notifications.NewClient(notifications.TestConfig(srv.URL), stubLoader{})
	if err := client.NotifyBulkProcess(context.Background(), &entity.BulkProcess{Key: key}, "unknown"); err != nil {
		t.Fatal(err)
	}
	if called {
		t.Fatal("expected no HTTP call for unknown phase")
	}
}

func TestNotifyBulkProcess_HTTPErrorStatus(t *testing.T) {
	t.Parallel()
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusBadGateway)
	}))
	defer srv.Close()

	key, _ := valueobject.NewProcessKey("k")
	client := notifications.NewClient(notifications.TestConfig(srv.URL), stubLoader{})
	err := client.NotifyBulkProcess(context.Background(), &entity.BulkProcess{Key: key}, "updating")
	if err == nil || !strings.Contains(err.Error(), "notification submit HTTP 502") {
		t.Fatalf("err: %v", err)
	}
}

func TestNotifyBulkProcess_TransportError(t *testing.T) {
	t.Parallel()
	client := notifications.NewClient(notifications.TestConfig("http://127.0.0.1:1"), stubLoader{})
	client.HTTP = &http.Client{Transport: roundTripperFunc(func(*http.Request) (*http.Response, error) {
		return nil, errors.New("connection refused")
	})}

	key, _ := valueobject.NewProcessKey("k")
	err := client.NotifyBulkProcess(context.Background(), &entity.BulkProcess{Key: key}, "created")
	if err == nil || !strings.Contains(err.Error(), "connection refused") {
		t.Fatalf("err: %v", err)
	}
}

type roundTripperFunc func(*http.Request) (*http.Response, error)

func (f roundTripperFunc) RoundTrip(r *http.Request) (*http.Response, error) {
	return f(r)
}

func TestNotifyBulkProcess_InvalidSubmitURL(t *testing.T) {
	t.Parallel()
	key, _ := valueobject.NewProcessKey("k")
	client := notifications.NewClient(notifications.TestConfig("://bad"), stubLoader{})
	err := client.NotifyBulkProcess(context.Background(), &entity.BulkProcess{Key: key}, "created")
	if err == nil {
		t.Fatal("expected request construction error")
	}
}

func TestNotifyBulkProcess_LoadError(t *testing.T) {
	t.Parallel()
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		t.Fatal("should not call HTTP when loader fails")
	}))
	defer srv.Close()

	key, _ := valueobject.NewProcessKey("k")
	client := notifications.NewClient(notifications.TestConfig(srv.URL), stubLoader{err: errors.New("db down")})
	err := client.NotifyBulkProcess(context.Background(), &entity.BulkProcess{Key: key}, "created")
	if err == nil || err.Error() != "db down" {
		t.Fatalf("err: %v", err)
	}
}

func TestNotifyBulkProcess_MarshalError(t *testing.T) {
	orig := notifications.MarshalNotificationBodyForTest()
	notifications.SetMarshalNotificationBodyForTest(func(any) ([]byte, error) {
		return nil, errors.New("marshal failed")
	})
	defer notifications.SetMarshalNotificationBodyForTest(orig)

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		t.Fatal("should not call HTTP when marshal fails")
	}))
	defer srv.Close()

	key, _ := valueobject.NewProcessKey("k")
	client := notifications.NewClient(notifications.TestConfig(srv.URL), stubLoader{})
	err := client.NotifyBulkProcess(context.Background(), &entity.BulkProcess{Key: key}, "created")
	if err == nil || err.Error() != "marshal failed" {
		t.Fatalf("err: %v", err)
	}
}
