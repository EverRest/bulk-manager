package mapper_test

import (
	"context"
	"errors"
	"testing"
	"time"

	"m-bulk-manager-go/internal/application/dto"
	"m-bulk-manager-go/internal/application/mapper"
	"m-bulk-manager-go/internal/domain/entity"
	"m-bulk-manager-go/internal/domain/repository"
	"m-bulk-manager-go/internal/domain/valueobject"
	"m-bulk-manager-go/internal/infrastructure/memory"
)

func TestProcessEnricher_PHPParityFields(t *testing.T) {
	repos := memory.NewRepos()
	ctx := context.Background()
	key, err := valueobject.NewProcessKey("enrich-1")
	if err != nil {
		t.Fatal(err)
	}

	now := time.Now().UTC()
	p := &entity.BulkProcess{
		Key:       key,
		Status:    valueobject.StatusCreated,
		ChunkSize: valueobject.ChunkSize(1),
		CreatedAt: now,
		UpdatedAt: now,
	}
	if err := repos.Processes.Save(ctx, p); err != nil {
		t.Fatal(err)
	}
	tag, err := valueobject.NewTag("alpha")
	if err != nil {
		t.Fatal(err)
	}
	if err := repos.Tags.Append(ctx, key, []valueobject.Tag{tag}); err != nil {
		t.Fatal(err)
	}
	if err := repos.Notifications.Append(ctx, key,
		[]repository.NotificationTarget{{Type: "uri", Value: "prova/esempio/uri1"}},
		[]int64{21, 24},
	); err != nil {
		t.Fatal(err)
	}

	enricher := &mapper.ProcessEnricher{Tags: repos.Tags, Notifications: repos.Notifications}
	out, err := enricher.Enrich(ctx, key, mapper.BulkProcessToOutput(p))
	if err != nil {
		t.Fatal(err)
	}
	if len(out.Tags) != 1 || out.Tags[0] != "alpha" {
		t.Fatalf("tags: %+v", out.Tags)
	}
	if len(out.ProcessNotifications) != 1 || out.ProcessNotifications[0].Type != "uri" {
		t.Fatalf("notifications: %+v", out.ProcessNotifications)
	}
	if len(out.ProcessNotificationUsers) != 2 || out.ProcessNotificationUsers[0] != 21 {
		t.Fatalf("users: %+v", out.ProcessNotificationUsers)
	}
}

func TestProcessEnricher_PreservesExistingTagsSlice(t *testing.T) {
	key, err := valueobject.NewProcessKey("pre-tags")
	if err != nil {
		t.Fatal(err)
	}
	enricher := &mapper.ProcessEnricher{
		Tags:          stubTagRepo{tags: []string{"from-repo"}},
		Notifications: stubNotificationRepo{},
	}
	out, err := enricher.Enrich(context.Background(), key, dto.BulkProcessOutput{
		Key: key.String(), Tags: []string{"from-output"},
	})
	if err != nil {
		t.Fatal(err)
	}
	if len(out.Tags) != 1 || out.Tags[0] != "from-repo" {
		t.Fatalf("tags replaced from repo: %+v", out.Tags)
	}
}

type stubNotificationRepo struct{}

func (stubNotificationRepo) Append(context.Context, valueobject.ProcessKey, []repository.NotificationTarget, []int64) error {
	return nil
}

func (stubNotificationRepo) DeleteByProcessKey(context.Context, valueobject.ProcessKey) error {
	return nil
}

func (stubNotificationRepo) ListByProcessKey(context.Context, valueobject.ProcessKey) ([]repository.NotificationTarget, []int64, error) {
	return nil, nil, nil
}

func TestProcessEnricher_NilTagsFromRepo(t *testing.T) {
	key, err := valueobject.NewProcessKey("nil-tags")
	if err != nil {
		t.Fatal(err)
	}
	enricher := &mapper.ProcessEnricher{
		Tags:          stubTagRepo{tags: nil},
		Notifications: stubNotificationRepo{},
	}
	out, err := enricher.Enrich(context.Background(), key, dto.BulkProcessOutput{Key: key.String()})
	if err != nil {
		t.Fatal(err)
	}
	if out.Tags == nil || len(out.Tags) != 0 {
		t.Fatalf("tags: %+v", out.Tags)
	}
}

