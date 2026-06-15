package memory

import (
	"context"
	"testing"

	"m-bulk-manager-go/internal/domain/entity"
	domainerrors "m-bulk-manager-go/internal/domain/errors"
	"m-bulk-manager-go/internal/domain/repository"
	"m-bulk-manager-go/internal/domain/valueobject"
)

func TestNewRepos(t *testing.T) {
	t.Parallel()
	repos := NewRepos()
	if repos.Processes == nil || repos.Errors == nil || repos.Tags == nil || repos.Notifications == nil {
		t.Fatal("NewRepos should wire all repositories")
	}
}

func TestRepos_adapters(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	repos := NewRepos()

	proc := testProcess("k1", nil)
	if err := repos.Processes.Save(ctx, proc); err != nil {
		t.Fatal(err)
	}

	tag, _ := valueobject.NewTag("vip")
	if err := repos.Tags.Append(ctx, proc.Key, []valueobject.Tag{tag}); err != nil {
		t.Fatal(err)
	}
	tags, err := repos.Tags.ListByProcessKey(ctx, proc.Key)
	if err != nil || len(tags) != 1 || tags[0] != "vip" {
		t.Fatalf("tags: %v err=%v", tags, err)
	}
	if err := repos.Tags.DeleteByProcessKey(ctx, proc.Key); err != nil {
		t.Fatal(err)
	}
	tags, err = repos.Tags.ListByProcessKey(ctx, proc.Key)
	if err != nil || len(tags) != 0 {
		t.Fatalf("after delete tags: %v err=%v", tags, err)
	}

	targets := []repository.NotificationTarget{{Type: "uri", Value: "/x"}}
	if err := repos.Notifications.Append(ctx, proc.Key, targets, []int64{99}); err != nil {
		t.Fatal(err)
	}
	gotTargets, users, err := repos.Notifications.ListByProcessKey(ctx, proc.Key)
	if err != nil || len(gotTargets) != 1 || len(users) != 1 || users[0] != 99 {
		t.Fatalf("notifications: targets=%+v users=%v err=%v", gotTargets, users, err)
	}
	if err := repos.Notifications.DeleteByProcessKey(ctx, proc.Key); err != nil {
		t.Fatal(err)
	}
	gotTargets, users, err = repos.Notifications.ListByProcessKey(ctx, proc.Key)
	if err != nil || len(gotTargets) != 0 || len(users) != 0 {
		t.Fatalf("after delete notifications: targets=%v users=%v err=%v", gotTargets, users, err)
	}

	rec := &entity.BulkProcessError{
		BulkProcessKey: proc.Key,
		Status:         entity.ErrorStatusFailed,
		Message:        "fail",
	}
	if err := repos.Errors.Save(ctx, rec); err != nil {
		t.Fatal(err)
	}
	errs, total, err := repos.Errors.FindByProcessKey(ctx, proc.Key, repository.Page{Number: 1, PerPage: 10})
	if err != nil || total != 1 || len(errs) != 1 || errs[0].Message != "fail" {
		t.Fatalf("errors: total=%d errs=%+v err=%v", total, errs, err)
	}

	if err := repos.Tags.Append(ctx, valueobject.ProcessKey("missing"), nil); err != domainerrors.ErrNotFound {
		t.Fatalf("tag append missing: %v", err)
	}
}
