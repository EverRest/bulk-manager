package command_test

import (
	"context"
	"errors"
	"testing"

	"m-bulk-manager-go/internal/application/command"
	"m-bulk-manager-go/internal/application/dto"
	"m-bulk-manager-go/internal/bootstrap"
	domainerrors "m-bulk-manager-go/internal/domain/errors"
	"m-bulk-manager-go/internal/infrastructure/memory"
)

func TestDeleteBulkProcessUseCase_NotFound(t *testing.T) {
	mem := bootstrap.NewMemory()
	err := mem.Delete.Execute(context.Background(), mustKey(t, "missing"))
	if err != domainerrors.ErrNotFound {
		t.Fatalf("err: %v", err)
	}
}

func TestDeleteBulkProcessUseCase_NotifyPath(t *testing.T) {
	mem := bootstrap.NewMemory()
	notifier := &memory.RecordingNotifier{}
	deleteUC := command.NewDeleteBulkProcessUseCase(
		mem.Repos.Processes, mem.Repos.Tags, mem.Repos.Notifications, memory.NoopTmpAdmin{}, notifier,
	)
	ctx := context.Background()
	key := mustKey(t, "del-notify")
	if _, err := mem.Create.Execute(ctx, dto.CreateBulkProcessInput{Key: key.String(), Items: 1}); err != nil {
		t.Fatal(err)
	}
	if err := deleteUC.Execute(ctx, key); err != nil {
		t.Fatal(err)
	}
	calls := notifier.Snapshot()
	if len(calls) != 1 || calls[0].Phase != "deleting" || calls[0].Key != key.String() {
		t.Fatalf("calls: %+v", calls)
	}
}

func TestDeleteBulkProcessUseCase_NotifierError(t *testing.T) {
	mem := bootstrap.NewMemory()
	want := errors.New("delete notify failed")
	deleteUC := command.NewDeleteBulkProcessUseCase(
		mem.Repos.Processes, mem.Repos.Tags, mem.Repos.Notifications, memory.NoopTmpAdmin{},
		failingNotifier{err: want},
	)
	ctx := context.Background()
	key := mustKey(t, "del-notify-err")
	if _, err := mem.Create.Execute(ctx, dto.CreateBulkProcessInput{Key: key.String(), Items: 1}); err != nil {
		t.Fatal(err)
	}
	if err := deleteUC.Execute(ctx, key); !errors.Is(err, want) {
		t.Fatalf("err: %v", err)
	}
}