func TestProcessEnricher_Nil(t *testing.T) {
	t.Parallel()
	var enricher *mapper.ProcessEnricher
	key, err := valueobject.NewProcessKey("nil-enrich")
	if err != nil {
		t.Fatal(err)
	}
	out, err := enricher.Enrich(context.Background(), key, dto.BulkProcessOutput{Key: "nil-enrich"})
	if err != nil {
		t.Fatal(err)
	}
	if out.Tags == nil || out.ProcessNotifications == nil || out.ProcessNotificationUsers == nil {
		t.Fatalf("expected empty slices: %+v", out)
	}
}

func TestProcessEnricher_EmptyRelationsFromRepo(t *testing.T) {
	repos := memory.NewRepos()
	ctx := context.Background()
	key, err := valueobject.NewProcessKey("empty-rel")
	if err != nil {
		t.Fatal(err)
	}
	now := time.Now().UTC()
	p := &entity.BulkProcess{Key: key, Status: valueobject.StatusCreated, ChunkSize: 1, CreatedAt: now, UpdatedAt: now}
	if err := repos.Processes.Save(ctx, p); err != nil {
		t.Fatal(err)
	}

	enricher := &mapper.ProcessEnricher{Tags: repos.Tags, Notifications: repos.Notifications}
	out, err := enricher.Enrich(ctx, key, mapper.BulkProcessToOutput(p))
	if err != nil {
		t.Fatal(err)
	}
	if len(out.Tags) != 0 || len(out.ProcessNotifications) != 0 || len(out.ProcessNotificationUsers) != 0 {
		t.Fatalf("expected empty relations: %+v", out)
	}
}

func TestProcessEnricher_TagsError(t *testing.T) {
	key, err := valueobject.NewProcessKey("tag-err")
	if err != nil {
		t.Fatal(err)
	}
	want := errors.New("tags failed")
	enricher := &mapper.ProcessEnricher{
		Tags:          failingTagRepo{err: want},
		Notifications: memory.NewRepos().Notifications,
	}
	_, err = enricher.Enrich(context.Background(), key, dto.BulkProcessOutput{Key: key.String()})
	if !errors.Is(err, want) {
		t.Fatalf("err: %v", err)
	}
}

func TestProcessEnricher_NotificationsError(t *testing.T) {
	key, err := valueobject.NewProcessKey("notif-err")
	if err != nil {
		t.Fatal(err)
	}
	want := errors.New("notifications failed")
	enricher := &mapper.ProcessEnricher{
		Tags:          stubTagRepo{tags: []string{}},
		Notifications: failingNotificationRepo{err: want},
	}
	_, err = enricher.Enrich(context.Background(), key, dto.BulkProcessOutput{Key: key.String()})
	if !errors.Is(err, want) {
		t.Fatalf("err: %v", err)
	}
}

type stubTagRepo struct {
	tags []string
}

func (s stubTagRepo) Append(context.Context, valueobject.ProcessKey, []valueobject.Tag) error {
	return nil
}

func (s stubTagRepo) DeleteByProcessKey(context.Context, valueobject.ProcessKey) error {
	return nil
}

func (s stubTagRepo) ListByProcessKey(context.Context, valueobject.ProcessKey) ([]string, error) {
	return s.tags, nil
}

type failingTagRepo struct {
	err error
}

func (f failingTagRepo) Append(context.Context, valueobject.ProcessKey, []valueobject.Tag) error {
	return nil
}

func (f failingTagRepo) DeleteByProcessKey(context.Context, valueobject.ProcessKey) error {
	return nil
}

func (f failingTagRepo) ListByProcessKey(context.Context, valueobject.ProcessKey) ([]string, error) {
	return nil, f.err
}

type failingNotificationRepo struct {
	err error
}

func (f failingNotificationRepo) Append(context.Context, valueobject.ProcessKey, []repository.NotificationTarget, []int64) error {
	return nil
}

func (f failingNotificationRepo) DeleteByProcessKey(context.Context, valueobject.ProcessKey) error {
	return nil
}

func (f failingNotificationRepo) ListByProcessKey(context.Context, valueobject.ProcessKey) ([]repository.NotificationTarget, []int64, error) {
	return nil, nil, f.err
}
