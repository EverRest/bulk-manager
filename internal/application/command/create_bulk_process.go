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

type CreateBulkProcessUseCase struct {
	Processes     repository.BulkProcessRepository
	Tags          repository.TagRepository
	Notifications repository.NotificationRepository
	Lifecycle     LifecyclePolicy
	ParentChild   *service.ParentChildPolicy
	TagPolicy     *service.TagPolicy
	Notifier      port.Notifier
	Enricher      *mapper.ProcessEnricher
}

func NewCreateBulkProcessUseCase(
	processes repository.BulkProcessRepository,
	tags repository.TagRepository,
	notifications repository.NotificationRepository,
	lifecycle LifecyclePolicy,
	parentChild *service.ParentChildPolicy,
	tagPolicy *service.TagPolicy,
	notifier port.Notifier,
	enricher *mapper.ProcessEnricher,
) *CreateBulkProcessUseCase {
	return &CreateBulkProcessUseCase{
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

func (uc *CreateBulkProcessUseCase) Execute(ctx context.Context, input dto.CreateBulkProcessInput) (dto.BulkProcessOutput, error) {
	key, err := valueobject.NewProcessKey(input.Key)
	if err != nil {
		return dto.BulkProcessOutput{}, err
	}
	status := input.Status
	if status == "" {
		status = valueobject.StatusCreated
	}
	chunk := input.ChunkSize
	if chunk <= 0 {
		chunk = 1
	}

	process := &entity.BulkProcess{
		Key:       key,
		Name:      input.Name,
		Status:    status,
		Busy:      false,
		ChunkSize: chunk,
		SVC:       input.SVC,
		Items:     input.Items,
		ClientID:  input.ClientID,
		EventID:   input.EventID,
		UserID:    input.UserID,
		UserEmail: input.UserEmail,
		UserName:  input.UserName,
	}
	if input.ParentKey != "" {
		pk, err := valueobject.NewProcessKey(input.ParentKey)
		if err != nil {
			return dto.BulkProcessOutput{}, err
		}
		process.ParentKey = &pk
	}

	oldStatus := valueobject.StatusCreated
	if err := uc.applyProcessing(ctx, process, oldStatus); err != nil {
		return dto.BulkProcessOutput{}, err
	}

	if err := uc.Processes.Save(ctx, process); err != nil {
		return dto.BulkProcessOutput{}, err
	}

	if tags, err := uc.parseTags(input.Tags); err != nil {
		return dto.BulkProcessOutput{}, err
	} else if len(tags) > 0 {
		if err := uc.Tags.Append(ctx, key, tags); err != nil {
			return dto.BulkProcessOutput{}, err
		}
		process.Tags = append(process.Tags, tags...)
	}

	targets := make([]repository.NotificationTarget, 0, len(input.NotificationTargets))
	for _, t := range input.NotificationTargets {
		targets = append(targets, repository.NotificationTarget{Type: t.Type, Value: t.Value})
	}
	if len(targets) > 0 || len(input.ProcessUserNotifications) > 0 {
		if err := uc.Notifications.Append(ctx, key, targets, input.ProcessUserNotifications); err != nil {
			return dto.BulkProcessOutput{}, err
		}
	}

	if err := uc.Notifier.NotifyBulkProcess(ctx, process, "created"); err != nil {
		return dto.BulkProcessOutput{}, err
	}

	return uc.enrichOutput(ctx, key, mapper.BulkProcessToOutput(process))
}

func (uc *CreateBulkProcessUseCase) enrichOutput(ctx context.Context, key valueobject.ProcessKey, out dto.BulkProcessOutput) (dto.BulkProcessOutput, error) {
	if uc.Enricher == nil {
		return out, nil
	}
	return uc.Enricher.Enrich(ctx, key, out)
}

func (uc *CreateBulkProcessUseCase) parseTags(raw []string) ([]valueobject.Tag, error) {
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

func (uc *CreateBulkProcessUseCase) applyProcessing(ctx context.Context, process *entity.BulkProcess, oldStatus valueobject.ProcessStatus) error {
	if process.Status != valueobject.StatusProcessing {
		return nil
	}
	if !uc.Lifecycle.CanActivateRunner(oldStatus, process.Status) {
		process.Status = oldStatus
		return nil
	}
	if process.ParentKey != nil {
		parent, err := uc.Processes.FindByKey(ctx, *process.ParentKey)
		if err != nil {
			return err
		}
		if err := uc.ParentChild.CanStartChild(process, parent); err != nil {
			return err
		}
	}
	return nil
}
