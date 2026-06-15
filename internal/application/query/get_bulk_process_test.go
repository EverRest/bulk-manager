package query_test

import (
	"context"
	"testing"

	"m-bulk-manager-go/internal/application/dto"
	"m-bulk-manager-go/internal/bootstrap"
	domainerrors "m-bulk-manager-go/internal/domain/errors"
	"m-bulk-manager-go/internal/domain/valueobject"
)

func TestGetBulkProcessUseCase(t *testing.T) {
	mem := bootstrap.NewMemory()
	ctx := context.Background()
	key := mustKey(t, "get-1")

	if _, err := mem.Create.Execute(ctx, dto.CreateBulkProcessInput{
		Key: key.String(), Name: "job", Items: 3, SVC: "wfa", Tags: []string{"alpha"},
		NotificationTargets:      []dto.NotificationTargetInput{{Type: "uri", Value: "/n"}},
		ProcessUserNotifications: []int64{7},
	}); err != nil {
		t.Fatal(err)
	}

	got, err := mem.GetBulkProcess.Execute(ctx, key)
	if err != nil {
		t.Fatal(err)
	}
	if got.Key != key.String() || got.Items != 3 {
		t.Fatalf("unexpected: %+v", got)
	}
	if len(got.Tags) != 1 || len(got.ProcessNotifications) != 1 || len(got.ProcessNotificationUsers) != 1 {
		t.Fatalf("enriched relations: tags=%v notifs=%v users=%v", got.Tags, got.ProcessNotifications, got.ProcessNotificationUsers)
	}

	if _, err := mem.GetBulkProcess.Execute(ctx, mustKey(t, "missing")); err == nil {
		t.Fatal("expected not found")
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

func TestGetBulkProcessUseCase_NotFound(t *testing.T) {
	mem := bootstrap.NewMemory()
	_, err := mem.GetBulkProcess.Execute(context.Background(), mustKey(t, "nope"))
	if err != domainerrors.ErrNotFound {
		t.Fatalf("err: %v", err)
	}
}
