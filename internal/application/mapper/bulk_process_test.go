package mapper_test

import (
	"testing"
	"time"

	"m-bulk-manager-go/internal/application/mapper"
	"m-bulk-manager-go/internal/domain/entity"
	"m-bulk-manager-go/internal/domain/valueobject"
)

func TestBulkProcessToOutput_Nil(t *testing.T) {
	t.Parallel()
	out := mapper.BulkProcessToOutput(nil)
	if out.Key != "" || len(out.Tags) != 0 || len(out.ProcessNotifications) != 0 || len(out.ProcessNotificationUsers) != 0 {
		t.Fatalf("expected empty relations: %+v", out)
	}
}

func TestBulkProcessToOutput_AllFields(t *testing.T) {
	t.Parallel()
	key, err := valueobject.NewProcessKey("full-key")
	if err != nil {
		t.Fatal(err)
	}
	clientID := int64(10)
	eventID := int64(20)
	userID := int64(30)
	tag, err := valueobject.NewTag("alpha")
	if err != nil {
		t.Fatal(err)
	}
	now := time.Now().UTC().Truncate(time.Second)

	p := &entity.BulkProcess{
		Key:       key,
		Name:      "job",
		Status:    valueobject.StatusProcessing,
		ChunkSize: valueobject.ChunkSize(5),
		SVC:       "wfa",
		Items:     100,
		Processed: 40,
		Failed:    2,
		Busy:      true,
		ClientID:  &clientID,
		EventID:   &eventID,
		UserID:    &userID,
		UserEmail: "u@example.com",
		UserName:  "User",
		Tags:      []valueobject.Tag{tag},
		CreatedAt: now,
		UpdatedAt: now,
	}

	out := mapper.BulkProcessToOutput(p)
	if out.Key != "full-key" || out.Status != valueobject.StatusProcessing.String() {
		t.Fatalf("key/status: %+v", out)
	}
	if out.Name == nil || *out.Name != "job" {
		t.Fatalf("name: %+v", out.Name)
	}
	if out.SVC == nil || *out.SVC != "wfa" {
		t.Fatalf("svc: %+v", out.SVC)
	}
	if out.ClientID == nil || *out.ClientID != 10 {
		t.Fatalf("client_id: %+v", out.ClientID)
	}
	if out.UserEmail == nil || *out.UserEmail != "u@example.com" {
		t.Fatalf("user_email: %+v", out.UserEmail)
	}
	if len(out.Tags) != 1 || out.Tags[0] != "alpha" {
		t.Fatalf("tags: %+v", out.Tags)
	}
	if out.ChunkSize != 5 || out.Items != 100 || out.Processed != 40 || out.Failed != 2 || !out.Busy {
		t.Fatalf("counters: %+v", out)
	}
	if out.ProcessNotifications == nil || out.ProcessNotificationUsers == nil {
		t.Fatal("expected empty relation slices")
	}
}

func TestBulkProcessErrorToOutput(t *testing.T) {
	t.Parallel()
	key, err := valueobject.NewProcessKey("err-key")
	if err != nil {
		t.Fatal(err)
	}
	now := time.Now().UTC().Truncate(time.Second)
	e := &entity.BulkProcessError{
		ID:             42,
		BulkProcessKey: key,
		Payload:        `{"x":1}`,
		Status:         entity.ErrorStatusFailed,
		Message:        "boom",
		CreatedAt:      now,
		UpdatedAt:      now,
	}

	out := mapper.BulkProcessErrorToOutput(e)
	if out.ID != 42 || out.Payload != `{"x":1}` || out.Status != "failed" || out.Message != "boom" {
		t.Fatalf("output: %+v", out)
	}
	if !out.CreatedAt.Equal(now) || !out.UpdatedAt.Equal(now) {
		t.Fatalf("timestamps: %+v", out)
	}
}

func TestPaginateBulkProcesses(t *testing.T) {
	t.Parallel()
	key, err := valueobject.NewProcessKey("page-key")
	if err != nil {
		t.Fatal(err)
	}
	now := time.Now().UTC()
	items := []*entity.BulkProcess{{
		Key: key, Status: valueobject.StatusCreated, ChunkSize: 1, CreatedAt: now, UpdatedAt: now,
	}}

	page := mapper.PaginateBulkProcesses(items, 25, 2, 10, "/v1/bulkProcesses")
	if page.CurrentPage != 2 || page.LastPage != 3 || page.Total != 25 || page.PerPage != 10 {
		t.Fatalf("pagination meta: %+v", page)
	}
	if page.From == nil || *page.From != 11 || page.To == nil || *page.To != 11 {
		t.Fatalf("from/to: from=%v to=%v", page.From, page.To)
	}
	if len(page.Data) != 1 || page.Data[0].Key != "page-key" {
		t.Fatalf("data: %+v", page.Data)
	}

	empty := mapper.PaginateBulkProcesses(nil, 0, 1, 15, "/x")
	if empty.LastPage != 1 || empty.From != nil || empty.To != nil || len(empty.Data) != 0 {
		t.Fatalf("empty total: %+v", empty)
	}
}

func TestPaginateErrors(t *testing.T) {
	t.Parallel()
	key, err := valueobject.NewProcessKey("err-page")
	if err != nil {
		t.Fatal(err)
	}
	now := time.Now().UTC()
	items := []*entity.BulkProcessError{{
		ID: 1, BulkProcessKey: key, Payload: "{}", Status: entity.ErrorStatusSkipped,
		Message: "skip", CreatedAt: now, UpdatedAt: now,
	}}

	page := mapper.PaginateErrors(items, 16, 1, 15, "/v1/bulkProcesses/x/errors")
	if page.LastPage != 2 || page.Total != 16 {
		t.Fatalf("last page: %+v", page)
	}
	if page.From == nil || *page.From != 1 || page.To == nil || *page.To != 1 {
		t.Fatalf("from/to: from=%v to=%v", page.From, page.To)
	}
	empty := mapper.PaginateErrors(nil, 0, 1, 15, "/x")
	if empty.LastPage != 1 || empty.From != nil || len(empty.Data) != 0 {
		t.Fatalf("empty total: %+v", empty)
	}
}
