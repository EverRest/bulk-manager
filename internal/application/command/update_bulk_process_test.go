package command_test

import (
	"context"
	"errors"
	"testing"

	"m-bulk-manager-go/internal/application/command"
	"m-bulk-manager-go/internal/application/dto"
	"m-bulk-manager-go/internal/application/mapper"
	"m-bulk-manager-go/internal/bootstrap"
	"m-bulk-manager-go/internal/domain/entity"
	domainerrors "m-bulk-manager-go/internal/domain/errors"
	"m-bulk-manager-go/internal/domain/service"
	"m-bulk-manager-go/internal/domain/valueobject"
	"m-bulk-manager-go/internal/infrastructure/memory"
)

func TestUpdateBulkProcessUseCase(t *testing.T) {
	mem := bootstrap.NewMemory()
	ctx := context.Background()
	key := mustKey(t, "upd-1")

	if _, err := mem.Create.Execute(ctx, dto.CreateBulkProcessInput{
		Key: key.String(), Name: "old", Items: 5, SVC: "wfa",
	}); err != nil {
		t.Fatal(err)
	}

	newName := "new"
	newItems := uint64(10)
	status := valueobject.StatusProcessing
	out, err := mem.Update.Execute(ctx, dto.UpdateBulkProcessInput{
		Key: key, Name: &newName, Items: &newItems, Status: &status,
		Tags:                     []string{"beta"},
		NotificationTargets:      []dto.NotificationTargetInput{{Type: "uri", Value: "/u"}},
		ProcessUserNotifications: []int64{99},
	})
	if err != nil {
		t.Fatal(err)
	}
	if out.Name == nil || *out.Name != "new" || out.Items != 10 {
		t.Fatalf("output: %+v", out)
	}
	if out.Status != valueobject.StatusProcessing.String() {
		t.Fatalf("status: %s", out.Status)
	}
	if len(out.Tags) != 1 || out.Tags[0] != "beta" {
		t.Fatalf("tags: %+v", out.Tags)
	}

	if _, err := mem.Update.Execute(ctx, dto.UpdateBulkProcessInput{
		Key: mustKey(t, "missing"), Name: &newName,
	}); err != domainerrors.ErrNotFound {
		t.Fatalf("err: %v", err)
	}
}

func TestUpdateBulkProcessUseCase_InvalidTag(t *testing.T) {
	mem := bootstrap.NewMemory()
	ctx := context.Background()
	key := mustKey(t, "upd-tag")

	if _, err := mem.Create.Execute(ctx, dto.CreateBulkProcessInput{Key: key.String(), Items: 1}); err != nil {
		t.Fatal(err)
	}
	if _, err := mem.Update.Execute(ctx, dto.UpdateBulkProcessInput{
		Key: key, Tags: []string{"bad tag"},
	}); err != domainerrors.ErrInvalidTag {
		t.Fatalf("err: %v", err)
	}
}

func TestUpdateBulkProcessUseCase_ChildProcessingBlocked(t *testing.T) {
	mem := bootstrap.NewMemory()
	ctx := context.Background()
	parent := "upd-parent"
	child := "upd-child"

	if _, err := mem.Create.Execute(ctx, dto.CreateBulkProcessInput{Key: parent, Items: 1}); err != nil {
		t.Fatal(err)
	}
	if _, err := mem.Create.Execute(ctx, dto.CreateBulkProcessInput{
		Key: child, ParentKey: parent, Items: 1,
	}); err != nil {
		t.Fatal(err)
	}

	status := valueobject.StatusProcessing
	if _, err := mem.Update.Execute(ctx, dto.UpdateBulkProcessInput{
		Key: mustKey(t, child), Status: &status,
	}); err != domainerrors.ErrParentNotFinished {
		t.Fatalf("err: %v", err)
	}
}

func TestUpdateBulkProcessUseCase_RevertInvalidProcessing(t *testing.T) {
	mem := bootstrap.NewMemory()
	ctx := context.Background()
	key := mustKey(t, "revert")

	if _, err := mem.Create.Execute(ctx, dto.CreateBulkProcessInput{Key: key.String(), Items: 1}); err != nil {
		t.Fatal(err)
	}
	finished := valueobject.StatusFinished
	if _, err := mem.Update.Execute(ctx, dto.UpdateBulkProcessInput{Key: key, Status: &finished}); err != nil {
		t.Fatal(err)
	}

	processing := valueobject.StatusProcessing
	out, err := mem.Update.Execute(ctx, dto.UpdateBulkProcessInput{Key: key, Status: &processing})
	if err != nil {
		t.Fatal(err)
	}
	if out.Status != valueobject.StatusFinished.String() {
		t.Fatalf("should revert to finished, got %s", out.Status)
	}
}

func TestUpdateBulkProcessUseCase_NilEnricher(t *testing.T) {
	repos := memory.NewRepos()
	lifecycle := service.NewProcessLifecyclePolicy()
	parentChild := service.NewParentChildPolicy()
	tagPolicy := service.NewTagPolicy()
	create := command.NewCreateBulkProcessUseCase(
		repos.Processes, repos.Tags, repos.Notifications,
		lifecycle, parentChild, tagPolicy, memory.NoopNotifier{}, nil,
	)
	update := command.NewUpdateBulkProcessUseCase(
		repos.Processes, repos.Tags, repos.Notifications,
		lifecycle, parentChild, tagPolicy, memory.NoopNotifier{}, nil,
	)
	ctx := context.Background()
	key := mustKey(t, "no-enrich")
	if _, err := create.Execute(ctx, dto.CreateBulkProcessInput{Key: key.String(), Items: 1}); err != nil {
		t.Fatal(err)
	}
	name := "x"
	out, err := update.Execute(ctx, dto.UpdateBulkProcessInput{Key: key, Name: &name})
	if err != nil {
		t.Fatal(err)
	}
	if out.Key != key.String() || out.Name == nil || *out.Name != "x" {
		t.Fatalf("output: %+v", out)
	}
}

func TestUpdateBulkProcessUseCase_NotifierError(t *testing.T) {
	repos := memory.NewRepos()
	want := errors.New("notify failed")
	notifier := failingNotifier{err: want}
	enricher := &mapper.ProcessEnricher{Tags: repos.Tags, Notifications: repos.Notifications}
	lifecycle := service.NewProcessLifecyclePolicy()
	parentChild := service.NewParentChildPolicy()
	tagPolicy := service.NewTagPolicy()
	create := command.NewCreateBulkProcessUseCase(
		repos.Processes, repos.Tags, repos.Notifications,
		lifecycle, parentChild, tagPolicy, memory.NoopNotifier{}, enricher,
	)
	update := command.NewUpdateBulkProcessUseCase(
		repos.Processes, repos.Tags, repos.Notifications,
		lifecycle, parentChild, tagPolicy, notifier, enricher,
	)
	ctx := context.Background()
	key := mustKey(t, "notify-err")
	if _, err := create.Execute(ctx, dto.CreateBulkProcessInput{Key: key.String(), Items: 1}); err != nil {
		t.Fatal(err)
	}
	name := "x"
	if _, err := update.Execute(ctx, dto.UpdateBulkProcessInput{Key: key, Name: &name}); !errors.Is(err, want) {
		t.Fatalf("err: %v", err)
	}
}

type failingNotifier struct {
	err error
}

func (f failingNotifier) NotifyBulkProcess(context.Context, *entity.BulkProcess, string) error {
	return f.err
}
