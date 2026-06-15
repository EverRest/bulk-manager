package repository

import (
	"context"

	"m-bulk-manager-go/internal/domain/entity"
	"m-bulk-manager-go/internal/domain/valueobject"
)

// Page is offset pagination input.
type Page struct {
	Number  int
	PerPage int
}

// BulkProcessFilter matches PHP list/show query filters.
type BulkProcessFilter struct {
	Name     string
	SVC      string
	ClientID int64
	EventID  int64
	Tags     []string
}

// BulkProcessRepository persists bulk process aggregates.
type BulkProcessRepository interface {
	FindByKey(ctx context.Context, key valueobject.ProcessKey) (*entity.BulkProcess, error)
	FindFiltered(ctx context.Context, filter BulkProcessFilter, page Page) ([]*entity.BulkProcess, int, error)
	FindProcessingKeys(ctx context.Context) ([]valueobject.ProcessKey, error)
	FindChildrenToStart(ctx context.Context, parentKey valueobject.ProcessKey) ([]*entity.BulkProcess, error)
	Save(ctx context.Context, process *entity.BulkProcess) error
	Delete(ctx context.Context, key valueobject.ProcessKey) error
	DeleteChildren(ctx context.Context, parentKey valueobject.ProcessKey) error
}
