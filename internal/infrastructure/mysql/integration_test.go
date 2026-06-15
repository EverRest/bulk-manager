//go:build integration

package mysql_test

import (
	"context"
	"testing"
	"time"

	"m-bulk-manager-go/internal/config"
	"m-bulk-manager-go/internal/domain/entity"
	"m-bulk-manager-go/internal/domain/repository"
	"m-bulk-manager-go/internal/domain/valueobject"
	mysqlrepo "m-bulk-manager-go/internal/infrastructure/mysql"
)

func openIntegrationDB(t *testing.T) *mysqlrepo.BulkProcessRepository {
	t.Helper()
	db, err := mysqlrepo.Open(config.Load().MySQL)
	if err != nil {
		t.Skip("mysql unavailable:", err)
	}
	t.Cleanup(func() { _ = db.Close() })
	return mysqlrepo.NewBulkProcessRepository(db)
}

func TestIntegration_BulkProcessRepository_Lifecycle(t *testing.T) {
	repo := openIntegrationDB(t)
	ctx := context.Background()
	key, _ := valueobject.NewProcessKey("it-" + time.Now().Format("150405.000000"))
	now := time.Now().UTC()

	process := &entity.BulkProcess{
		Key: key, Name: "integration", Status: valueobject.StatusProcessing,
		ChunkSize: 1, SVC: "wfa", Items: 2, CreatedAt: now, UpdatedAt: now,
	}
	if err := repo.Save(ctx, process); err != nil {
		t.Fatal(err)
	}

	got, err := repo.FindByKey(ctx, key)
	if err != nil || got.Key.String() != key.String() {
		t.Fatalf("FindByKey: %+v err=%v", got, err)
	}

	keys, err := repo.FindProcessingKeys(ctx)
	if err != nil {
		t.Fatal(err)
	}
	found := false
	for _, k := range keys {
		if k.String() == key.String() {
			found = true
			break
		}
	}
	if !found {
		t.Fatalf("processing keys: %v", keys)
	}

	list, total, err := repo.FindFiltered(ctx, repository.BulkProcessFilter{SVC: "wfa"}, repository.Page{Number: 1, PerPage: 10})
	if err != nil || total == 0 {
		t.Fatalf("FindFiltered: total=%d err=%v", total, err)
	}
	_ = list

	if err := repo.Delete(ctx, key); err != nil {
		t.Fatal(err)
	}
}

func TestIntegration_ErrorRepository(t *testing.T) {
	db, err := mysqlrepo.Open(config.Load().MySQL)
	if err != nil {
		t.Skip("mysql unavailable:", err)
	}
	t.Cleanup(func() { _ = db.Close() })

	processes := mysqlrepo.NewBulkProcessRepository(db)
	errorsRepo := mysqlrepo.NewErrorRepository(db)
	ctx := context.Background()
	key, _ := valueobject.NewProcessKey("it-err-" + time.Now().Format("150405.000000"))
	now := time.Now().UTC()

	if err := processes.Save(ctx, &entity.BulkProcess{
		Key: key, Status: valueobject.StatusProcessing, ChunkSize: 1, CreatedAt: now, UpdatedAt: now,
	}); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = processes.Delete(ctx, key) })

	if err := errorsRepo.Save(ctx, &entity.BulkProcessError{
		BulkProcessKey: key,
		Payload:        "payload",
		Message:        "message",
		Status:         entity.ErrorStatusFailed,
		CreatedAt:      now,
		UpdatedAt:      now,
	}); err != nil {
		t.Fatal(err)
	}
	rows, total, err := errorsRepo.FindByProcessKey(ctx, key, repository.Page{Number: 1, PerPage: 10})
	if err != nil || total == 0 || len(rows) == 0 {
		t.Fatalf("errors: total=%d len=%d err=%v", total, len(rows), err)
	}
}

func TestIntegration_TagAndNotificationRepositories(t *testing.T) {
	db, err := mysqlrepo.Open(config.Load().MySQL)
	if err != nil {
		t.Skip("mysql unavailable:", err)
	}
	t.Cleanup(func() { _ = db.Close() })

	processes := mysqlrepo.NewBulkProcessRepository(db)
	tags := mysqlrepo.NewTagRepository(db)
	notifications := mysqlrepo.NewNotificationRepository(db)
	ctx := context.Background()
	key, _ := valueobject.NewProcessKey("it-rel-" + time.Now().Format("150405.000000"))
	now := time.Now().UTC()

	if err := processes.Save(ctx, &entity.BulkProcess{
		Key: key, Status: valueobject.StatusCreated, ChunkSize: 1, CreatedAt: now, UpdatedAt: now,
	}); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = processes.Delete(ctx, key) })

	tagA, _ := valueobject.NewTag("a")
	tagB, _ := valueobject.NewTag("b")
	if err := tags.Append(ctx, key, []valueobject.Tag{tagA, tagB}); err != nil {
		t.Fatal(err)
	}
	tagList, err := tags.ListByProcessKey(ctx, key)
	if err != nil || len(tagList) != 2 {
		t.Fatalf("tags: %+v err=%v", tagList, err)
	}

	if err := notifications.Append(ctx, key, []repository.NotificationTarget{
		{Type: "email", Value: "u@test.com"},
	}, nil); err != nil {
		t.Fatal(err)
	}
	nTargets, nUsers, err := notifications.ListByProcessKey(ctx, key)
	if err != nil || len(nTargets) != 1 {
		t.Fatalf("notifications: %+v users=%v err=%v", nTargets, nUsers, err)
	}

	if err := tags.DeleteByProcessKey(ctx, key); err != nil {
		t.Fatal(err)
	}
	if err := notifications.DeleteByProcessKey(ctx, key); err != nil {
		t.Fatal(err)
	}
}
