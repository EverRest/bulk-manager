package command_test

import (
	"context"
	"testing"

	"m-bulk-manager-go/internal/application/command"
	"m-bulk-manager-go/internal/application/dto"
	"m-bulk-manager-go/internal/application/mapper"
	"m-bulk-manager-go/internal/application/query"
	"m-bulk-manager-go/internal/domain/service"
	"m-bulk-manager-go/internal/domain/valueobject"
	"m-bulk-manager-go/internal/infrastructure/memory"
)

func TestLiveNotifications_CreateDelete(t *testing.T) {
	repos := memory.NewRepos()
	notifier := &memory.RecordingNotifier{}
	lifecycle := service.NewProcessLifecyclePolicy()
	parentChild := service.NewParentChildPolicy()
	tagPolicy := service.NewTagPolicy()
	enricher := &mapper.ProcessEnricher{Tags: repos.Tags, Notifications: repos.Notifications}
	tmpAdmin := memory.NoopTmpAdmin{}

	create := command.NewCreateBulkProcessUseCase(
		repos.Processes, repos.Tags, repos.Notifications,
		lifecycle, parentChild, tagPolicy, notifier, enricher,
	)
	deleteUC := command.NewDeleteBulkProcessUseCase(
		repos.Processes, repos.Tags, repos.Notifications, tmpAdmin, notifier,
	)

	ctx := context.Background()
	key := "notify-create-del"

	if _, err := create.Execute(ctx, dto.CreateBulkProcessInput{Key: key, Items: 1}); err != nil {
		t.Fatal(err)
	}
	if err := deleteUC.Execute(ctx, mustKey(t, key)); err != nil {
		t.Fatal(err)
	}

	calls := notifier.Snapshot()
	if len(calls) != 2 {
		t.Fatalf("calls: %+v", calls)
	}
	if calls[0].Phase != "created" || calls[0].Key != key {
		t.Fatalf("create call: %+v", calls[0])
	}
	if calls[1].Phase != "deleting" || calls[1].Key != key {
		t.Fatalf("delete call: %+v", calls[1])
	}
}

func TestLiveNotifications_ProcessInformProgressAndFinished(t *testing.T) {
	repos := memory.NewRepos()
	notifier := &memory.RecordingNotifier{}
	lifecycle := service.NewProcessLifecyclePolicy()
	parentChild := service.NewParentChildPolicy()
	tagPolicy := service.NewTagPolicy()
	enricher := &mapper.ProcessEnricher{Tags: repos.Tags, Notifications: repos.Notifications}
	informLog := service.NewInformLogPolicy()
	completion := service.NewCompletionPolicy()
	tmpAdmin := memory.NoopTmpAdmin{}
	audit := memory.NoopAudit{}

	update := command.NewUpdateBulkProcessUseCase(
		repos.Processes, repos.Tags, repos.Notifications,
		lifecycle, parentChild, tagPolicy, notifier, enricher,
	)
	startChildren := command.NewStartEligibleChildrenUseCase(repos.Processes, parentChild, update)
	processInform := command.NewProcessInformUseCase(
		repos.Processes, repos.Errors, informLog, completion, tmpAdmin, audit, notifier, startChildren,
	)
	create := command.NewCreateBulkProcessUseCase(
		repos.Processes, repos.Tags, repos.Notifications,
		lifecycle, parentChild, tagPolicy, notifier, enricher,
	)
	get := query.NewGetBulkProcessUseCase(repos.Processes, enricher)

	ctx := context.Background()
	key := "notify-inform"

	if _, err := create.Execute(ctx, dto.CreateBulkProcessInput{
		Key: key, Items: 2, Status: valueobject.StatusProcessing,
	}); err != nil {
		t.Fatal(err)
	}
	notifier.Calls = nil

	if err := processInform.Execute(ctx, dto.InformMessage{
		Key:  key,
		Logs: []dto.ConsumeLog{{Status: 0, Payload: `{}`}},
	}); err != nil {
		t.Fatal(err)
	}

	calls := notifier.Snapshot()
	if len(calls) != 1 {
		t.Fatalf("partial inform calls: %+v", calls)
	}
	if calls[0].Phase != "updating" {
		t.Fatalf("partial phase: %s", calls[0].Phase)
	}

	if err := processInform.Execute(ctx, dto.InformMessage{
		Key:  key,
		Logs: []dto.ConsumeLog{{Status: 0, Payload: `{}`}},
	}); err != nil {
		t.Fatal(err)
	}

	calls = notifier.Snapshot()
	if len(calls) != 3 {
		t.Fatalf("after finish calls: %+v", calls)
	}
	if calls[1].Phase != "updating" || calls[2].Phase != "updating" {
		t.Fatalf("finish phases: %+v", calls[1:])
	}

	got, err := get.Execute(ctx, mustKey(t, key))
	if err != nil {
		t.Fatal(err)
	}
	if got.Status != valueobject.StatusFinished.String() {
		t.Fatalf("status: %s", got.Status)
	}
}
