package memory

import (
	"context"

	"m-bulk-manager-go/internal/domain/entity"
	"m-bulk-manager-go/internal/domain/repository"
	"m-bulk-manager-go/internal/domain/valueobject"
)

// ErrorRepo adapts Store to BulkProcessErrorRepository.
type ErrorRepo struct{ *Store }

func (r ErrorRepo) Save(ctx context.Context, record *entity.BulkProcessError) error {
	return r.Store.SaveError(ctx, record)
}

func (r ErrorRepo) FindByProcessKey(ctx context.Context, key valueobject.ProcessKey, page repository.Page) ([]*entity.BulkProcessError, int, error) {
	return r.Store.FindErrorsByKey(ctx, key, page)
}

// TagRepo adapts Store to TagRepository.
type TagRepo struct{ *Store }

func (r TagRepo) Append(ctx context.Context, key valueobject.ProcessKey, tags []valueobject.Tag) error {
	return r.Store.AppendTags(ctx, key, tags)
}

func (r TagRepo) DeleteByProcessKey(ctx context.Context, key valueobject.ProcessKey) error {
	return r.Store.DeleteTagsByKey(ctx, key)
}

func (r TagRepo) ListByProcessKey(ctx context.Context, key valueobject.ProcessKey) ([]string, error) {
	return r.Store.ListTagsByProcessKey(ctx, key)
}

// NotificationRepo adapts Store to NotificationRepository.
type NotificationRepo struct{ *Store }

func (r NotificationRepo) Append(ctx context.Context, key valueobject.ProcessKey, targets []repository.NotificationTarget, userIDs []int64) error {
	return r.Store.AppendNotifications(ctx, key, targets, userIDs)
}

func (r NotificationRepo) DeleteByProcessKey(ctx context.Context, key valueobject.ProcessKey) error {
	return r.Store.DeleteNotificationsByKey(ctx, key)
}

func (r NotificationRepo) ListByProcessKey(ctx context.Context, key valueobject.ProcessKey) ([]repository.NotificationTarget, []int64, error) {
	return r.Store.ListNotificationsByProcessKey(ctx, key)
}

// Repos bundles in-memory repositories (Stage 6).
type Repos struct {
	Processes     repository.BulkProcessRepository
	Errors        repository.BulkProcessErrorRepository
	Tags          repository.TagRepository
	Notifications repository.NotificationRepository
}

func NewRepos() Repos {
	s := NewStore()
	return Repos{
		Processes:     s,
		Errors:        ErrorRepo{s},
		Tags:          TagRepo{s},
		Notifications: NotificationRepo{s},
	}
}
