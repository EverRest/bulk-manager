package repository

import (
	"context"

	"m-bulk-manager-go/internal/domain/valueobject"
)

// TagRepository manages bulk_process_tags rows.
type TagRepository interface {
	Append(ctx context.Context, key valueobject.ProcessKey, tags []valueobject.Tag) error
	DeleteByProcessKey(ctx context.Context, key valueobject.ProcessKey) error
	ListByProcessKey(ctx context.Context, key valueobject.ProcessKey) ([]string, error)
}

// NotificationTarget is a process_notifications row.
type NotificationTarget struct {
	Type  string
	Value string
}

// NotificationRepository manages notification config rows.
type NotificationRepository interface {
	Append(ctx context.Context, key valueobject.ProcessKey, targets []NotificationTarget, userIDs []int64) error
	DeleteByProcessKey(ctx context.Context, key valueobject.ProcessKey) error
	ListByProcessKey(ctx context.Context, key valueobject.ProcessKey) ([]NotificationTarget, []int64, error)
}
