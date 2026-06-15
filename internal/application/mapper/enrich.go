package mapper

import (
	"context"

	"m-bulk-manager-go/internal/application/dto"
	"m-bulk-manager-go/internal/domain/repository"
	"m-bulk-manager-go/internal/domain/valueobject"
)

// ProcessEnricher loads tags and notification config for API responses (PHP list/show parity).
type ProcessEnricher struct {
	Tags          repository.TagRepository
	Notifications repository.NotificationRepository
}

func (e *ProcessEnricher) Enrich(ctx context.Context, key valueobject.ProcessKey, out dto.BulkProcessOutput) (dto.BulkProcessOutput, error) {
	if e == nil {
		return withEmptyRelations(out), nil
	}

	tags, err := e.Tags.ListByProcessKey(ctx, key)
	if err != nil {
		return out, err
	}
	targets, users, err := e.Notifications.ListByProcessKey(ctx, key)
	if err != nil {
		return out, err
	}

	out.Tags = tags
	if out.Tags == nil {
		out.Tags = []string{}
	}
	out.ProcessNotificationUsers = users
	if out.ProcessNotificationUsers == nil {
		out.ProcessNotificationUsers = []int64{}
	}
	out.ProcessNotifications = make([]dto.ProcessNotificationOutput, 0, len(targets))
	for _, t := range targets {
		out.ProcessNotifications = append(out.ProcessNotifications, dto.ProcessNotificationOutput{
			Type:  t.Type,
			Value: t.Value,
		})
	}
	return out, nil
}

func withEmptyRelations(out dto.BulkProcessOutput) dto.BulkProcessOutput {
	if out.Tags == nil {
		out.Tags = []string{}
	}
	if out.ProcessNotificationUsers == nil {
		out.ProcessNotificationUsers = []int64{}
	}
	if out.ProcessNotifications == nil {
		out.ProcessNotifications = []dto.ProcessNotificationOutput{}
	}
	return out
}
