package mapper_test

import (
	"encoding/json"
	"testing"
	"time"

	"m-bulk-manager-go/internal/application/dto"
	"m-bulk-manager-go/internal/application/mapper"
)

func TestParseBulkProcessFields(t *testing.T) {
	t.Parallel()
	fields, err := mapper.ParseBulkProcessFields("key,status,processed")
	if err != nil {
		t.Fatal(err)
	}
	if len(fields) != 3 {
		t.Fatalf("fields: %v", fields)
	}
	if _, err := mapper.ParseBulkProcessFields("unknown"); err == nil {
		t.Fatal("expected validation error")
	}

	empty, err := mapper.ParseBulkProcessFields("")
	if err != nil || empty != nil {
		t.Fatalf("empty raw: fields=%v err=%v", empty, err)
	}
	empty, err = mapper.ParseBulkProcessFields("  ,  ")
	if err != nil || empty != nil {
		t.Fatalf("whitespace only: fields=%v err=%v", empty, err)
	}
	dedup, err := mapper.ParseBulkProcessFields("key,key,status")
	if err != nil || len(dedup) != 2 {
		t.Fatalf("dedup: %v err=%v", dedup, err)
	}
}

func TestProjectBulkProcess(t *testing.T) {
	t.Parallel()
	name := "job"
	now := time.Now().UTC().Truncate(time.Second)
	out := dto.BulkProcessOutput{
		Key:       "abc",
		Name:      &name,
		Status:    "processing",
		Items:     10,
		Processed: 3,
		CreatedAt: now,
		UpdatedAt: now,
		ProcessNotifications: []dto.ProcessNotificationOutput{
			{Type: "uri", Value: "/x"},
		},
		Tags: []string{"a"},
	}

	projected := mapper.ProjectBulkProcess(out, []string{"key", "processed", "process_notifications.type"})
	m, ok := projected.(map[string]any)
	if !ok {
		t.Fatalf("type %T", projected)
	}
	if m["key"] != "abc" || m["processed"] != uint64(3) {
		t.Fatalf("map: %v", m)
	}
	notifs, ok := m["process_notifications"].([]map[string]any)
	if !ok || len(notifs) != 1 || notifs[0]["type"] != "uri" {
		t.Fatalf("notifications: %v", m["process_notifications"])
	}
	if _, hasValue := notifs[0]["value"]; hasValue {
		t.Fatal("value should be omitted")
	}

	raw, err := json.Marshal(mapper.ProjectBulkProcess(out, nil))
	if err != nil {
		t.Fatal(err)
	}
	if !json.Valid(raw) {
		t.Fatal("invalid json")
	}
}

func TestProjectBulkProcess_AllFields(t *testing.T) {
	t.Parallel()
	name := "job"
	svc := "wfa"
	clientID := int64(1)
	eventID := int64(2)
	userID := int64(3)
	userName := "Alice"
	userEmail := "a@example.com"
	now := time.Now().UTC().Truncate(time.Second)
	out := dto.BulkProcessOutput{
		Key:       "k",
		Name:      &name,
		Status:    "processing",
		ChunkSize: 2,
		SVC:       &svc,
		ClientID:  &clientID,
		EventID:   &eventID,
		Items:     5,
		Processed: 3,
		Failed:    1,
		Busy:      true,
		UserID:    &userID,
		UserName:  &userName,
		UserEmail: &userEmail,
		CreatedAt: now,
		UpdatedAt: now,
		Tags:      []string{"t1"},
		ProcessNotificationUsers: []int64{9},
		ProcessNotifications: []dto.ProcessNotificationOutput{
			{Type: "uri", Value: "/x"},
		},
	}

	allFields := []string{
		"key", "name", "status", "chunk_size", "svc", "client_id", "event_id",
		"items", "processed", "failed", "busy", "user_id", "user_name", "user_email",
		"created_at", "updated_at", "process_notification_users", "tags", "process_notifications",
	}
	m, ok := mapper.ProjectBulkProcess(out, allFields).(map[string]any)
	if !ok {
		t.Fatalf("type %T", mapper.ProjectBulkProcess(out, allFields))
	}
	for _, f := range allFields {
		if _, ok := m[f]; !ok {
			t.Fatalf("missing field %q in %v", f, m)
		}
	}

	valueOnly := mapper.ProjectBulkProcess(out, []string{"process_notifications.value"}).(map[string]any)
	rows := valueOnly["process_notifications"].([]map[string]any)
	if len(rows) != 1 || rows[0]["value"] != "/x" {
		t.Fatalf("value projection: %v", valueOnly)
	}
	if _, hasType := rows[0]["type"]; hasType {
		t.Fatal("type should be omitted")
	}
}

func TestProjectBulkProcess_UnknownFieldIgnored(t *testing.T) {
	t.Parallel()
	out := dto.BulkProcessOutput{Key: "k"}
	m := mapper.ProjectBulkProcess(out, []string{"key", "unknown_field"}).(map[string]any)
	if len(m) != 1 || m["key"] != "k" {
		t.Fatalf("map: %v", m)
	}
}

func TestProjectBulkProcessList(t *testing.T) {
	t.Parallel()
	name := "a"
	now := time.Now().UTC()
	list := dto.PaginatedBulkProcesses{
		CurrentPage: 1,
		LastPage:    1,
		Path:        "/v1/bulkProcesses",
		PerPage:     15,
		Total:       1,
		Data: []dto.BulkProcessOutput{{
			Key: "k1", Name: &name, Status: "created", ChunkSize: 1,
			CreatedAt: now, UpdatedAt: now,
			Tags: []string{}, ProcessNotifications: []dto.ProcessNotificationOutput{},
			ProcessNotificationUsers: []int64{},
		}},
	}
	from, to := 1, 1
	list.From, list.To = &from, &to

	full := mapper.ProjectBulkProcessList(list, nil)
	if _, ok := full.(dto.PaginatedBulkProcesses); !ok {
		t.Fatalf("expected full list type, got %T", full)
	}

	projected := mapper.ProjectBulkProcessList(list, []string{"key", "name"})
	raw, err := json.Marshal(projected)
	if err != nil {
		t.Fatal(err)
	}
	var decoded map[string]any
	if err := json.Unmarshal(raw, &decoded); err != nil {
		t.Fatal(err)
	}
	if decoded["total"].(float64) != 1 {
		t.Fatalf("total: %v", decoded["total"])
	}
	data, ok := decoded["data"].([]any)
	if !ok || len(data) != 1 {
		t.Fatalf("data: %v", decoded["data"])
	}
	row, ok := data[0].(map[string]any)
	if !ok || row["key"] != "k1" {
		t.Fatalf("row: %v", data[0])
	}
}
