package command

import (
	"context"

	"m-bulk-manager-go/internal/application/dto"
	"m-bulk-manager-go/internal/application/mapper"
	"m-bulk-manager-go/internal/application/port"
	"m-bulk-manager-go/internal/domain/entity"
	"m-bulk-manager-go/internal/domain/repository"
	"m-bulk-manager-go/internal/domain/service"
	"m-bulk-manager-go/internal/domain/valueobject"
)

type UpdateBulkProcessUseCase struct {
	Processes     repository.BulkProcessRepository
	Tags          repository.TagRepository
	Notifications repository.NotificationRepository
	Lifecycle     LifecyclePolicy
	ParentChild   *service.ParentChildPolicy
	TagPolicy     *service.TagPolicy
	Notifier      port.Notifier
	Enricher      *mapper.ProcessEnricher
}

func NewUpdateBulkProcessUseCase(
	processes repository.BulkProcessRepository,
	tags repository.TagRepository,
	notifications repository.NotificationRepository,
	lifecycle LifecyclePolicy,
	parentChild *service.ParentChildPolicy,
	tagPolicy *service.TagPolicy,
	notifier port.Notifier,
	enricher *mapper.ProcessEnricher,
) *UpdateBulkProcessUseCase {
	return &UpdateBulkProcessUseCase{
		Processes:     processes,
		Tags:          tags,
		Notifications: notifications,
		Lifecycle:     lifecycle,
		ParentChild:   parentChild,
		TagPolicy:     tagPolicy,
		Notifier:      notifier,
		Enricher:      enricher,
	}
}

func (uc *UpdateBulkProcessUseCase) Execute(ctx context.Context, input dto.UpdateBulkProcessInput) (dto.BulkProcessOutput, error) {
	process, err := uc.Processes.FindByKey(ctx, input.Key)
	if err != nil {
		return dto.BulkProcessOutput{}, err
	}

	oldStatus := process.Status

	if input.Name != nil {
		process.Name = *input.Name
	}
	if input.Status != nil {
		process.Status = *input.Status
	}
	if input.ChunkSize != nil {
		process.ChunkSize = *input.ChunkSize
	}
	if input.SVC != nil {
		process.SVC = *input.SVC
	}
	if input.Items != nil {
		process.Items = *input.Items
	}

	if err := uc.applyProcessing(ctx, process, oldStatus); err != nil {
		return dto.BulkProcessOutput{}, err
	}

	if err := uc.Notifier.NotifyBulkProcess(ctx, process, "updating"); err != nil {
		return dto.BulkProcessOutput{}, err
	}

	if err := uc.Processes.Save(ctx, process); err != nil {
		return dto.BulkProcessOutput{}, err
	}

	if len(input.Tags) > 0 {
		tags, err := uc.parseTags(input.Tags)
		if err != nil {
			return dto.BulkProcessOutput{}, err
		}
		if err := uc.Tags.Append(ctx, input.Key, tags); err != nil {
			return dto.BulkProcessOutput{}, err
		}
		process.Tags = append(process.Tags, tags...)
	}

	targets := make([]repository.NotificationTarget, 0, len(input.NotificationTargets))
	for _, t := range input.NotificationTargets {
		targets = append(targets, repository.NotificationTarget{Type: t.Type, Value: t.Value})
	}
	if len(targets) > 0 || len(input.ProcessUserNotifications) > 0 {
		if err := uc.Notifications.Append(ctx, input.Key, targets, input.ProcessUserNotifications); err != nil {
			return dto.BulkProcessOutput{}, err
		}
	}

	return uc.enrichOutput(ctx, input.Key, mapper.BulkProcessToOutput(process))
}

func (uc *UpdateBulkProcessUseCase) enrichOutput(ctx context.Context, key valueobject.ProcessKey, out dto.BulkProcessOutput) (dto.BulkProcessOutput, error) {
	if uc.Enricher == nil {
		return out, nil
	}
	return uc.Enricher.Enrich(ctx, key, out)
}

func (uc *UpdateBulkProcessUseCase) parseTags(raw []string) ([]valueobject.Tag, error) {
	var tags []valueobject.Tag
	for _, r := range raw {
		t, err := uc.TagPolicy.Validate(r)
		if err != nil {
			return nil, err
		}
		tags = append(tags, t)
	}
	return tags, nil
}

func (uc *UpdateBulkProcessUseCase) applyProcessing(ctx context.Context, process *entity.BulkProcess, oldStatus valueobject.ProcessStatus) error {
	if process.Status != valueobject.StatusProcessing {
		return nil
	}
	if !uc.Lifecycle.CanActivateRunner(oldStatus, process.Status) {
		if oldStatus != valueobject.StatusProcessing {
			process.Status = oldStatus
		}
		return nil
	}
	if process.ParentKey == nil {
		return nil
	}
	parent, err := uc.Processes.FindByKey(ctx, *process.ParentKey)
	if err != nil {
		return err
	}
	return uc.ParentChild.CanStartChild(process, parent)
}
