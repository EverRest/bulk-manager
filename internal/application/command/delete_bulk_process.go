package command

import (
	"context"

	"m-bulk-manager-go/internal/application/port"
	"m-bulk-manager-go/internal/domain/repository"
	"m-bulk-manager-go/internal/domain/valueobject"
)

type DeleteBulkProcessUseCase struct {
	Processes     repository.BulkProcessRepository
	Tags          repository.TagRepository
	Notifications repository.NotificationRepository
	TmpAdmin      port.TmpQueueAdmin
	Notifier      port.Notifier
}

func NewDeleteBulkProcessUseCase(
	processes repository.BulkProcessRepository,
	tags repository.TagRepository,
	notifications repository.NotificationRepository,
	tmpAdmin port.TmpQueueAdmin,
	notifier port.Notifier,
) *DeleteBulkProcessUseCase {
	return &DeleteBulkProcessUseCase{
		Processes:     processes,
		Tags:          tags,
		Notifications: notifications,
		TmpAdmin:      tmpAdmin,
		Notifier:      notifier,
	}
}

func (uc *DeleteBulkProcessUseCase) Execute(ctx context.Context, key valueobject.ProcessKey) error {
	process, err := uc.Processes.FindByKey(ctx, key)
	if err != nil {
		return err
	}
	if err := uc.Notifier.NotifyBulkProcess(ctx, process, "deleting"); err != nil {
		return err
	}
	_ = uc.Notifications.DeleteByProcessKey(ctx, key)
	_ = uc.Tags.DeleteByProcessKey(ctx, key)
	if err := uc.Processes.DeleteChildren(ctx, key); err != nil {
		return err
	}
	_ = uc.TmpAdmin.DeleteBindings(ctx, key)
	return uc.Processes.Delete(ctx, key)
}
